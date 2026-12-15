package content

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/hashing"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for n, b := range files {
		w, _ := zw.Create(n)
		w.Write([]byte(b))
	}
	zw.Close()
	f.Close()
}

func TestReadModMeta(t *testing.T) {
	dir := t.TempDir()
	fab := filepath.Join(dir, "a.jar")
	writeZip(t, fab, map[string]string{"fabric.mod.json": `{"id":"sodium","name":"Sodium","version":"0.5.3","authors":["JellySquid",{"name":"IMS"}]}`})
	m, err := ReadModMeta(fab)
	if err != nil || m.Name != "Sodium" || m.Authors != "JellySquid, IMS" || m.Version != "0.5.3" {
		t.Errorf("fabric: %+v %v", m, err)
	}
	forge := filepath.Join(dir, "b.jar")
	writeZip(t, forge, map[string]string{"META-INF/mods.toml": "modLoader=\"javafml\"\n[[mods]]\nmodId=\"jei\"\nversion=\"${file.jarVersion}\"\ndisplayName=\"Just Enough Items\"\nauthors=\"mezz\"\n[[dependencies.jei]]\nmodId=\"forge\"\n"})
	m, err = ReadModMeta(forge)
	if err != nil || m.Name != "Just Enough Items" || m.ID != "jei" || m.Version != "" || m.Authors != "mezz" {
		t.Errorf("forge: %+v %v", m, err)
	}
}

func TestTitleFromFile(t *testing.T) {
	cases := map[string]string{
		"sodium-fabric-0.5.3+mc1.20.1.jar": "sodium-fabric",
		"jei-1.20.1-forge-15.2.0.27.jar":   "jei",
		"Faithful 32x.zip":                 "Faithful 32x",
	}
	for in, want := range cases {
		if got := titleFromFile(in); got != want {
			t.Errorf("titleFromFile(%q)=%q want %q", in, got, want)
		}
	}
}

func TestSyncEnableRemoveAdd(t *testing.T) {
	game := t.TempDir()
	writeZip(t, filepath.Join(game, "mods", "known.jar"), map[string]string{"x": "1"})
	writeZip(t, filepath.Join(game, "mods", "manual.jar.disabled"), map[string]string{"fabric.mod.json": `{"name":"Manual Mod"}`})
	writeZip(t, filepath.Join(game, "resourcepacks", "pack.zip"), map[string]string{"pack.mcmeta": "{}"})
	os.WriteFile(filepath.Join(game, "mods", "notes.txt"), []byte("ignore"), 0o644)

	in := &instance.Instance{Content: []instance.Content{
		{FileName: "known.jar", Type: "mod", Source: instance.SourceModrinth, Title: "Known", Enabled: true},
		{FileName: "gone.jar", Type: "mod", Source: instance.SourceModrinth, Title: "Gone", Enabled: true},
	}}
	changed, err := Sync(game, in)
	if err != nil || !changed {
		t.Fatalf("sync: %v %v", changed, err)
	}
	if in.FindFile("mod", "gone.jar") >= 0 {
		t.Error("missing file should be dropped")
	}
	i := in.FindFile("mod", "manual.jar")
	if i < 0 || in.Content[i].Enabled || in.Content[i].Title != "Manual Mod" || in.Content[i].Source != instance.SourceManual {
		t.Errorf("manual entry: %+v", in.Content)
	}
	if in.FindFile("resourcepack", "pack.zip") < 0 || len(in.Content) != 3 {
		t.Errorf("content: %+v", in.Content)
	}
	if changed, _ := Sync(game, in); changed {
		t.Error("second sync should change nothing")
	}

	if err := SetEnabled(game, in, "mod", "manual.jar", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "manual.jar")); err != nil {
		t.Error("file not renamed back")
	}
	if err := SetEnabled(game, in, "mod", "known.jar", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "known.jar.disabled")); err != nil {
		t.Error("file not disabled")
	}
	if err := Remove(game, in, "mod", "known.jar"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "known.jar.disabled")); !os.IsNotExist(err) {
		t.Error("disabled file not deleted")
	}

	src := t.TempDir()
	writeZip(t, filepath.Join(src, "new.jar"), map[string]string{"fabric.mod.json": `{"name":"New"}`})
	writeZip(t, filepath.Join(src, "shady.zip"), map[string]string{"shaders/final.fsh": "x"})
	os.WriteFile(filepath.Join(src, "bad.exe"), []byte("x"), 0o644)
	added, errs := AddFiles(game, in, []string{filepath.Join(src, "new.jar"), filepath.Join(src, "shady.zip"), filepath.Join(src, "bad.exe"), filepath.Join(src, "new.jar")})
	if len(added) != 2 || added[0].Title != "New" || added[1].Type != "shader" {
		t.Errorf("added: %+v", added)
	}
	if len(errs) != 2 {
		t.Errorf("errs: %v", errs)
	}
}

func TestIdentifyModrinth(t *testing.T) {
	game := t.TempDir()
	body := map[string]string{"fabric.mod.json": `{"name":"x"}`}
	writeZip(t, filepath.Join(game, "mods", "a.jar"), body)
	writeZip(t, filepath.Join(game, "mods", "b.jar"), map[string]string{"other": "y"})
	h, _ := hashing.File(filepath.Join(game, "mods", "a.jar"))
	in := &instance.Instance{}
	Sync(game, in)

	api := IdentifyAPI{
		ModrinthByHash: func(_ context.Context, sums []string) (map[string]modrinth.Version, error) {
			if len(sums) != 2 {
				t.Errorf("want 2 hashes, got %d", len(sums))
			}
			return map[string]modrinth.Version{h.SHA1: {ID: "v1", ProjectID: "p1", VersionNumber: "1.0"}}, nil
		},
		ModrinthProjects: func(_ context.Context, ids []string) ([]modrinth.Project, error) {
			return []modrinth.Project{{ID: "p1", Slug: "aaa", Title: "AAA", ProjectType: "mod", Team: "t"}}, nil
		},
		ModrinthTeam: func(context.Context, string) ([]modrinth.TeamMember, error) {
			m := modrinth.TeamMember{Role: "Owner"}
			m.User.Username = "me"
			return []modrinth.TeamMember{m}, nil
		},
	}
	n, err := Identify(t.Context(), game, in, api)
	if err != nil || n != 1 {
		t.Fatalf("identify: %d %v", n, err)
	}
	c := in.Content[in.FindFile("mod", "a.jar")]
	if c.Source != instance.SourceModrinth || c.Title != "AAA" || c.Author != "me" || c.PageURL != "https://modrinth.com/mod/aaa" {
		t.Errorf("identified: %+v", c)
	}
	if in.Content[in.FindFile("mod", "b.jar")].Source != instance.SourceManual {
		t.Error("unknown file must stay manual")
	}
}
