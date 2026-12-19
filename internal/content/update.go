package content

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/hashing"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
	"github.com/Arrambidee/nexo-launcher/internal/search"
)

// Update is one newer file for something installed.
type Update struct {
	FileName    string `json:"fileName"` // installed file
	Type        string `json:"type"`
	Title       string `json:"title"`
	Source      string `json:"source"` // where the installed file came from
	FromVersion string `json:"fromVersion"`
	ToVersion   string `json:"toVersion"`
	Platform    string `json:"platform"` // where the newer file is
	ProjectID   string `json:"projectId"`
	VersionID   string `json:"versionId"`
	PageURL     string `json:"pageUrl"`
	Cross       bool   `json:"cross"`   // newer on the other platform (a notice; switching is optional)
	Allowed     bool   `json:"allowed"` // Nexo may download it (CurseForge distribution setting)
}

// UpdateCF is the CurseForge part of the update API.
type UpdateCF interface {
	GetMod(ctx context.Context, id int) (*curseforge.Mod, error)
	GetFile(ctx context.Context, modID, fileID int) (*curseforge.File, error)
	GetFiles(ctx context.Context, modID int, gameVersion, loader string) ([]curseforge.File, error)
	Search(ctx context.Context, p curseforge.SearchParams) (*curseforge.SearchResult, error)
}

// UpdateAPI is everything update checks need (swappable in tests).
type UpdateAPI struct {
	MRLatest   func(ctx context.Context, sha1s []string, loader, gameVersion string) (map[string]modrinth.Version, error)
	MRCurrent  func(ctx context.Context, sha1s []string) (map[string]modrinth.Version, error)
	MRSearch   func(ctx context.Context, p modrinth.SearchParams) (*modrinth.SearchResult, error)
	MRVersions func(ctx context.Context, projectID, loader, gameVersion string) ([]modrinth.Version, error)
	MRVersion  func(ctx context.Context, id string) (*modrinth.Version, error)
	MRProject  func(ctx context.Context, id string) (*modrinth.Project, error)
	MRTeam     func(ctx context.Context, teamID string) ([]modrinth.TeamMember, error)
	CF         UpdateCF // nil without a key
}

// LiveUpdateAPI uses the real services.
func LiveUpdateAPI(cf *curseforge.Client) UpdateAPI {
	api := UpdateAPI{
		MRLatest: func(ctx context.Context, h []string, l, g string) (map[string]modrinth.Version, error) {
			return modrinth.LatestVersionsFromHashes(ctx, h, "sha1", l, g)
		},
		MRCurrent: func(ctx context.Context, h []string) (map[string]modrinth.Version, error) {
			return modrinth.VersionsFromHashes(ctx, h, "sha1")
		},
		MRSearch:   modrinth.Search,
		MRVersions: modrinth.GetVersions,
		MRVersion:  modrinth.GetVersion,
		MRProject:  modrinth.GetProject,
		MRTeam:     modrinth.GetTeam,
	}
	if cf != nil {
		api.CF = cf
	}
	return api
}

// crossWindow: the other platform must be this much newer to be worth a notice.
const crossWindow = 48 * time.Hour

func loaderForType(in *instance.Instance, contentType string) string {
	if contentType == "mod" {
		return in.Loader
	}
	return ""
}

