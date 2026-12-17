// Package worlds lists an instance's saved worlds and servers and keeps track of
// the data packs Nexo put into each world.
package worlds

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Datapack is one file or folder inside a world's datapacks folder.
type Datapack struct {
	FileName      string `json:"fileName"`
	Title         string `json:"title"`
	Author        string `json:"author,omitempty"`
	PageURL       string `json:"pageUrl,omitempty"`
	IconURL       string `json:"iconUrl,omitempty"`
	Source        string `json:"source"` // modrinth, curseforge or manual
	ProjectID     string `json:"projectId,omitempty"`
	VersionNumber string `json:"versionNumber,omitempty"`
}

// World is one folder in saves/.
type World struct {
	Folder     string     `json:"folder"` // what quick play needs
	Name       string     `json:"name"`
	LastPlayed int64      `json:"lastPlayed"` // unix ms, 0 if unknown
	Mode       int        `json:"mode"`       // 0 survival, 1 creative, 2 adventure, 3 spectator
	Hardcore   bool       `json:"hardcore"`
	Version    string     `json:"version,omitempty"`
	Icon       string     `json:"icon,omitempty"` // data: URL of icon.png
	Datapacks  []Datapack `json:"datapacks"`
}

// Server is one entry of the game's multiplayer list (servers.dat).
type Server struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Icon    string `json:"icon,omitempty"` // data: URL
}

// MetaFile is where Nexo keeps author/page info of installed data packs, inside the
// instance folder (not the game folder, so the game never sees it).
const MetaFile = "datapacks.json"

var metaMu sync.Mutex

type meta map[string]map[string]Datapack // world folder → file name → info

func readMeta(path string) meta {
	m := meta{}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func writeMeta(path string, m meta) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ErrBadWorld is returned for a world name that isn't a plain folder in saves/.
var ErrBadWorld = errors.New("world not found")

// WorldDir checks the world folder name and returns its path.
func WorldDir(gameDir, world string) (string, error) {
	if world == "" || world == "." || world == ".." || strings.ContainsAny(world, `/\:`) {
		return "", ErrBadWorld
	}
	dir := filepath.Join(gameDir, "saves", world)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", ErrBadWorld
	}
	return dir, nil
}

// DatapackDir is saves/<world>/datapacks (created if missing).
func DatapackDir(gameDir, world string) (string, error) {
	dir, err := WorldDir(gameDir, world)
	if err != nil {
		return "", err
	}
	dp := filepath.Join(dir, "datapacks")
	return dp, os.MkdirAll(dp, 0o755)
}

func iconData(path string) string {
	st, err := os.Stat(path)
	if err != nil || st.Size() > 256<<10 {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}

func str(m map[string]any, k string) string { s, _ := m[k].(string); return s }
func num(m map[string]any, k string) int64  { n, _ := m[k].(int64); return n }
func sub(m map[string]any, k string) map[string]any {
	s, _ := m[k].(map[string]any)
	return s
}

// List reads every world in gameDir/saves, newest first. metaPath is the instance's MetaFile.
func List(gameDir, metaPath string) ([]World, error) {
	entries, err := os.ReadDir(filepath.Join(gameDir, "saves"))
	if errors.Is(err, os.ErrNotExist) {
		return []World{}, nil
	}
	if err != nil {
		return nil, err
	}
	metaMu.Lock()
	m := readMeta(metaPath)
	metaMu.Unlock()
	out := []World{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(gameDir, "saves", e.Name())
		w := World{Folder: e.Name(), Name: e.Name(), Datapacks: []Datapack{}}
		root, err := ReadNBTFile(filepath.Join(dir, "level.dat"))
		if err != nil {
			continue // not a world (or a broken one)
		}
		if d := sub(root, "Data"); d != nil {
			if n := str(d, "LevelName"); n != "" {
				w.Name = n
			}
			w.LastPlayed = num(d, "LastPlayed")
			w.Mode = int(num(d, "GameType"))
			w.Hardcore = num(d, "hardcore") != 0
			if v := sub(d, "Version"); v != nil {
				w.Version = str(v, "Name")
			}
		}
		if w.LastPlayed == 0 {
			if info, err := e.Info(); err == nil {
				w.LastPlayed = info.ModTime().UnixMilli()
			}
		}
		w.Icon = iconData(filepath.Join(dir, "icon.png"))
		w.Datapacks = listDatapacks(filepath.Join(dir, "datapacks"), m[e.Name()])
		out = append(out, w)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastPlayed > out[j].LastPlayed })
	return out, nil
}

func listDatapacks(dir string, known map[string]Datapack) []Datapack {
	out := []Datapack{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && !strings.EqualFold(filepath.Ext(name), ".zip") {
			continue
		}
		if d, ok := known[name]; ok {
			out = append(out, d)
			continue
		}
		title := strings.TrimSuffix(name, filepath.Ext(name))
		if !e.IsDir() {
			title = strings.ReplaceAll(title, "_", " ")
		}
		out = append(out, Datapack{FileName: name, Title: title, Source: "manual"})
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title) })
	return out
}

// AddDatapack remembers who made a data pack Nexo installed.
func AddDatapack(metaPath, world string, d Datapack) error {
	metaMu.Lock()
	defer metaMu.Unlock()
	m := readMeta(metaPath)
	if m[world] == nil {
		m[world] = map[string]Datapack{}
	}
	m[world][d.FileName] = d
	return writeMeta(metaPath, m)
}

// HasProject reports whether a world already has a data pack from that project.
func HasProject(metaPath, gameDir, world, source, projectID string) bool {
	metaMu.Lock()
	m := readMeta(metaPath)
	metaMu.Unlock()
	for name, d := range m[world] {
		if d.Source == source && d.ProjectID == projectID {
			if _, err := os.Stat(filepath.Join(gameDir, "saves", world, "datapacks", name)); err == nil {
				return true
			}
		}
	}
	return false
}

// RemoveDatapack deletes a data pack file (or folder) from a world.
func RemoveDatapack(gameDir, metaPath, world, file string) error {
	dir, err := DatapackDir(gameDir, world)
	if err != nil {
		return err
	}
	if file == "" || file != filepath.Base(file) || file == "." || file == ".." {
		return errors.New("bad file name")
	}
	if err := os.RemoveAll(filepath.Join(dir, file)); err != nil {
		return err
	}
	metaMu.Lock()
	defer metaMu.Unlock()
	m := readMeta(metaPath)
	if m[world] != nil {
		delete(m[world], file)
		return writeMeta(metaPath, m)
	}
	return nil
}

// Servers reads the multiplayer list the game keeps in servers.dat.
func Servers(gameDir string) []Server {
	out := []Server{}
	root, err := ReadNBTFile(filepath.Join(gameDir, "servers.dat"))
	if err != nil {
		return out
	}
	list, _ := root["servers"].([]any)
	for _, x := range list {
		s, ok := x.(map[string]any)
		if !ok || str(s, "ip") == "" {
			continue
		}
		sv := Server{Name: str(s, "name"), Address: str(s, "ip")}
		if icon := str(s, "icon"); icon != "" && len(icon) < 256<<10 {
			sv.Icon = "data:image/png;base64," + icon
		}
		out = append(out, sv)
	}
	return out
}
