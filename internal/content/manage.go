package content

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/hashing"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

var types = []string{"mod", "resourcepack", "shader"}

func allowedExt(contentType, name string) bool {
	n := strings.ToLower(strings.TrimSuffix(name, instance.DisabledSuffix))
	if contentType == "mod" {
		return strings.HasSuffix(n, ".jar")
	}
	return strings.HasSuffix(n, ".zip")
}

// Sync makes the instance's list match the files on disk: unknown files become
// manual entries, missing files are dropped, and .disabled files are disabled.
// It returns true when something changed.
func Sync(gameDir string, in *instance.Instance) (bool, error) {
	changed := false
	onDisk := map[string]bool{} // type|lowername
	for _, ct := range types {
		dir := filepath.Join(gameDir, instance.Folder(ct))
		entries, err := os.ReadDir(dir)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return false, err
		}
		for _, e := range entries {
			if e.IsDir() || !allowedExt(ct, e.Name()) {
				continue
			}
			enabled := !strings.HasSuffix(e.Name(), instance.DisabledSuffix)
			name := strings.TrimSuffix(e.Name(), instance.DisabledSuffix)
			onDisk[ct+"|"+strings.ToLower(name)] = true
			idx := in.FindFile(ct, name)
			if idx < 0 {
				c := instance.Content{FileName: name, Type: ct, Source: instance.SourceManual, Enabled: enabled, Title: titleFromFile(name)}
				if ct == "mod" {
					if meta, err := ReadModMeta(filepath.Join(dir, e.Name())); err == nil && meta.Name != "" {
						c.Title, c.Author, c.VersionNumber = meta.Name, meta.Authors, meta.Version
					}
				}
				if info, err := e.Info(); err == nil {
					c.Size = info.Size()
				}
				in.Content = append(in.Content, c)
				changed = true
			} else if in.Content[idx].Enabled != enabled {
				in.Content[idx].Enabled = enabled
				changed = true
			}
		}
	}
	kept := in.Content[:0]
	for _, c := range in.Content {
		if onDisk[c.Type+"|"+strings.ToLower(c.FileName)] {
			kept = append(kept, c)
		} else {
			changed = true
		}
	}
	in.Content = kept
	return changed, nil
}

var versionTail = regexp.MustCompile(`[-_+ ](mc)?v?\d+(\.\d+)+[\w.+-]*$`)

// titleFromFile guesses a readable title: "sodium-fabric-0.5.3+mc1.20.1.jar" → "sodium-fabric".
func titleFromFile(name string) string {
	base := strings.TrimSuffix(strings.TrimSuffix(name, ".jar"), ".zip")
	if t := versionTail.ReplaceAllString(base, ""); t != "" {
		return t
	}
	return base
}

// ModMeta is what a mod jar says about itself.
type ModMeta struct {
	ID      string
	Name    string
	Version string
	Authors string
}

// ReadModMeta reads fabric.mod.json, quilt.mod.json, (neoforge.)mods.toml or mcmod.info.
func ReadModMeta(path string) (ModMeta, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return ModMeta{}, err
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	read := func(name string) ([]byte, bool) {
		f, ok := files[name]
		if !ok {
			return nil, false
		}
		rc, err := f.Open()
		if err != nil {
			return nil, false
		}
		defer rc.Close()
		b, err := io.ReadAll(io.LimitReader(rc, 1<<20))
		return b, err == nil
	}
	if b, ok := read("fabric.mod.json"); ok {
		return parseFabric(b), nil
	}
	if b, ok := read("quilt.mod.json"); ok {
		var q struct {
			Loader struct {
				ID       string `json:"id"`
				Version  string `json:"version"`
				Metadata struct {
					Name         string         `json:"name"`
					Contributors map[string]any `json:"contributors"`
				} `json:"metadata"`
			} `json:"quilt_loader"`
		}
		if json.Unmarshal(b, &q) == nil {
			var names []string
			for n := range q.Loader.Metadata.Contributors {
				names = append(names, n)
			}
			return ModMeta{ID: q.Loader.ID, Name: q.Loader.Metadata.Name, Version: q.Loader.Version, Authors: strings.Join(names, ", ")}, nil
		}
	}
	for _, n := range []string{"META-INF/neoforge.mods.toml", "META-INF/mods.toml"} {
		if b, ok := read(n); ok {
			return parseModsToml(string(b)), nil
		}
	}
	if b, ok := read("mcmod.info"); ok {
		var list []struct {
			ModID   string   `json:"modid"`
			Name    string   `json:"name"`
			Version string   `json:"version"`
			Authors []string `json:"authorList"`
		}
		if json.Unmarshal(b, &list) == nil && len(list) > 0 {
			return ModMeta{ID: list[0].ModID, Name: list[0].Name, Version: list[0].Version, Authors: strings.Join(list[0].Authors, ", ")}, nil
		}
	}
	return ModMeta{}, errors.New("no mod metadata")
}