// CheckUpdates finds newer files for the instance's Modrinth and CurseForge content.
// With cross set it also looks for the same mod on the other platform.
func CheckUpdates(ctx context.Context, gameDir string, in *instance.Instance, api UpdateAPI, cross bool) ([]Update, error) {
	ups := []Update{}
	type mrItem struct {
		c    instance.Content
		sha1 string
	}
	byLoader := map[string][]mrItem{}
	var cfItems []instance.Content
	for _, c := range in.Content {
		switch c.Source {
		case instance.SourceModrinth:
			sum := c.SHA1
			if sum == "" {
				name := c.FileName
				if !c.Enabled {
					name += instance.DisabledSuffix
				}
				h, err := hashing.File(filepath.Join(gameDir, instance.Folder(c.Type), name))
				if err != nil {
					continue
				}
				sum = h.SHA1
			}
			l := loaderForType(in, c.Type)
			byLoader[l] = append(byLoader[l], mrItem{c, sum})
		case instance.SourceCurseForge:
			if api.CF != nil {
				cfItems = append(cfItems, c)
			}
		}
	}

	type pending struct {
		c    instance.Content
		date time.Time // date of the installed file
	}
	var noUpdate []pending

	// Modrinth: one request per loader group.
	for l, items := range byLoader {
		var sums []string
		for _, it := range items {
			sums = append(sums, it.sha1)
		}
		latest, err := api.MRLatest(ctx, sums, l, in.GameVersion)
		if err != nil {
			return ups, err
		}
		var current map[string]modrinth.Version
		if api.MRCurrent != nil {
			current, _ = api.MRCurrent(ctx, sums)
		}
		for _, it := range items {
			v, ok := latest[it.sha1]
			cur, haveCur := current[it.sha1]
			// Do not move a stable install to a beta/alpha: look for the newest release instead.
			if ok && v.VersionType != "" && v.VersionType != "release" && (!haveCur || cur.VersionType == "release" || cur.VersionType == "") && api.MRVersions != nil {
				if vs, err := api.MRVersions(ctx, v.ProjectID, l, in.GameVersion); err == nil {
					v, ok = pickModrinth(vs)
					ok = ok && v.VersionType == "release"
				}
			}
			if ok && v.ID != it.c.VersionID && v.ID != cur.ID && (!haveCur || v.DatePublished.After(cur.DatePublished)) {
				ups = append(ups, Update{FileName: it.c.FileName, Type: it.c.Type, Title: it.c.Title, Source: it.c.Source,
					FromVersion: it.c.VersionNumber, ToVersion: v.VersionNumber, Platform: instance.SourceModrinth,
					ProjectID: v.ProjectID, VersionID: v.ID, PageURL: it.c.PageURL, Allowed: true})
				continue
			}
			if haveCur && cross {
				noUpdate = append(noUpdate, pending{it.c, cur.DatePublished})
			}
		}
	}

	// CurseForge: one request per project (limited parallelism).
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	var firstErr error
	for _, c := range cfItems {
		modID, err1 := strconv.Atoi(c.ProjectID)
		fileID, _ := strconv.Atoi(c.VersionID)
		if err1 != nil {
			continue
		}
		wg.Add(1)
		go func(c instance.Content, modID, fileID int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			l := loaderForType(in, c.Type)
			files, err := api.CF.GetFiles(ctx, modID, in.GameVersion, l)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			var current curseforge.File
			for _, f := range files {
				if f.ID == fileID {
					current = f
				}
			}
			best, ok := curseforge.PickLatest(files, in.GameVersion, l)
			mu.Lock()
			defer mu.Unlock()
			if ok && best.ID != fileID && (current.ID == 0 || best.FileDate.After(current.FileDate)) {
				allowed := best.Downloadable()
				if m, err := api.CF.GetMod(ctx, modID); err == nil {
					allowed = allowed && m.DistributionAllowed()
				}
				ups = append(ups, Update{FileName: c.FileName, Type: c.Type, Title: c.Title, Source: c.Source,
					FromVersion: c.VersionNumber, ToVersion: best.DisplayName, Platform: instance.SourceCurseForge,
					ProjectID: c.ProjectID, VersionID: strconv.Itoa(best.ID), PageURL: c.PageURL, Allowed: allowed})
				return
			}
			if current.ID != 0 {
				noUpdate = append(noUpdate, pending{c, current.FileDate})
			}
		}(c, modID, fileID)
	}
	wg.Wait()
	if firstErr != nil {
		return ups, firstErr
	}

	if !cross {
		return ups, nil
	}
	// Cross-platform notices, mods only, bounded.
	count := 0
	for _, p := range noUpdate {
		if p.c.Type != "mod" || p.date.IsZero() {
			continue
		}
		if count >= 40 {
			break
		}
		count++
		var u *Update
		if p.c.Source == instance.SourceModrinth && api.CF != nil {
			u = crossToCF(ctx, api, in, p.c, p.date)
		} else if p.c.Source == instance.SourceCurseForge && api.MRSearch != nil {
			u = crossToMR(ctx, api, in, p.c, p.date)
		}
		if u != nil {
			ups = append(ups, *u)
		}
	}
	return ups, nil
}

func sameProject(title, slug, wantTitle string) bool {
	w := search.Normalize(wantTitle)
	return w != "" && (search.Normalize(title) == w || search.Normalize(slug) == w)
}

