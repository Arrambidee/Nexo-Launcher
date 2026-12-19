package modpack

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// Formats.
const (
	FormatModrinth   = "mrpack"
	FormatCurseForge = "curseforge"
	FormatFolder     = "folder"
)

// Pack is what Nexo read from a pack file, before installing it.
type Pack struct {
	Format        string `json:"format"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Summary       string `json:"summary"`
	Author        string `json:"author"`
	GameVersion   string `json:"gameVersion"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion"`
	ModCount      int    `json:"modCount"`

	mr       *MrIndex
	cf       *CFManifest
	external []External
}

// Read opens a .mrpack or CurseForge .zip and reads its index.
func Read(path string) (*Pack, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), ErrUnknownFormat)
	}
	defer zr.Close()
	return readZip(&zr.Reader)
}

func readZip(zr *zip.Reader) (*Pack, error) {
	p := &Pack{}
	var ext ExternalList
	if err := ReadZipJSON(zr, ExternalName, &ext); err == nil {
		p.external = ext.Items
	}
	var mr MrIndex
	if err := ReadZipJSON(zr, "modrinth.index.json", &mr); err == nil {
		if mr.Game != "" && mr.Game != "minecraft" {
			return nil, fmt.Errorf("pack is for %q, not Minecraft", mr.Game)
		}
		p.Format, p.Name, p.Version, p.Summary = FormatModrinth, mr.Name, mr.VersionID, mr.Summary
		p.GameVersion, p.Loader, p.LoaderVersion = mr.Loader()
		p.ModCount = len(mr.Files) + len(p.external)
		p.mr = &mr
		return p, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("modrinth.index.json: %w", err)
	}
	var cf CFManifest
	if err := ReadZipJSON(zr, "manifest.json", &cf); err == nil && cf.Minecraft.Version != "" {
		if cf.ManifestType != "" && cf.ManifestType != "minecraftModpack" {
			return nil, fmt.Errorf("unsupported manifest type %q", cf.ManifestType)
		}
		p.Format, p.Name, p.Version, p.Author = FormatCurseForge, cf.Name, cf.Version, cf.Author
		p.GameVersion = cf.Minecraft.Version
		p.Loader, p.LoaderVersion = cf.Loader()
		p.ModCount = len(cf.Files) + len(p.external)
		if cf.Overrides == "" {
			cf.Overrides = "overrides"
		}
		p.cf = &cf
		return p, nil
	}
	return nil, ErrUnknownFormat
}

// CurseForgeAPI is what importing a CurseForge pack needs.
type CurseForgeAPI interface {
	GetMods(ctx context.Context, ids []int) ([]curseforge.Mod, error)
	GetFilesByID(ctx context.Context, ids []int) ([]curseforge.File, error)
}

// Importer installs a pack's files into an instance folder.
type Importer struct {
	CF       CurseForgeAPI // nil without a key
	Identify content.IdentifyAPI
	// External installs one cross-platform reference (Nexo extension); may be nil.
	External func(ctx context.Context, inst *instance.Instance, e External) (content.Result, error)
	Progress func(stage string, done, total int)
}

// Result of an import.
type Result struct {
	Installed int              `json:"installed"`
	Manual    []content.Manual `json:"manual"`
}

func (im *Importer) progress(stage string, done, total int) {
	if im.Progress != nil {
		im.Progress(stage, done, total)
	}
}

// Install downloads the pack's files into gameDir and records them in inst.
func (im *Importer) Install(ctx context.Context, path string, p *Pack, gameDir string, inst *instance.Instance) (*Result, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	res := &Result{Manual: []content.Manual{}}
	switch p.Format {
	case FormatModrinth:
		err = im.installMr(ctx, &zr.Reader, p.mr, gameDir, inst, res)
	case FormatCurseForge:
		err = im.installCF(ctx, &zr.Reader, p.cf, gameDir, inst, res)
	default:
		err = ErrUnknownFormat
	}
	if err != nil {
		return res, err
	}
	for i, e := range p.external {
		im.progress("pack.external", i, len(p.external))
		if im.External == nil {
			res.Manual = append(res.Manual, content.Manual{Title: e.Title, URL: e.URL, Reason: "from the other platform"})
			continue
		}
		r, err := im.External(ctx, inst, e)
		if err != nil {
			res.Manual = append(res.Manual, content.Manual{Title: e.Title, URL: e.URL, Reason: err.Error()})
			continue
		}
		res.Installed += len(r.Installed)
		res.Manual = append(res.Manual, r.Manual...)
	}
	// Whatever the overrides brought in becomes a manual entry; then look it up.
	if _, err := content.Sync(gameDir, inst); err != nil {
		return res, err
	}
	if im.Identify.ModrinthByHash != nil {
		im.progress("pack.identify", 0, 1)
		_, _ = content.Identify(ctx, gameDir, inst, im.Identify) // best effort
	}
	return res, nil
}

