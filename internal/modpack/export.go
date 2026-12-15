package modpack

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/hashing"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

// OverrideDirs are the instance folders copied into a pack as overrides
// (settings and scripts, never mods).
var OverrideDirs = []string{"config", "defaultconfigs", "kubejs", "scripts"}

// OverrideFiles are single files copied into a pack as overrides.
var OverrideFiles = []string{"options.txt", "servers.dat"}

// ExportOptions for packs.
type ExportOptions struct {
	Name    string
	Version string
	Author  string
	Summary string
	// ModrinthVersion fills in a missing download URL (optional).
	ModrinthVersion func(ctx context.Context, id string) (*modrinth.Version, error)
}

// ExportResult says what went into the pack and what was left out.
type ExportResult struct {
	Path       string   `json:"path"`
	Referenced int      `json:"referenced"` // mods linked by platform id/url
	External   int      `json:"external"`   // mods from the other platform (Nexo extension)
	Left       []string `json:"left"`       // manual/unknown files not included
}

func filePath(gameDir string, c instance.Content) string {
	return filepath.Join(gameDir, instance.Folder(c.Type), c.FileName)
}

func toExternal(c instance.Content) External {
	return External{Source: c.Source, ProjectID: c.ProjectID, VersionID: c.VersionID, Type: c.Type,
		Title: c.Title, Author: c.Author, URL: c.PageURL, FileName: c.FileName}
}

func sortedContent(in *instance.Instance) []instance.Content {
	list := append([]instance.Content(nil), in.Content...)
	sort.Slice(list, func(i, j int) bool { return strings.ToLower(list[i].Title) < strings.ToLower(list[j].Title) })
	return list
}

// ExportMrpack writes a Modrinth .mrpack. Modrinth mods are referenced by their CDN
// URL; CurseForge mods go into nexo-external.json; unknown files are left out.
func ExportMrpack(ctx context.Context, in *instance.Instance, gameDir, dest string, opt ExportOptions) (*ExportResult, error) {
	res := &ExportResult{Path: dest, Left: []string{}}
	ix := MrIndex{FormatVersion: 1, Game: "minecraft", VersionID: nonEmpty(opt.Version, "1.0.0"),
		Name: nonEmpty(opt.Name, in.Name), Summary: opt.Summary, Files: []MrFile{},
		Dependencies: map[string]string{"minecraft": in.GameVersion}}
	if key, ok := mrLoaderKeys[in.Loader]; ok && in.LoaderVersion != "" {
		ix.Dependencies[key] = in.LoaderVersion
	}
	var ext []External
	for _, c := range sortedContent(in) {
		if !c.Enabled {
			continue
		}
		switch c.Source {
		case instance.SourceModrinth:
			url := c.DownloadURL
			if !MrAllowedHost(url) && opt.ModrinthVersion != nil && c.VersionID != "" {
				if v, err := opt.ModrinthVersion(ctx, c.VersionID); err == nil {
					if f, ok := v.PrimaryFile(); ok {
						url = f.URL
					}
				}
			}
			h, err := hashing.File(filePath(gameDir, c))
			if err != nil || !MrAllowedHost(url) {
				res.Left = append(res.Left, c.Title)
				continue
			}
			st, _ := os.Stat(filePath(gameDir, c))
			ix.Files = append(ix.Files, MrFile{
				Path:      instance.Folder(c.Type) + "/" + c.FileName,
				Hashes:    map[string]string{"sha1": h.SHA1, "sha512": h.SHA512},
				Env:       &MrEnv{Client: "required", Server: "optional"},
				Downloads: []string{url},
				FileSize:  st.Size(),
			})
			res.Referenced++
		case instance.SourceCurseForge:
			ext = append(ext, toExternal(c))
			res.External++
		default:
			res.Left = append(res.Left, c.Title)
		}
	}
	return res, writeZip(dest, func(zw *zip.Writer) error {
		if err := writeJSON(zw, "modrinth.index.json", ix); err != nil {
			return err
		}
		if len(ext) > 0 {
			if err := writeJSON(zw, ExternalName, ExternalList{Note: externalNote, Items: ext}); err != nil {
				return err
			}
		}
		return addOverrides(zw, gameDir, "overrides/")
	})
}

const externalNote = "Mods from the other platform. Nexo installs them from their official page; other launchers can ignore this file."