func crossToCF(ctx context.Context, api UpdateAPI, in *instance.Instance, c instance.Content, installed time.Time) *Update {
	res, err := api.CF.Search(ctx, curseforge.SearchParams{Query: c.Title, ProjectType: "mod", GameVersion: in.GameVersion, Loader: in.Loader, Limit: 5})
	if err != nil {
		return nil
	}
	for _, m := range res.Data {
		if !sameProject(m.Name, m.Slug, c.Title) {
			continue
		}
		files, err := api.CF.GetFiles(ctx, m.ID, in.GameVersion, in.Loader)
		if err != nil {
			return nil
		}
		f, ok := curseforge.PickLatest(files, in.GameVersion, in.Loader)
		if !ok || !f.FileDate.After(installed.Add(crossWindow)) {
			return nil
		}
		return &Update{FileName: c.FileName, Type: c.Type, Title: c.Title, Source: c.Source, FromVersion: c.VersionNumber,
			ToVersion: f.DisplayName, Platform: instance.SourceCurseForge, ProjectID: strconv.Itoa(m.ID), VersionID: strconv.Itoa(f.ID),
			PageURL: m.PageURL(), Cross: true, Allowed: m.DistributionAllowed() && f.Downloadable()}
	}
	return nil
}

func crossToMR(ctx context.Context, api UpdateAPI, in *instance.Instance, c instance.Content, installed time.Time) *Update {
	res, err := api.MRSearch(ctx, modrinth.SearchParams{Query: c.Title, ProjectType: "mod", GameVersion: in.GameVersion, Loader: in.Loader, Limit: 5})
	if err != nil {
		return nil
	}
	for _, h := range res.Hits {
		if !sameProject(h.Title, h.Slug, c.Title) {
			continue
		}
		vs, err := api.MRVersions(ctx, h.ProjectID, in.Loader, in.GameVersion)
		if err != nil {
			return nil
		}
		v, ok := pickModrinth(vs)
		if !ok || !v.DatePublished.After(installed.Add(crossWindow)) {
			return nil
		}
		return &Update{FileName: c.FileName, Type: c.Type, Title: c.Title, Source: c.Source, FromVersion: c.VersionNumber,
			ToVersion: v.VersionNumber, Platform: instance.SourceModrinth, ProjectID: h.ProjectID, VersionID: v.ID,
			PageURL: h.URL(), Cross: true, Allowed: true}
	}
	return nil
}

// ApplyResult of applying updates.
type ApplyResult struct {
	Updated []string `json:"updated"`
	Manual  []Manual `json:"manual"`
	Failed  []string `json:"failed"`
}

// ApplyUpdates downloads the new files, removes the old ones and updates the list.
// Disabled content stays disabled. Run Backup first.
func ApplyUpdates(ctx context.Context, gameDir string, in *instance.Instance, ups []Update, api UpdateAPI) ApplyResult {
	res := ApplyResult{Updated: []string{}, Manual: []Manual{}, Failed: []string{}}
	for _, u := range ups {
		idx := in.FindFile(u.Type, u.FileName)
		if idx < 0 {
			continue
		}
		old := in.Content[idx]
		if !u.Allowed {
			res.Manual = append(res.Manual, blockedUpdate(ctx, api, u, old))
			continue
		}
		var nc *instance.Content
		var err error
		switch u.Platform {
		case instance.SourceModrinth:
			nc, err = fetchModrinthVersion(ctx, api, gameDir, u)
		case instance.SourceCurseForge:
			nc, err = fetchCurseForgeFile(ctx, api, gameDir, u)
		default:
			err = fmt.Errorf("unknown platform %q", u.Platform)
		}
		if err != nil {
			res.Failed = append(res.Failed, u.Title+": "+err.Error())
			continue
		}
		if nc == nil { // blocked by distribution settings after all
			res.Manual = append(res.Manual, blockedUpdate(ctx, api, u, old))
			continue
		}
		folder := filepath.Join(gameDir, instance.Folder(old.Type))
		if nc.FileName != old.FileName {
			oldName := old.FileName
			if !old.Enabled {
				oldName += instance.DisabledSuffix
			}
			_ = os.Remove(filepath.Join(folder, oldName))
		}
		nc.Enabled, nc.Dependency = old.Enabled, old.Dependency
		if !old.Enabled {
			_ = os.Rename(filepath.Join(folder, nc.FileName), filepath.Join(folder, nc.FileName+instance.DisabledSuffix))
		}
		in.Content[idx] = *nc
		res.Updated = append(res.Updated, u.Title)
	}
	return res
}

