// Package config reads and writes Nexo's settings file
// (%APPDATA%\Nexo\config.json) and knows where Nexo keeps its data.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// AppVersion is shown in the UI and sent in the Modrinth User-Agent.
const AppVersion = "0.5.2-beta"

// Launch modes.
const (
	LaunchBridge = "bridge" // through the official Minecraft Launcher (fallback when not signed in)
	LaunchDirect = "direct" // Nexo starts the game itself with the Microsoft account (default)
)

// Themes.
const (
	ThemeWorkshop = "workshop" // soil and wood (default)
	ThemeDark     = "dark"     // shown as Deepslate / Pizarra
	ThemeBSide    = "bside"    // flat black and white
)

// Config is everything the user can change in Settings.
// Secrets (the CurseForge key) live only here, never in code or logs.
type Config struct {
	CurseForgeAPIKey string `json:"curseforgeApiKey"`
	AzureClientID    string `json:"azureClientId"`
	Language         string `json:"language"`
	Theme            string `json:"theme"`
	// ColorBlind swaps the green/red pairs for blue/orange and adds shapes to the state lights.
	ColorBlind bool   `json:"colorBlind"`
	LaunchMode string `json:"launchMode"`
	MemoryMB   int    `json:"memoryMb"`
	// OfficialLauncherDir is the official launcher's game folder (.minecraft).
	// Empty means %APPDATA%\.minecraft.
	OfficialLauncherDir string `json:"officialLauncherDir"`
	// OfficialLauncherExe overrides launcher detection (path to MinecraftLauncher.exe).
	OfficialLauncherExe string `json:"officialLauncherExe"`
	// DevOfflineLaunch is a hidden developer/test option. Not shown in the UI.
	DevOfflineLaunch bool `json:"devOfflineLaunch,omitempty"`
}

// Defaults returns a fresh config.
func Defaults() Config {
	return Config{Language: "en", Theme: ThemeWorkshop, LaunchMode: LaunchDirect, MemoryMB: 4096}
}

// normalize fixes missing or invalid values after loading.
func (c *Config) normalize() {
	d := Defaults()
	if c.Language == "" {
		c.Language = d.Language
	}
	if c.Theme != ThemeWorkshop && c.Theme != ThemeDark && c.Theme != ThemeBSide {
		c.Theme = d.Theme
	}
	if c.LaunchMode != LaunchBridge && c.LaunchMode != LaunchDirect {
		c.LaunchMode = d.LaunchMode
	}
	if c.MemoryMB < 512 {
		c.MemoryMB = d.MemoryMB
	}
	if c.MemoryMB > 65536 {
		c.MemoryMB = 65536
	}
}

// HasCurseForge reports whether a CurseForge key is configured.
func (c Config) HasCurseForge() bool { return c.CurseForgeAPIKey != "" }

// DefaultDataDir is %APPDATA%\Nexo.
func DefaultDataDir() (string, error) {
	base, err := os.UserConfigDir() // %APPDATA% on Windows
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Nexo"), nil
}

// Store loads and saves the config file in a data directory.
type Store struct {
	dir string
	mu  sync.Mutex
	cfg Config
}

// Open loads config.json from dir, creating the folders and a default file if needed.
func Open(dir string) (*Store, error) {
	s := &Store{dir: dir}
	for _, sub := range []string{"", "instances", "cache", "java"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(s.path())
	switch {
	case errors.Is(err, os.ErrNotExist):
		s.cfg = Defaults()
		if err := s.write(s.cfg); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		cfg := Defaults()
		if err := json.Unmarshal(data, &cfg); err != nil {
			// A broken file shouldn't stop the app: keep a copy and start fresh.
			_ = os.Rename(s.path(), s.path()+".broken")
			cfg = Defaults()
			if err := s.write(cfg); err != nil {
				return nil, err
			}
		}
		cfg.normalize()
		s.cfg = cfg
	}
	return s, nil
}

// Dir is the data directory (%APPDATA%\Nexo).
func (s *Store) Dir() string { return s.dir }

// InstancesDir, CacheDir, JavaDir are subfolders of the data directory.
func (s *Store) InstancesDir() string { return filepath.Join(s.dir, "instances") }
func (s *Store) CacheDir() string     { return filepath.Join(s.dir, "cache") }
func (s *Store) JavaDir() string      { return filepath.Join(s.dir, "java") }

func (s *Store) path() string { return filepath.Join(s.dir, "config.json") }

// Get returns a copy of the current config.
func (s *Store) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// Save validates and writes a new config.
func (s *Store) Save(c Config) (Config, error) {
	c.normalize()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.write(c); err != nil {
		return s.cfg, err
	}
	s.cfg = c
	return c, nil
}

// write saves atomically (temp file + rename) so a crash never leaves half a file.
func (s *Store) write(c Config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	return os.Rename(tmp, s.path())
}
