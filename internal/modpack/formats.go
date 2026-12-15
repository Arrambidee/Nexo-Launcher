// Package modpack imports and exports modpacks: Modrinth .mrpack, CurseForge .zip
// and plain folders. Exported packs only reference mods (Modrinth version URLs,
// CurseForge project/file ids); they never carry Modrinth or CurseForge jars.
package modpack

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ---------- Modrinth .mrpack ----------

// MrFile is one entry of modrinth.index.json.
type MrFile struct {
	Path      string            `json:"path"`
	Hashes    map[string]string `json:"hashes"`
	Env       *MrEnv            `json:"env,omitempty"`
	Downloads []string          `json:"downloads"`
	FileSize  int64             `json:"fileSize"`
}

// MrEnv says where a file is needed.
type MrEnv struct {
	Client string `json:"client"`
	Server string `json:"server"`
}

// MrIndex is modrinth.index.json.
type MrIndex struct {
	FormatVersion int               `json:"formatVersion"`
	Game          string            `json:"game"`
	VersionID     string            `json:"versionId"`
	Name          string            `json:"name"`
	Summary       string            `json:"summary,omitempty"`
	Files         []MrFile          `json:"files"`
	Dependencies  map[string]string `json:"dependencies"`
}

// mrLoaderKeys maps Nexo loader names to .mrpack dependency keys.
var mrLoaderKeys = map[string]string{
	"fabric":   "fabric-loader",
	"quilt":    "quilt-loader",
	"forge":    "forge",
	"neoforge": "neoforge",
}

// LoaderFromMr reads Minecraft version, loader and loader version from the dependencies.
func (ix MrIndex) Loader() (mc, loader, loaderVersion string) {
	mc = ix.Dependencies["minecraft"]
	loader = "vanilla"
	for name, key := range mrLoaderKeys {
		if v, ok := ix.Dependencies[key]; ok {
			return mc, name, v
		}
	}
	return mc, loader, ""
}

// MrAllowedHost reports whether .mrpack downloads may come from this URL (Modrinth's whitelist).
func MrAllowedHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "cdn.modrinth.com", "github.com", "raw.githubusercontent.com", "gitlab.com":
		return true
	}
	return false
}

// ---------- CurseForge .zip ----------

// CFLoader is a loader entry in manifest.json ("forge-47.2.0").
type CFLoader struct {
	ID      string `json:"id"`
	Primary bool   `json:"primary"`
}

// CFFile is a mod reference in manifest.json.
type CFFile struct {
	ProjectID int  `json:"projectID"`
	FileID    int  `json:"fileID"`
	Required  bool `json:"required"`
}

// CFManifest is a CurseForge modpack manifest.json.
type CFManifest struct {
	Minecraft struct {
		Version    string     `json:"version"`
		ModLoaders []CFLoader `json:"modLoaders"`
	} `json:"minecraft"`
	ManifestType    string   `json:"manifestType"`
	ManifestVersion int      `json:"manifestVersion"`
	Name            string   `json:"name"`
	Version         string   `json:"version"`
	Author          string   `json:"author"`
	Files           []CFFile `json:"files"`
	Overrides       string   `json:"overrides"`
}

// ParseCFLoaderID splits "forge-47.2.0" / "fabric-0.15.11" / "neoforge-21.1.1" / "quilt-0.20".
func ParseCFLoaderID(id string) (loader, version string) {
	name, ver, _ := strings.Cut(id, "-")
	switch strings.ToLower(name) {
	case "forge", "fabric", "neoforge", "quilt":
		return strings.ToLower(name), ver
	}
	return "vanilla", ""
}

// Loader returns the primary loader.
func (m CFManifest) Loader() (loader, version string) {
	for _, l := range m.Minecraft.ModLoaders {
		if l.Primary {
			return ParseCFLoaderID(l.ID)
		}
	}
	if len(m.Minecraft.ModLoaders) > 0 {
		return ParseCFLoaderID(m.Minecraft.ModLoaders[0].ID)
	}
	return "vanilla", ""
}

// CFLoaderID builds "forge-47.2.0" for a manifest.
func CFLoaderID(loader, version string) string {
	if loader == "" || loader == "vanilla" {
		return ""
	}
	return loader + "-" + version
}

// ---------- Cross-platform references (Nexo extension) ----------

// ExternalName is the extra file Nexo adds to packs for mods from the other platform.
const ExternalName = "nexo-external.json"

// External is a mod that lives on the other platform than the pack format.
type External struct {
	Source    string `json:"source"` // modrinth or curseforge
	ProjectID string `json:"projectId"`
	VersionID string `json:"versionId"` // Modrinth version id or CurseForge file id
	Type      string `json:"type"`
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	URL       string `json:"url"`
	FileName  string `json:"fileName,omitempty"`
}

// ExternalList is the content of nexo-external.json.
type ExternalList struct {
	Note  string     `json:"note"`
	Items []External `json:"items"`
}

// ---------- Plain folder / CurseForge app instance ----------

// FolderMetaName is written next to a plain-folder backup.
const FolderMetaName = "nexo-instance.json"

// CFInstance is the CurseForge app's minecraftinstance.json (only what we need).
type CFInstance struct {
	Name          string `json:"name"`
	GameVersion   string `json:"gameVersion"`
	BaseModLoader *struct {
		Name             string `json:"name"` // "forge-47.2.0"
		MinecraftVersion string `json:"minecraftVersion"`
	} `json:"baseModLoader"`
}

// ---------- Zip helpers ----------

// SafeJoin joins a zip entry path under root, refusing anything that escapes it.
func SafeJoin(root, name string) (string, error) {
	name = strings.ReplaceAll(name, `\`, "/")
	for _, seg := range strings.Split(name, "/") {
		if seg == ".." {
			return "", fmt.Errorf("unsafe path in pack: %q", name)
		}
	}
	clean := path.Clean("/" + name)[1:]
	if clean == "" || clean == "." || strings.HasPrefix(clean, "../") || strings.Contains(clean, ":") {
		return "", fmt.Errorf("unsafe path in pack: %q", name)
	}
	return filepath.Join(root, filepath.FromSlash(clean)), nil
}

// ReadZipJSON decodes a JSON file inside a zip.
func ReadZipJSON(zr *zip.Reader, name string, out any) error {
	for _, f := range zr.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return json.NewDecoder(io.LimitReader(rc, 64<<20)).Decode(out)
		}
	}
	return os.ErrNotExist
}

// ExtractPrefix copies every entry under prefix (e.g. "overrides/") into dest.
// It returns the relative paths written.
func ExtractPrefix(zr *zip.Reader, prefix, dest string) ([]string, error) {
	var written []string
	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, `\`, "/")
		if !strings.HasPrefix(name, prefix) || strings.HasSuffix(name, "/") {
			continue
		}
		rel := strings.TrimPrefix(name, prefix)
		target, err := SafeJoin(dest, rel)
		if err != nil {
			return written, err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return written, err
		}
		rc, err := f.Open()
		if err != nil {
			return written, err
		}
		out, err := os.Create(target)
		if err != nil {
			rc.Close()
			return written, err
		}
		_, err = io.Copy(out, io.LimitReader(rc, 2<<30))
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return written, err
		}
		written = append(written, rel)
	}
	return written, nil
}

// ErrUnknownFormat is returned for files that are not a known pack.
var ErrUnknownFormat = errors.New("not a Modrinth .mrpack or CurseForge modpack .zip")