func fetchModrinthVersion(ctx context.Context, api UpdateAPI, gameDir string, u Update) (*instance.Content, error) {
	v, err := api.MRVersion(ctx, u.VersionID)
	if err != nil {
		return nil, err
	}
	f, ok := v.PrimaryFile()
	if !ok {
		return nil, fmt.Errorf("version %s has no file", v.VersionNumber)
	}
	if err := safeName(f.Filename); err != nil {
		return nil, err
	}
	dest := filepath.Join(gameDir, instance.Folder(u.Type), f.Filename)
	if err := Fetch(ctx, download.Job{URL: f.URL, Dest: dest, SHA1: f.Hashes["sha1"], Size: f.Size}); err != nil {
		return nil, err
	}
	c := &instance.Content{FileName: f.Filename, Type: u.Type, Source: instance.SourceModrinth, ProjectID: v.ProjectID,
		VersionID: v.ID, VersionNumber: v.VersionNumber, Title: u.Title, PageURL: u.PageURL, SHA1: f.Hashes["sha1"],
		Size: f.Size, DownloadURL: f.URL}
	if api.MRProject != nil {
		if p, err := api.MRProject(ctx, v.ProjectID); err == nil {
			c.Title, c.IconURL, c.PageURL = p.Title, p.IconURL, modrinth.ProjectURL(p.ProjectType, p.Slug)
			if api.MRTeam != nil {
				if ms, err := api.MRTeam(ctx, p.Team); err == nil {
					c.Author = teamOwner(ms)
				}
			}
		}
	}
	return c, nil
}

func fetchCurseForgeFile(ctx context.Context, api UpdateAPI, gameDir string, u Update) (*instance.Content, error) {
	if api.CF == nil {
		return nil, curseforge.ErrNoKey
	}
	modID, err := strconv.Atoi(u.ProjectID)
	if err != nil {
		return nil, err
	}
	fileID, err := strconv.Atoi(u.VersionID)
	if err != nil {
		return nil, err
	}
	m, err := api.CF.GetMod(ctx, modID)
	if err != nil {
		return nil, err
	}
	f, err := api.CF.GetFile(ctx, modID, fileID)
	if err != nil {
		return nil, err
	}
	// Rule: respect the author's distribution setting.
	if !m.DistributionAllowed() || !f.Downloadable() {
		return nil, nil
	}
	if err := safeName(f.FileName); err != nil {
		return nil, err
	}
	dest := filepath.Join(gameDir, instance.Folder(u.Type), f.FileName)
	if err := Fetch(ctx, download.Job{URL: f.DownloadURL, Dest: dest, SHA1: f.SHA1(), Size: f.FileLength}); err != nil {
		return nil, err
	}
	return &instance.Content{FileName: f.FileName, Type: u.Type, Source: instance.SourceCurseForge, ProjectID: strconv.Itoa(m.ID),
		VersionID: strconv.Itoa(f.ID), VersionNumber: f.DisplayName, Title: m.Name, Author: m.AuthorNames(),
		PageURL: m.PageURL(), IconURL: m.IconURL(), SHA1: f.SHA1(), Size: f.FileLength, DownloadURL: f.DownloadURL}, nil
}

// blockedUpdate describes a newer CurseForge file the author keeps to CurseForge's site,
// so the user can download it in the browser and Nexo swaps it in from Downloads.
func blockedUpdate(ctx context.Context, api UpdateAPI, u Update, old instance.Content) Manual {
	plain := Manual{Title: u.Title, URL: u.PageURL,
		Reason: "the author does not allow downloads from other apps; get " + u.ToVersion + " from the project page"}
	if u.Platform != instance.SourceCurseForge || api.CF == nil {
		return plain
	}
	modID, err1 := strconv.Atoi(u.ProjectID)
	fileID, err2 := strconv.Atoi(u.VersionID)
	if err1 != nil || err2 != nil {
		return plain
	}
	m, err := api.CF.GetMod(ctx, modID)
	if err != nil {
		return plain
	}
	f, err := api.CF.GetFile(ctx, modID, fileID)
	if err != nil {
		return plain
	}
	mm := BlockedCurseForge(m, *f, instance.Content{
		Type: u.Type, Source: instance.SourceCurseForge, ProjectID: strconv.Itoa(m.ID),
		VersionID: strconv.Itoa(f.ID), VersionNumber: f.DisplayName, Title: m.Name, Author: m.AuthorNames(),
		PageURL: m.PageURL(), IconURL: m.IconURL(), Dependency: old.Dependency, Side: old.Side,
	})
	mm.Replaces = old.FileName
	return mm
}