func typeFromPath(p string) string {
	switch {
	case strings.HasPrefix(p, "resourcepacks/"):
		return "resourcepack"
	case strings.HasPrefix(p, "shaderpacks/"):
		return "shader"
	}
	return "mod"
}

// mrIDsFromURL reads project and version ids from a Modrinth CDN URL.
func mrIDsFromURL(raw string) (project, version string) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() != "cdn.modrinth.com" {
		return "", ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	// data/{project}/versions/{version}/{file}
	if len(parts) >= 4 && parts[0] == "data" && parts[2] == "versions" {
		return parts[1], parts[3]
	}
	return "", ""
}

func (im *Importer) installMr(ctx context.Context, zr *zip.Reader, ix *MrIndex, gameDir string, inst *instance.Instance, res *Result) error {
	var jobs []download.Job
	var entries []instance.Content
	for _, f := range ix.Files {
		if f.Env != nil && f.Env.Client == "unsupported" {
			continue
		}
		dest, err := SafeJoin(gameDir, f.Path)
		if err != nil {
			return err
		}
		var src string
		for _, d := range f.Downloads {
			if MrAllowedHost(d) {
				src = d
				break
			}
		}
		if src == "" {
			res.Manual = append(res.Manual, content.Manual{Title: filepath.Base(f.Path), Reason: "no download from an allowed host"})
			continue
		}
		jobs = append(jobs, download.Job{URL: src, Dest: dest, SHA1: f.Hashes["sha1"], Size: f.FileSize})
		rel := strings.ReplaceAll(f.Path, `\`, "/")
		if !strings.Contains(rel, "/") || strings.Count(rel, "/") != 1 {
			continue // not a top-level content file (e.g. config) – nothing to list
		}
		ct := typeFromPath(rel)
		if instance.Folder(ct)+"/" != rel[:strings.Index(rel, "/")+1] {
			continue
		}
		pid, vid := mrIDsFromURL(src)
		c := instance.Content{FileName: filepath.Base(rel), Type: ct, Source: instance.SourceManual, Enabled: true,
			SHA1: f.Hashes["sha1"], Size: f.FileSize, DownloadURL: src, Title: strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))}
		if pid != "" {
			// Keep it "manual" until Identify fills in title/author; ids are re-checked there.
			c.ProjectID, c.VersionID = pid, vid
		}
		entries = append(entries, c)
	}
	im.progress("pack.mods", 0, len(jobs))
	if err := download.Many(ctx, jobs, 6, func(d, t int) { im.progress("pack.mods", d, t) }); err != nil {
		return err
	}
	for _, c := range entries {
		if inst.FindFile(c.Type, c.FileName) < 0 {
			inst.Content = append(inst.Content, c)
		}
	}
	res.Installed += len(jobs)
	im.progress("pack.overrides", 0, 1)
	if _, err := ExtractPrefix(zr, "overrides/", gameDir); err != nil {
		return err
	}
	_, err := ExtractPrefix(zr, "client-overrides/", gameDir)
	return err
}

func (im *Importer) installCF(ctx context.Context, zr *zip.Reader, m *CFManifest, gameDir string, inst *instance.Instance, res *Result) error {
	if len(m.Files) > 0 && im.CF == nil {
		return fmt.Errorf("this is a CurseForge pack: add your CurseForge API key in Settings to install it")
	}
	var fileIDs, modIDs []int
	for _, f := range m.Files {
		fileIDs = append(fileIDs, f.FileID)
		modIDs = append(modIDs, f.ProjectID)
	}
	mods := map[int]curseforge.Mod{}
	files := map[int]curseforge.File{}
	im.progress("pack.resolve", 0, 1)
	for start := 0; start < len(fileIDs); start += 500 {
		end := min(start+500, len(fileIDs))
		ms, err := im.CF.GetMods(ctx, modIDs[start:end])
		if err != nil {
			return err
		}
		for _, x := range ms {
			mods[x.ID] = x
		}
		fs, err := im.CF.GetFilesByID(ctx, fileIDs[start:end])
		if err != nil {
			return err
		}
		for _, x := range fs {
			files[x.ID] = x
		}
	}
	var jobs []download.Job
	var entries []instance.Content
	for _, ref := range m.Files {
		mod, okM := mods[ref.ProjectID]
		f, okF := files[ref.FileID]
		page := mod.PageURL()
		if page == "" {
			page = "https://www.curseforge.com/projects/" + strconv.Itoa(ref.ProjectID)
		}
		title := mod.Name
		if title == "" {
			title = "CurseForge project " + strconv.Itoa(ref.ProjectID)
		}
		if !okM || !okF {
			res.Manual = append(res.Manual, content.Manual{Title: title, URL: page, Reason: "file not found on CurseForge"})
			continue
		}
		// Rule: respect the author's distribution setting.
		if !mod.DistributionAllowed() || !f.Downloadable() {
			ct := "mod"
			switch curseforge.ProjectTypeFor(mod.ClassID) {
			case "resourcepack":
				ct = "resourcepack"
			case "shader":
				ct = "shader"
			}
			mm := content.BlockedCurseForge(&mod, f, instance.Content{
				Type: ct, Source: instance.SourceCurseForge, ProjectID: strconv.Itoa(mod.ID),
				VersionID: strconv.Itoa(f.ID), VersionNumber: f.DisplayName, Title: title, Author: mod.AuthorNames(),
				PageURL: page, IconURL: mod.IconURL(),
			})
			mm.Title, mm.URL = title, page
			res.Manual = append(res.Manual, mm)
			continue
		}
		if strings.ContainsAny(f.FileName, `/\`) || f.FileName == ".." {
			continue
		}
		ct := "mod"
		switch curseforge.ProjectTypeFor(mod.ClassID) {
		case "resourcepack":
			ct = "resourcepack"
		case "shader":
			ct = "shader"
		}
		dest := filepath.Join(gameDir, instance.Folder(ct), f.FileName)
		jobs = append(jobs, download.Job{URL: f.DownloadURL, Dest: dest, SHA1: f.SHA1(), Size: f.FileLength})
		entries = append(entries, instance.Content{
			FileName: f.FileName, Type: ct, Source: instance.SourceCurseForge, ProjectID: strconv.Itoa(mod.ID),
			VersionID: strconv.Itoa(f.ID), VersionNumber: f.DisplayName, Title: mod.Name, Author: mod.AuthorNames(),
			PageURL: page, IconURL: mod.IconURL(), SHA1: f.SHA1(), Enabled: true, Size: f.FileLength, DownloadURL: f.DownloadURL,
		})
	}
	im.progress("pack.mods", 0, len(jobs))
	if err := download.Many(ctx, jobs, 6, func(d, t int) { im.progress("pack.mods", d, t) }); err != nil {
		return err
	}
	for _, c := range entries {
		if inst.FindFile(c.Type, c.FileName) < 0 {
			inst.Content = append(inst.Content, c)
		}
	}
	res.Installed += len(jobs)
	im.progress("pack.overrides", 0, 1)
	_, err := ExtractPrefix(zr, strings.Trim(m.Overrides, "/")+"/", gameDir)
	return err
}

// ---------- Plain folder ----------

// FolderInfo reads what a folder says about itself (Nexo backup or CurseForge app instance).
func FolderInfo(dir string) (*Pack, error) {
	if b, err := os.ReadFile(filepath.Join(dir, FolderMetaName)); err == nil {
		var in instance.Instance
		if err := json.Unmarshal(b, &in); err != nil {
			return nil, fmt.Errorf("%s: %w", FolderMetaName, err)
		}
		return &Pack{Format: FormatFolder, Name: in.Name, GameVersion: in.GameVersion, Loader: in.Loader, LoaderVersion: in.LoaderVersion}, nil
	}
	if b, err := os.ReadFile(filepath.Join(dir, "minecraftinstance.json")); err == nil {
		var ci CFInstance
		if err := json.Unmarshal(b, &ci); err == nil && ci.GameVersion != "" {
			p := &Pack{Format: FormatFolder, Name: ci.Name, GameVersion: ci.GameVersion, Loader: "vanilla"}
			if ci.BaseModLoader != nil {
				p.Loader, p.LoaderVersion = ParseCFLoaderID(ci.BaseModLoader.Name)
				// CurseForge writes "forge-47.2.0"; fabric may be "fabric-0.15.0-1.20.1".
				if p.Loader == "fabric" || p.Loader == "quilt" {
					p.LoaderVersion, _, _ = strings.Cut(p.LoaderVersion, "-")
				}
			}
			return p, nil
		}
	}
	return nil, errors.New("this folder has no nexo-instance.json or minecraftinstance.json; create an instance and drop the mods on it instead")
}

// skipOnCopy are files that belong to another launcher, not to the game.
var skipOnCopy = map[string]bool{FolderMetaName: true, "minecraftinstance.json": true}

// CopyFolder copies src into dest (used for plain-folder import and export).
func CopyFolder(src, dest string, progress func(done, total int)) error {
	var files []string
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for i, p := range files {
		rel, _ := filepath.Rel(src, p)
		if skipOnCopy[rel] {
			continue
		}
		target := filepath.Join(dest, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := copyOne(p, target); err != nil {
			return err
		}
		if progress != nil {
			progress(i+1, len(files))
		}
	}
	return nil
}

func copyOne(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