func parseFabric(b []byte) ModMeta {
	var f struct {
		ID      string            `json:"id"`
		Name    string            `json:"name"`
		Version string            `json:"version"`
		Authors []json.RawMessage `json:"authors"`
	}
	if json.Unmarshal(b, &f) != nil {
		return ModMeta{}
	}
	var names []string
	for _, a := range f.Authors {
		var s string
		if json.Unmarshal(a, &s) == nil {
			names = append(names, s)
			continue
		}
		var o struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(a, &o) == nil && o.Name != "" {
			names = append(names, o.Name)
		}
	}
	return ModMeta{ID: f.ID, Name: f.Name, Version: f.Version, Authors: strings.Join(names, ", ")}
}

var tomlKV = regexp.MustCompile(`(?m)^\s*(modId|displayName|version|authors)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

// parseModsToml reads the first [[mods]] entry of a Forge/NeoForge mods.toml (enough for display).
func parseModsToml(s string) ModMeta {
	if i := strings.Index(s, "[[mods]]"); i >= 0 {
		s = s[i:]
		if j := strings.Index(s[8:], "[["); j >= 0 {
			s = s[:8+j]
		}
	}
	var m ModMeta
	for _, kv := range tomlKV.FindAllStringSubmatch(s, -1) {
		v := kv[2] + kv[3]
		switch kv[1] {
		case "modId":
			m.ID = v
		case "displayName":
			m.Name = v
		case "version":
			if v != "${file.jarVersion}" {
				m.Version = v
			}
		case "authors":
			m.Authors = v
		}
	}
	return m
}

// DetectType guesses what a dropped file is.
func DetectType(path string) (string, error) {
	low := strings.ToLower(path)
	switch {
	case strings.HasSuffix(low, ".jar"):
		return "mod", nil
	case strings.HasSuffix(low, ".zip"):
		zr, err := zip.OpenReader(path)
		if err != nil {
			return "", err
		}
		defer zr.Close()
		for _, f := range zr.File {
			n := strings.ToLower(f.Name)
			if strings.HasPrefix(n, "shaders/") {
				return "shader", nil
			}
		}
		return "resourcepack", nil
	}
	return "", fmt.Errorf("%s: only .jar mods and .zip resource/shader packs can be added", filepath.Base(path))
}

// AddFiles copies dropped files into the right folders. Existing files are not overwritten.
func AddFiles(gameDir string, in *instance.Instance, paths []string) (added []instance.Content, errs []string) {
	for _, p := range paths {
		ct, err := DetectType(p)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		name := filepath.Base(p)
		dest := filepath.Join(gameDir, instance.Folder(ct), name)
		if in.FindFile(ct, name) >= 0 {
			errs = append(errs, name+": already in this instance")
			continue
		}
		if err := copyFile(p, dest); err != nil {
			errs = append(errs, name+": "+err.Error())
			continue
		}
		c := instance.Content{FileName: name, Type: ct, Source: instance.SourceManual, Enabled: true, Title: titleFromFile(name)}
		if ct == "mod" {
			if meta, err := ReadModMeta(dest); err == nil && meta.Name != "" {
				c.Title, c.Author, c.VersionNumber = meta.Name, meta.Authors, meta.Version
			}
		}
		if st, err := os.Stat(dest); err == nil {
			c.Size = st.Size()
		}
		in.Content = append(in.Content, c)
		added = append(added, c)
	}
	return added, errs
}

func copyFile(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dest)
		return err
	}
	return out.Close()
}

// SetEnabled renames a file to or from its .disabled name.
func SetEnabled(gameDir string, in *instance.Instance, contentType, fileName string, enabled bool) error {
	idx := in.FindFile(contentType, fileName)
	if idx < 0 {
		return fmt.Errorf("%s is not in this instance", fileName)
	}
	c := &in.Content[idx]
	if c.Enabled == enabled {
		return nil
	}
	dir := filepath.Join(gameDir, instance.Folder(c.Type))
	from, to := filepath.Join(dir, c.FileName), filepath.Join(dir, c.FileName+instance.DisabledSuffix)
	if !enabled {
		if err := os.Rename(from, to); err != nil {
			return err
		}
	} else if err := os.Rename(to, from); err != nil {
		return err
	}
	c.Enabled = enabled
	return nil
}

// Remove deletes a content file and its entry.
func Remove(gameDir string, in *instance.Instance, contentType, fileName string) error {
	idx := in.FindFile(contentType, fileName)
	if idx < 0 {
		return fmt.Errorf("%s is not in this instance", fileName)
	}
	c := in.Content[idx]
	name := c.FileName
	if !c.Enabled {
		name += instance.DisabledSuffix
	}
	if err := os.Remove(filepath.Join(gameDir, instance.Folder(c.Type), name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	in.Content = append(in.Content[:idx], in.Content[idx+1:]...)
	return nil
}

// IdentifyAPI is what identification needs from both platforms.
type IdentifyAPI struct {
	ModrinthByHash   func(ctx context.Context, sha1s []string) (map[string]modrinth.Version, error)
	ModrinthProjects func(ctx context.Context, ids []string) ([]modrinth.Project, error)
	ModrinthTeam     func(ctx context.Context, teamID string) ([]modrinth.TeamMember, error)
	CF               *curseforge.Client // nil without a key
}

// LiveIdentify uses the real APIs.
func LiveIdentify(cf *curseforge.Client) IdentifyAPI {
	return IdentifyAPI{
		ModrinthByHash: func(ctx context.Context, h []string) (map[string]modrinth.Version, error) {
			return modrinth.VersionsFromHashes(ctx, h, "sha1")
		},
		ModrinthProjects: modrinth.GetProjects,
		ModrinthTeam:     modrinth.GetTeam,
		CF:               cf,
	}
}

// Identify looks up manual files on Modrinth (by SHA1) then CurseForge (by
// fingerprint) so they can be updated later. It returns how many were identified.
func Identify(ctx context.Context, gameDir string, in *instance.Instance, api IdentifyAPI) (int, error) {
	type item struct {
		idx int
		h   hashing.Hashes
	}
	var items []item
	for i, c := range in.Content {
		if c.Source != instance.SourceManual {
			continue
		}
		name := c.FileName
		if !c.Enabled {
			name += instance.DisabledSuffix
		}
		h, err := hashing.File(filepath.Join(gameDir, instance.Folder(c.Type), name))
		if err != nil {
			continue
		}
		in.Content[i].SHA1 = h.SHA1
		items = append(items, item{i, h})
	}
	if len(items) == 0 {
		return 0, nil
	}
	found := 0

	// Modrinth first.
	var sums []string
	for _, it := range items {
		sums = append(sums, it.h.SHA1)
	}
	byHash, err := api.ModrinthByHash(ctx, sums)
	if err != nil {
		return 0, err
	}
	var projectIDs []string
	for _, v := range byHash {
		projectIDs = append(projectIDs, v.ProjectID)
	}
	projects := map[string]modrinth.Project{}
	if len(projectIDs) > 0 {
		ps, err := api.ModrinthProjects(ctx, projectIDs)
		if err != nil {
			return 0, err
		}
		for _, p := range ps {
			projects[p.ID] = p
		}
	}
	var rest []item
	for _, it := range items {
		v, ok := byHash[it.h.SHA1]
		if !ok {
			rest = append(rest, it)
			continue
		}
		c := &in.Content[it.idx]
		p := projects[v.ProjectID]
		c.Source, c.ProjectID, c.VersionID, c.VersionNumber = instance.SourceModrinth, v.ProjectID, v.ID, v.VersionNumber
		if p.Title != "" {
			c.Title, c.IconURL, c.PageURL = p.Title, p.IconURL, modrinth.ProjectURL(p.ProjectType, p.Slug)
			if api.ModrinthTeam != nil && p.Team != "" {
				if ms, err := api.ModrinthTeam(ctx, p.Team); err == nil {
					c.Author = teamOwner(ms)
				}
			}
		}
		if f, ok := v.PrimaryFile(); ok {
			c.DownloadURL = f.URL
		}
		found++
	}

	// Then CurseForge for whatever is left.
	if api.CF == nil || len(rest) == 0 {
		return found, nil
	}
	var fps []uint32
	byFP := map[uint32]int{}
	for _, it := range rest {
		fps = append(fps, it.h.Fingerprint)
		byFP[it.h.Fingerprint] = it.idx
	}
	matches, err := api.CF.MatchFingerprints(ctx, fps)
	if err != nil {
		return found, err
	}
	var modIDs []int
	for _, m := range matches {
		modIDs = append(modIDs, m.File.ModID)
	}
	mods := map[int]curseforge.Mod{}
	if len(modIDs) > 0 {
		if ms, err := api.CF.GetMods(ctx, modIDs); err == nil {
			for _, m := range ms {
				mods[m.ID] = m
			}
		}
	}
	for _, m := range matches {
		idx, ok := byFP[m.File.FileFingerprint]
		if !ok {
			continue
		}
		c := &in.Content[idx]
		c.Source, c.ProjectID, c.VersionID, c.VersionNumber = instance.SourceCurseForge, strconv.Itoa(m.File.ModID), strconv.Itoa(m.File.ID), m.File.DisplayName
		if mod, ok := mods[m.File.ModID]; ok {
			c.Title, c.Author, c.PageURL, c.IconURL = mod.Name, mod.AuthorNames(), mod.PageURL(), mod.IconURL()
		}
		c.DownloadURL = m.File.DownloadURL
		found++
	}
	return found, nil
}
