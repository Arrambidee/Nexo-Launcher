// Package instance manages Nexo instances: each one is a folder under
// %APPDATA%\Nexo\instances\<id> with an instance.json and its own game folder.
package instance

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Content sources.
const (
	SourceModrinth   = "modrinth"
	SourceCurseForge = "curseforge"
	SourceManual     = "manual"
)

// DisabledSuffix is appended to a file name to disable it.
const DisabledSuffix = ".disabled"

// Content is one installed mod, resource pack or shader pack.
type Content struct {
	FileName      string `json:"fileName"` // name without the .disabled suffix
	Type          string `json:"type"`     // mod, resourcepack, shader
	Source        string `json:"source"`
	ProjectID     string `json:"projectId,omitempty"`
	VersionID     string `json:"versionId,omitempty"` // Modrinth version id or CurseForge file id
	VersionNumber string `json:"versionNumber,omitempty"`
	Title         string `json:"title"`
	Author        string `json:"author,omitempty"`
	PageURL       string `json:"pageUrl,omitempty"`
	IconURL       string `json:"iconUrl,omitempty"`
	SHA1          string `json:"sha1,omitempty"`
	Enabled       bool   `json:"enabled"`
	Dependency    bool   `json:"dependency,omitempty"` // installed as a required dependency
	Size          int64  `json:"size,omitempty"`
	DownloadURL   string `json:"downloadUrl,omitempty"`
	Side          string `json:"side,omitempty"` // mods: client, server, both or unknown ("" = not checked yet)
}

// Folder is the game subfolder for a content type.
func Folder(contentType string) string {
	switch contentType {
	case "resourcepack":
		return "resourcepacks"
	case "shader":
		return "shaderpacks"
	default:
		return "mods"
	}
}

// Instance is one playable setup.
type Instance struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	GameVersion   string    `json:"gameVersion"`
	Loader        string    `json:"loader"`
	LoaderVersion string    `json:"loaderVersion,omitempty"`
	VersionID     string    `json:"versionId,omitempty"` // version to launch, set once prepared
	JavaComponent string    `json:"javaComponent,omitempty"`
	MemoryMB      int       `json:"memoryMb,omitempty"` // 0 = use the global setting
	Ready         bool      `json:"ready"`
	Created       time.Time `json:"created"`
	LastPlayed    time.Time `json:"lastPlayed,omitempty"`
	// Icon is an image file inside the instance folder chosen by the user (empty = default art).
	Icon    string    `json:"icon,omitempty"`
	Content []Content `json:"content"`
	// Pack remembers where a modpack instance came from (for updates and export).
	Pack *PackInfo `json:"pack,omitempty"`
}

// PackInfo describes the modpack an instance was created from.
type PackInfo struct {
	Source    string `json:"source"`
	ProjectID string `json:"projectId,omitempty"`
	VersionID string `json:"versionId,omitempty"`
	Name      string `json:"name"`
	Version   string `json:"version,omitempty"`
}

// FindContent returns the index of content matching source+project, or -1.
func (in *Instance) FindContent(source, projectID string) int {
	for i, c := range in.Content {
		if c.Source == source && c.ProjectID == projectID && projectID != "" {
			return i
		}
	}
	return -1
}

// FindFile returns the index of content with this file name, or -1.
func (in *Instance) FindFile(contentType, fileName string) int {
	for i, c := range in.Content {
		if Folder(c.Type) == Folder(contentType) && strings.EqualFold(c.FileName, fileName) {
			return i
		}
	}
	return -1
}

// Manager reads and writes instances.
type Manager struct {
	Root string
	mu   sync.Mutex
}

// ErrNotFound is returned for an unknown instance id.
var ErrNotFound = errors.New("instance not found")

func (m *Manager) Dir(id string) string     { return filepath.Join(m.Root, id) }
func (m *Manager) GameDir(id string) string { return filepath.Join(m.Root, id, "minecraft") }
func (m *Manager) file(id string) string    { return filepath.Join(m.Root, id, "instance.json") }

// ContentPath is the absolute path of a content file (respecting enabled/disabled).
func (m *Manager) ContentPath(id string, c Content) string {
	name := c.FileName
	if !c.Enabled {
		name += DisabledSuffix
	}
	return filepath.Join(m.GameDir(id), Folder(c.Type), name)
}

// Slug makes a folder-safe id from a name.
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-")
	}
	if s == "" {
		s = "instance"
	}
	return s
}

func randomSuffix() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// List returns all instances, most recently played (or created) first.
func (m *Manager) List() ([]Instance, error) {
	entries, err := os.ReadDir(m.Root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Instance
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		in, err := m.Get(e.Name())
		if err != nil {
			continue
		}
		out = append(out, *in)
	}
	sort.Slice(out, func(i, j int) bool { return lastUsed(out[i]).After(lastUsed(out[j])) })
	return out, nil
}

func lastUsed(in Instance) time.Time {
	if in.LastPlayed.After(in.Created) {
		return in.LastPlayed
	}
	return in.Created
}

// Get loads one instance.
func (m *Manager) Get(id string) (*Instance, error) {
	if id == "" || strings.ContainsAny(id, `/\.`) {
		return nil, ErrNotFound
	}
	b, err := os.ReadFile(m.file(id))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var in Instance
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, fmt.Errorf("instance %s: %w", id, err)
	}
	in.ID = id
	if in.Content == nil {
		in.Content = []Content{}
	}
	return &in, nil
}

// Save writes an instance atomically.
func (m *Manager) Save(in *Instance) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.save(in)
}

func (m *Manager) save(in *Instance) error {
	if err := os.MkdirAll(m.Dir(in.ID), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(in, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.file(in.ID) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, m.file(in.ID))
}

// Update loads, changes and saves an instance under the lock.
func (m *Manager) Update(id string, fn func(in *Instance) error) (*Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, err := m.Get(id)
	if err != nil {
		return nil, err
	}
	if err := fn(in); err != nil {
		return nil, err
	}
	return in, m.save(in)
}

// Create makes a new instance folder.
func (m *Manager) Create(name, gameVersion, loader, loaderVersion string) (*Instance, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = gameVersion + " " + loader
	}
	if gameVersion == "" {
		return nil, errors.New("pick a Minecraft version")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	id := Slug(name)
	if _, err := os.Stat(m.Dir(id)); err == nil {
		id += "-" + randomSuffix()
	}
	in := &Instance{
		ID: id, Name: name, GameVersion: gameVersion, Loader: loader, LoaderVersion: loaderVersion,
		Created: time.Now(), Content: []Content{},
	}
	for _, sub := range []string{"mods", "resourcepacks", "shaderpacks", "saves", "config"} {
		if err := os.MkdirAll(filepath.Join(m.GameDir(id), sub), 0o755); err != nil {
			return nil, err
		}
	}
	return in, m.save(in)
}

// Delete removes an instance folder completely.
func (m *Manager) Delete(id string) error {
	if _, err := m.Get(id); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return os.RemoveAll(m.Dir(id))
}
