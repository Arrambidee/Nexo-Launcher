package instance

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"My Fabric 1.20.1!": "my-fabric-1-20-1",
		"  ":                "instance",
		"Ñandú pack":        "and-pack",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCreateListGetDelete(t *testing.T) {
	m := &Manager{Root: t.TempDir()}
	a, err := m.Create("Test", "1.20.1", "fabric", "0.15.11")
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.Create("Test", "1.21.1", "neoforge", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID {
		t.Fatal("ids must be unique")
	}
	if _, err := os.Stat(filepath.Join(m.GameDir(a.ID), "mods")); err != nil {
		t.Error("mods folder missing")
	}
	list, err := m.List()
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %v %d", err, len(list))
	}
	got, err := m.Get(a.ID)
	if err != nil || got.GameVersion != "1.20.1" || got.Loader != "fabric" {
		t.Errorf("get: %+v %v", got, err)
	}

	_, err = m.Update(a.ID, func(in *Instance) error {
		in.Content = append(in.Content, Content{FileName: "sodium.jar", Type: "mod", Source: SourceModrinth, ProjectID: "AANobbMI", Enabled: true})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got, _ = m.Get(a.ID)
	if got.FindContent(SourceModrinth, "AANobbMI") != 0 || got.FindFile("mod", "SODIUM.jar") != 0 || got.FindFile("resourcepack", "sodium.jar") != -1 {
		t.Error("find content")
	}
	c := got.Content[0]
	if filepath.Base(m.ContentPath(a.ID, c)) != "sodium.jar" {
		t.Error("enabled path")
	}
	c.Enabled = false
	if filepath.Base(m.ContentPath(a.ID, c)) != "sodium.jar.disabled" {
		t.Error("disabled path")
	}

	if err := m.Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Get(a.ID); err != ErrNotFound {
		t.Errorf("deleted instance still there: %v", err)
	}
	if _, err := m.Get("../etc"); err != ErrNotFound {
		t.Error("path traversal must be rejected")
	}
}

func TestCreateNeedsVersion(t *testing.T) {
	m := &Manager{Root: t.TempDir()}
	if _, err := m.Create("x", "", "vanilla", ""); err == nil {
		t.Error("missing version should fail")
	}
}