// ExportCurseForge writes a CurseForge modpack .zip (manifest.json + modlist.html).
// CurseForge mods are referenced by project/file id; Modrinth mods go into nexo-external.json.
func ExportCurseForge(in *instance.Instance, gameDir, dest string, opt ExportOptions) (*ExportResult, error) {
	res := &ExportResult{Path: dest, Left: []string{}}
	var m CFManifest
	m.Minecraft.Version = in.GameVersion
	if id := CFLoaderID(in.Loader, in.LoaderVersion); id != "" {
		m.Minecraft.ModLoaders = []CFLoader{{ID: id, Primary: true}}
	} else {
		m.Minecraft.ModLoaders = []CFLoader{}
	}
	m.ManifestType, m.ManifestVersion = "minecraftModpack", 1
	m.Name, m.Version, m.Author, m.Overrides = nonEmpty(opt.Name, in.Name), nonEmpty(opt.Version, "1.0.0"), opt.Author, "overrides"
	m.Files = []CFFile{}
	var ext []External
	var credits []instance.Content
	for _, c := range sortedContent(in) {
		if !c.Enabled {
			continue
		}
		switch c.Source {
		case instance.SourceCurseForge:
			pid, err1 := strconv.Atoi(c.ProjectID)
			fid, err2 := strconv.Atoi(c.VersionID)
			if err1 != nil || err2 != nil {
				res.Left = append(res.Left, c.Title)
				continue
			}
			m.Files = append(m.Files, CFFile{ProjectID: pid, FileID: fid, Required: true})
			credits = append(credits, c)
			res.Referenced++
		case instance.SourceModrinth:
			ext = append(ext, toExternal(c))
			credits = append(credits, c)
			res.External++
		default:
			res.Left = append(res.Left, c.Title)
		}
	}
	return res, writeZip(dest, func(zw *zip.Writer) error {
		if err := writeJSON(zw, "manifest.json", m); err != nil {
			return err
		}
		w, err := zw.Create("modlist.html")
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, modlistHTML(credits)); err != nil {
			return err
		}
		if len(ext) > 0 {
			if err := writeJSON(zw, ExternalName, ExternalList{Note: externalNote, Items: ext}); err != nil {
				return err
			}
		}
		return addOverrides(zw, gameDir, "overrides/")
	})
}

// modlistHTML credits every mod with author and link.
func modlistHTML(list []instance.Content) string {
	var b strings.Builder
	b.WriteString("<ul>\n")
	for _, c := range list {
		by := ""
		if c.Author != "" {
			by = " (by " + html.EscapeString(c.Author) + ")"
		}
		fmt.Fprintf(&b, "<li><a href=\"%s\">%s</a>%s</li>\n", html.EscapeString(c.PageURL), html.EscapeString(c.Title), by)
	}
	b.WriteString("</ul>\n")
	return b.String()
}

// ExportFolder copies the whole instance folder as a local backup (it may contain mod jars:
// it is for the user's own use only, never for sharing).
func ExportFolder(in *instance.Instance, gameDir, destDir string, progress func(done, total int)) (*ExportResult, error) {
	target := filepath.Join(destDir, instance.Slug(in.Name)+"-"+time.Now().Format("2006-01-02-150405"))
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	if err := CopyFolder(gameDir, target, progress); err != nil {
		return nil, err
	}
	meta := *in
	meta.Pack = in.Pack
	b, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(filepath.Join(target, FolderMetaName), b, 0o644); err != nil {
		return nil, err
	}
	return &ExportResult{Path: target, Left: []string{}}, nil
}

func nonEmpty(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func writeZip(dest string, fill func(zw *zip.Writer) error) error {
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	err = fill(zw)
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	os.Remove(dest)
	return os.Rename(tmp, dest)
}

func writeJSON(zw *zip.Writer, name string, v any) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// addOverrides copies settings folders and files (never mods) under prefix.
func addOverrides(zw *zip.Writer, gameDir, prefix string) error {
	add := func(p string) error {
		rel, err := filepath.Rel(gameDir, p)
		if err != nil {
			return err
		}
		w, err := zw.Create(prefix + filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	}
	for _, d := range OverrideDirs {
		root := filepath.Join(gameDir, d)
		if _, err := os.Stat(root); err != nil {
			continue
		}
		err := filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || e.Type()&os.ModeSymlink != 0 {
				return err
			}
			low := strings.ToLower(e.Name())
			if strings.HasSuffix(low, ".jar") || strings.HasSuffix(low, ".jar.disabled") {
				return nil // never ship jars inside overrides
			}
			return add(p)
		})
		if err != nil {
			return err
		}
	}
	for _, f := range OverrideFiles {
		p := filepath.Join(gameDir, f)
		if _, err := os.Stat(p); err == nil {
			if err := add(p); err != nil {
				return err
			}
		}
	}
	return nil
}
