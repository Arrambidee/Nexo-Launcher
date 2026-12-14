// Package minecraft reads Mojang's version metadata.
package minecraft

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/httpx"
)

// ManifestURL is Mojang's version list.
var ManifestURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

// VersionRef is one entry of the version list.
type VersionRef struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // release, snapshot, old_beta, old_alpha
	URL         string    `json:"url"`
	ReleaseTime time.Time `json:"releaseTime"`
	SHA1        string    `json:"sha1"`
}

// Manifest is the full version list.
type Manifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`
	Versions []VersionRef `json:"versions"`
}

// Find returns the entry for a version id.
func (m *Manifest) Find(id string) (VersionRef, bool) {
	for _, v := range m.Versions {
		if v.ID == id {
			return v, true
		}
	}
	return VersionRef{}, false
}

// Releases returns only release versions (newest first).
func (m *Manifest) Releases() []VersionRef {
	var out []VersionRef
	for _, v := range m.Versions {
		if v.Type == "release" {
			out = append(out, v)
		}
	}
	return out
}

// ManifestCache downloads the manifest once per run and keeps a copy on disk
// so the app still lists versions when offline.
type ManifestCache struct {
	Path string
	mu   sync.Mutex
	m    *Manifest
	at   time.Time
}

// Get returns the manifest, refreshing it at most every 30 minutes.
func (c *ManifestCache) Get(ctx context.Context) (*Manifest, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m != nil && time.Since(c.at) < 30*time.Minute {
		return c.m, nil
	}
	var m Manifest
	err := httpx.GetJSON(ctx, ManifestURL, nil, &m)
	if err == nil {
		c.m, c.at = &m, time.Now()
		if c.Path != "" {
			if b, e := json.Marshal(m); e == nil {
				_ = os.MkdirAll(filepath.Dir(c.Path), 0o755)
				_ = os.WriteFile(c.Path, b, 0o644)
			}
		}
		return c.m, nil
	}
	if c.m != nil {
		return c.m, nil
	}
	if c.Path != "" {
		if b, e := os.ReadFile(c.Path); e == nil && json.Unmarshal(b, &m) == nil {
			c.m = &m
			return c.m, nil
		}
	}
	return nil, err
}
