// Package content installs mods, resource packs and shaders into an instance,
// pulling in required dependencies from Modrinth or CurseForge.
package content

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
	"github.com/Arrambidee/nexo-launcher/internal/search"
)

// ModrinthAPI is the part of Modrinth the installer needs (swappable in tests).
type ModrinthAPI interface {
	GetProject(ctx context.Context, id string) (*modrinth.Project, error)
	GetVersions(ctx context.Context, projectID, loader, gameVersion string) ([]modrinth.Version, error)
	GetVersion(ctx context.Context, id string) (*modrinth.Version, error)
	GetTeam(ctx context.Context, teamID string) ([]modrinth.TeamMember, error)
}

// CurseForgeAPI is the part of CurseForge the installer needs.
type CurseForgeAPI interface {
	GetMod(ctx context.Context, id int) (*curseforge.Mod, error)
	GetFiles(ctx context.Context, modID int, gameVersion, loader string) ([]curseforge.File, error)
}

type liveModrinth struct{}

func (liveModrinth) GetProject(ctx context.Context, id string) (*modrinth.Project, error) {
	return modrinth.GetProject(ctx, id)
}
func (liveModrinth) GetVersions(ctx context.Context, p, l, g string) ([]modrinth.Version, error) {
	return modrinth.GetVersions(ctx, p, l, g)
}
func (liveModrinth) GetVersion(ctx context.Context, id string) (*modrinth.Version, error) {
	return modrinth.GetVersion(ctx, id)
}
func (liveModrinth) GetTeam(ctx context.Context, id string) ([]modrinth.TeamMember, error) {
	return modrinth.GetTeam(ctx, id)
}

// LiveModrinth is the real API.
var LiveModrinth ModrinthAPI = liveModrinth{}

// Fetch downloads one file (swappable in tests).
var Fetch = download.File

// Manual is something Nexo could not download by itself.
type Manual struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Reason string `json:"reason"`
	// Set when the exact file is known (CurseForge files the author keeps to its site):
	// the user downloads it in the browser and Nexo installs it from the Downloads folder.
	FileName     string            `json:"fileName,omitempty"`
	SHA1         string            `json:"sha1,omitempty"`
	Size         int64             `json:"size,omitempty"`
	DownloadPage string            `json:"downloadPage,omitempty"` // starts this file's download on CurseForge
	Entry        *instance.Content `json:"entry,omitempty"`        // recorded once the file is found
	Replaces     string            `json:"replaces,omitempty"`     // older file of the same project (updates)
}

// Result of an install.
type Result struct {
	Installed []instance.Content `json:"installed"`
	Manual    []Manual           `json:"manual"`
	Skipped   []string           `json:"skipped"` // already installed
}

// Installer installs content into one instance.
type Installer struct {
	MR      ModrinthAPI
	CF      CurseForgeAPI // nil without a key
	Inst    *instance.Instance
	GameDir string

	visited map[string]bool
	res     Result
}

// ErrNoCompatible means no file matches the instance's version/loader.
var ErrNoCompatible = errors.New("no compatible file for this Minecraft version and loader")

func (in *Installer) loaderFor(contentType string) string {
	if contentType != "mod" && contentType != "modpack" {
		return "" // resource packs and shaders aren't tied to a mod loader
	}
	return in.Inst.Loader
}

// alreadyHave checks the instance for the same project from either platform.
func (in *Installer) alreadyHave(source, projectID, slug, title string) bool {
	if in.Inst.FindContent(source, projectID) >= 0 {
		return true
	}
	ns, nt := search.Normalize(slug), search.Normalize(title)
	for _, c := range in.Inst.Content {
		n := search.Normalize(c.Title)
		if n != "" && (n == ns || n == nt) {
			return true
		}
	}
	return false
}

func (in *Installer) add(c instance.Content) {
	in.Inst.Content = append(in.Inst.Content, c)
	in.res.Installed = append(in.res.Installed, c)
}

