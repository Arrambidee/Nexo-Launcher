package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesDefaults(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Get(); got != Defaults() {
		t.Fatalf("got %+v, want defaults", got)
	}
	for _, sub := range []string{"config.json", "instances", "cache", "java"} {
		if _, err := os.Stat(filepath.Join(dir, sub)); err != nil {
			t.Errorf("missing %s: %v", sub, err)
		}
	}
}

func TestSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	c := s.Get()
	c.CurseForgeAPIKey = "test-key"
	c.MemoryMB = 8192
	c.LaunchMode = "nonsense"
	saved, err := s.Save(c)
	if err != nil {
		t.Fatal(err)
	}
	if saved.LaunchMode != LaunchDirect {
		t.Errorf("invalid launch mode not normalized: %q", saved.LaunchMode)
	}
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := s2.Get()
	if got.CurseForgeAPIKey != "test-key" || got.MemoryMB != 8192 || !got.HasCurseForge() {
		t.Errorf("reload mismatch: %+v", got)
	}
}

func TestBrokenFileIsReplaced(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Get() != Defaults() {
		t.Errorf("expected defaults after broken file")
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json.broken")); err != nil {
		t.Errorf("broken copy not kept: %v", err)
	}
}

func TestMemoryClamp(t *testing.T) {
	c := Config{MemoryMB: 100}
	c.normalize()
	if c.MemoryMB != 4096 {
		t.Errorf("low memory not reset: %d", c.MemoryMB)
	}
	c.MemoryMB = 999999
	c.normalize()
	if c.MemoryMB != 65536 {
		t.Errorf("high memory not clamped: %d", c.MemoryMB)
	}
}

func TestThemeIsNormalized(t *testing.T) {
	for in, want := range map[string]string{"": ThemeWorkshop, "neon": ThemeWorkshop, ThemeDark: ThemeDark, ThemeBSide: ThemeBSide} {
		c := Config{Theme: in}
		c.normalize()
		if c.Theme != want {
			t.Errorf("theme %q became %q, want %q", in, c.Theme, want)
		}
	}
}
