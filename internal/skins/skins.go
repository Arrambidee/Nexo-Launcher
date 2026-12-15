// Package skins keeps the user's saved skins (name, model, PNG) so they can switch with
// one click, like the official launcher's skin library. Files live in <data>/skins.
package skins

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/auth"
)

// Saved is one skin in the library.
type Saved struct {
	ID      string `json:"id"` // from the PNG's hash, so the same image is saved once
	Name    string `json:"name"`
	Variant string `json:"variant"` // classic or slim
	URL     string `json:"url"`     // Mojang texture URL from the last time it was worn
	Added   int64  `json:"added"`   // unix milliseconds
}

// Library is the skins folder.
type Library struct {
	dir string
	mu  sync.Mutex
}

func New(dir string) *Library { return &Library{dir: dir} }

const maxName = 40

func (l *Library) index() string         { return filepath.Join(l.dir, "skins.json") }
func (l *Library) Path(id string) string { return filepath.Join(l.dir, id+".png") }

func (l *Library) load() ([]Saved, error) {
	data, err := os.ReadFile(l.index())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Saved
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (l *Library) save(list []Saved) error {
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := l.index() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, l.index())
}

// List returns the saved skins, oldest first, skipping any whose PNG went missing.
func (l *Library) List() ([]Saved, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	list, err := l.load()
	if err != nil {
		return nil, err
	}
	out := list[:0]
	for _, s := range list {
		if _, err := os.Stat(l.Path(s.ID)); err == nil {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Added < out[j].Added })
	return out, nil
}

// Add saves a skin. If the same image is already saved, that entry is returned as is.
func (l *Library) Add(data []byte, name, variant, url string) (Saved, error) {
	if err := auth.CheckSkin(data); err != nil {
		return Saved{}, err
	}
	sum := sha1.Sum(data)
	id := hex.EncodeToString(sum[:])[:16]

	l.mu.Lock()
	defer l.mu.Unlock()
	list, err := l.load()
	if err != nil {
		return Saved{}, err
	}
	for i, s := range list {
		if s.ID == id {
			if url != "" && s.URL != url {
				list[i].URL = url
				if err := l.save(list); err != nil {
					return Saved{}, err
				}
			}
			return list[i], nil
		}
	}
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return Saved{}, err
	}
	if err := os.WriteFile(l.Path(id), data, 0o644); err != nil {
		return Saved{}, err
	}
	s := Saved{ID: id, Name: cleanName(name), Variant: cleanVariant(variant), URL: url, Added: time.Now().UnixMilli()}
	list = append(list, s)
	return s, l.save(list)
}

// Update renames a skin and sets its model.
func (l *Library) Update(id, name, variant string) error {
	return l.edit(id, func(s *Saved) {
		s.Name = cleanName(name)
		v := cleanVariant(variant)
		if v != s.Variant {
			s.URL = "" // worn with the other model, so it is not the one in use any more
		}
		s.Variant = v
	})
}

// SetURL records the texture URL Mojang gave the skin when it was put on.
func (l *Library) SetURL(id, url string) error {
	return l.edit(id, func(s *Saved) { s.URL = url })
}

// Remove deletes a skin and its PNG.
func (l *Library) Remove(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	list, err := l.load()
	if err != nil {
		return err
	}
	out := list[:0]
	found := false
	for _, s := range list {
		if s.ID == id {
			found = true
			continue
		}
		out = append(out, s)
	}
	if !found {
		return errors.New("skin not found")
	}
	if err := l.save(out); err != nil {
		return err
	}
	_ = os.Remove(l.Path(id))
	return nil
}

// Get returns one skin.
func (l *Library) Get(id string) (Saved, error) {
	list, err := l.List()
	if err != nil {
		return Saved{}, err
	}
	for _, s := range list {
		if s.ID == id {
			return s, nil
		}
	}
	return Saved{}, errors.New("skin not found")
}

func (l *Library) edit(id string, fn func(*Saved)) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	list, err := l.load()
	if err != nil {
		return err
	}
	for i := range list {
		if list[i].ID == id {
			fn(&list[i])
			return l.save(list)
		}
	}
	return errors.New("skin not found")
}

func cleanName(name string) string {
	name = strings.TrimSpace(strings.Join(strings.Fields(name), " "))
	if name == "" {
		name = "Skin"
	}
	if r := []rune(name); len(r) > maxName {
		name = string(r[:maxName])
	}
	return name
}

func cleanVariant(v string) string {
	if strings.EqualFold(v, "slim") {
		return "slim"
	}
	return "classic"
}