// InstallModrinth installs a Modrinth project (and its required dependencies).
// versionID may be empty to pick the newest compatible version.
func (in *Installer) InstallModrinth(ctx context.Context, projectID, versionID string) (Result, error) {
	in.visited = map[string]bool{}
	in.res = Result{}
	err := in.modrinth(ctx, projectID, versionID, false)
	return in.res, err
}

func (in *Installer) modrinth(ctx context.Context, projectID, versionID string, dep bool) error {
	key := "mr:" + projectID
	if in.visited[key] {
		return nil
	}
	in.visited[key] = true

	p, err := in.MR.GetProject(ctx, projectID)
	if err != nil {
		return err
	}
	pageURL := modrinth.ProjectURL(p.ProjectType, p.Slug)
	if in.alreadyHave(instance.SourceModrinth, p.ID, p.Slug, p.Title) {
		in.res.Skipped = append(in.res.Skipped, p.Title)
		return nil
	}

	var v *modrinth.Version
	if versionID != "" {
		v, err = in.MR.GetVersion(ctx, versionID)
		if err != nil {
			return err
		}
	} else {
		vs, err := in.MR.GetVersions(ctx, p.ID, in.loaderFor(p.ProjectType), in.Inst.GameVersion)
		if err != nil {
			return err
		}
		best, ok := pickModrinth(vs)
		if !ok {
			if dep {
				in.res.Manual = append(in.res.Manual, Manual{Title: p.Title, URL: pageURL, Reason: ErrNoCompatible.Error()})
				return nil
			}
			return fmt.Errorf("%s: %w", p.Title, ErrNoCompatible)
		}
		v = &best
	}
	f, ok := v.PrimaryFile()
	if !ok {
		return fmt.Errorf("%s has no files", p.Title)
	}
	if err := safeName(f.Filename); err != nil {
		return err
	}
	ctype := contentType(p.ProjectType)
	dest := filepath.Join(in.GameDir, instance.Folder(ctype), f.Filename)
	if err := Fetch(ctx, download.Job{URL: f.URL, Dest: dest, SHA1: f.Hashes["sha1"], Size: f.Size}); err != nil {
		return fmt.Errorf("%s: %w", p.Title, err)
	}
	author := ""
	if members, err := in.MR.GetTeam(ctx, p.Team); err == nil {
		author = teamOwner(members)
	}
	in.add(instance.Content{
		FileName: f.Filename, Type: ctype, Source: instance.SourceModrinth, ProjectID: p.ID,
		VersionID: v.ID, VersionNumber: v.VersionNumber, Title: p.Title, Author: author,
		PageURL: pageURL, IconURL: p.IconURL, SHA1: f.Hashes["sha1"], Enabled: true, Dependency: dep,
		Size: f.Size, DownloadURL: f.URL, Side: modSide(ctype, SideFromModrinth(p.ClientSide, p.ServerSide)),
	})

	for _, d := range v.Dependencies {
		if d.DependencyType != "required" || d.ProjectID == "" {
			continue
		}
		if err := in.modrinth(ctx, d.ProjectID, d.VersionID, true); err != nil {
			in.res.Manual = append(in.res.Manual, Manual{Title: d.ProjectID, URL: modrinth.ProjectURL("project", d.ProjectID), Reason: err.Error()})
		}
	}
	return nil
}

func teamOwner(ms []modrinth.TeamMember) string {
	for _, m := range ms {
		if strings.EqualFold(m.Role, "owner") {
			return m.User.Username
		}
	}
	if len(ms) > 0 {
		return ms[0].User.Username
	}
	return ""
}

// pickModrinth prefers the newest release, then the newest of anything.
func pickModrinth(vs []modrinth.Version) (modrinth.Version, bool) {
	for _, v := range vs {
		if v.VersionType == "release" {
			return v, true
		}
	}
	if len(vs) > 0 {
		return vs[0], true
	}
	return modrinth.Version{}, false
}

func contentType(projectType string) string {
	switch projectType {
	case "resourcepack", "shader":
		return projectType
	default:
		return "mod"
	}
}

func safeName(name string) error {
	if name == "" || strings.ContainsAny(name, `/\:`) || name == "." || name == ".." {
		return fmt.Errorf("unsafe file name %q", name)
	}
	return nil
}

// InstallCurseForge installs a CurseForge project (and its required dependencies).
// fileID may be 0 to pick the newest compatible file.
func (in *Installer) InstallCurseForge(ctx context.Context, modID, fileID int) (Result, error) {
	in.visited = map[string]bool{}
	in.res = Result{}
	if in.CF == nil {
		return in.res, curseforge.ErrNoKey
	}
	err := in.curseforge(ctx, modID, fileID, false)
	return in.res, err
}

func (in *Installer) curseforge(ctx context.Context, modID, fileID int, dep bool) error {
	key := "cf:" + strconv.Itoa(modID)
	if in.visited[key] {
		return nil
	}
	in.visited[key] = true

	m, err := in.CF.GetMod(ctx, modID)
	if err != nil {
		return err
	}
	if in.alreadyHave(instance.SourceCurseForge, strconv.Itoa(m.ID), m.Slug, m.Name) {
		in.res.Skipped = append(in.res.Skipped, m.Name)
		return nil
	}
	ptype := curseforge.ProjectTypeFor(m.ClassID)
	files, err := in.CF.GetFiles(ctx, m.ID, in.Inst.GameVersion, in.loaderFor(ptype))
	if err != nil {
		return err
	}
	var f curseforge.File
	ok := false
	if fileID != 0 {
		for _, x := range files {
			if x.ID == fileID {
				f, ok = x, true
			}
		}
	} else {
		f, ok = curseforge.PickLatest(files, in.Inst.GameVersion, in.loaderFor(ptype))
	}
	if !ok {
		if dep {
			in.res.Manual = append(in.res.Manual, Manual{Title: m.Name, URL: m.PageURL(), Reason: ErrNoCompatible.Error()})
			return nil
		}
		return fmt.Errorf("%s: %w", m.Name, ErrNoCompatible)
	}
	// Rule: respect the author's distribution setting.
	if !m.DistributionAllowed() || !f.Downloadable() {
		ctype := contentType(ptype)
		in.res.Manual = append(in.res.Manual, BlockedCurseForge(m, f, instance.Content{
			Type: ctype, Source: instance.SourceCurseForge, ProjectID: strconv.Itoa(m.ID),
			VersionID: strconv.Itoa(f.ID), VersionNumber: f.DisplayName, Title: m.Name, Author: m.AuthorNames(),
			PageURL: m.PageURL(), IconURL: m.IconURL(), Dependency: dep, Side: modSide(ctype, SideFromCurseForge(f.GameVersions)),
		}))
		return nil
	}
	if err := safeName(f.FileName); err != nil {
		return err
	}
	ctype := contentType(ptype)
	dest := filepath.Join(in.GameDir, instance.Folder(ctype), f.FileName)
	if err := Fetch(ctx, download.Job{URL: f.DownloadURL, Dest: dest, SHA1: f.SHA1(), Size: f.FileLength}); err != nil {
		return fmt.Errorf("%s: %w", m.Name, err)
	}
	in.add(instance.Content{
		FileName: f.FileName, Type: ctype, Source: instance.SourceCurseForge, ProjectID: strconv.Itoa(m.ID),
		VersionID: strconv.Itoa(f.ID), VersionNumber: f.DisplayName, Title: m.Name, Author: m.AuthorNames(),
		PageURL: m.PageURL(), IconURL: m.IconURL(), SHA1: f.SHA1(), Enabled: true, Dependency: dep,
		Size: f.FileLength, DownloadURL: f.DownloadURL, Side: modSide(ctype, SideFromCurseForge(f.GameVersions)),
	})
	for _, d := range f.Dependencies {
		if d.RelationType != curseforge.RelRequiredDependency {
			continue
		}
		if err := in.curseforge(ctx, d.ModID, 0, true); err != nil {
			in.res.Manual = append(in.res.Manual, Manual{Title: "CurseForge project " + strconv.Itoa(d.ModID), Reason: err.Error()})
		}
	}
	return nil
}
