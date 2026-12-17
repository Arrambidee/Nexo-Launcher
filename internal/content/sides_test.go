package content

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

func jar(t *testing.T, path, name, body string) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create(name)
	w.Write([]byte(body))
	zw.Close()
	f.Close()
}

func TestSideRules(t *testing.T) {
	for _, c := range [][3]string{
		{"required", "unsupported", SideClient}, {"optional", "unsupported", SideClient},
		{"unsupported", "required", SideServer}, {"required", "required", SideBoth},
		{"optional", "optional", SideBoth}, {"", "", ""},
	} {
		if got := SideFromModrinth(c[0], c[1]); got != c[2] {
			t.Errorf("modrinth %s/%s = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	if SideFromCurseForge([]string{"1.20.1", "Fabric", "Client"}) != SideClient ||
		SideFromCurseForge([]string{"Client", "Server"}) != SideBoth || SideFromCurseForge([]string{"1.20.1"}) != "" {
		t.Error("curseforge tags")
	}
}

func TestDetectSides(t *testing.T) {
	game := t.TempDir()
	jar(t, filepath.Join(game, "mods", "zoom.jar"), "fabric.mod.json", `{"id":"zoom","environment":"client"}`)
	jar(t, filepath.Join(game, "mods", "any.jar.disabled"), "fabric.mod.json", `{"id":"any","environment":"*"}`)
	in := &instance.Instance{Content: []instance.Content{
		{FileName: "sodium.jar", Type: "mod", Source: "modrinth", ProjectID: "AANobbMI", Enabled: true},
		{FileName: "jei.jar", Type: "mod", Source: "curseforge", ProjectID: "238222", VersionID: "77", Enabled: true},
		{FileName: "zoom.jar", Type: "mod", Source: "manual", Enabled: true},
		{FileName: "any.jar", Type: "mod", Source: "manual", Enabled: false},
		{FileName: "pack.zip", Type: "resourcepack", Source: "manual", Enabled: true},
		{FileName: "done.jar", Type: "mod", Source: "manual", Side: SideServer, Enabled: true},
	}}
	api := SideAPI{
		Projects: func(_ context.Context, ids []string) ([]modrinth.Project, error) {
			return []modrinth.Project{{ID: "AANobbMI", ClientSide: "required", ServerSide: "unsupported"}}, nil
		},
		FilesByID: func(_ context.Context, ids []int) ([]curseforge.File, error) {
			return []curseforge.File{{ID: 77, GameVersions: []string{"1.20.1", "Client", "Server"}}}, nil
		},
	}
	if n := DetectSides(t.Context(), game, in, api); n != 4 {
		t.Fatalf("changed %d", n)
	}
	want := []string{SideClient, SideBoth, SideClient, SideUnknown, "", SideServer}
	for i, w := range want {
		if in.Content[i].Side != w {
			t.Errorf("%s: %q, want %q", in.Content[i].FileName, in.Content[i].Side, w)
		}
	}

	// Modrinth down: its mod stays unchecked, the rest still get a side.
	in2 := &instance.Instance{Content: []instance.Content{
		{FileName: "a.jar", Type: "mod", Source: "modrinth", ProjectID: "x", Enabled: true},
		{FileName: "zoom.jar", Type: "mod", Source: "manual", Enabled: true},
	}}
	api.Projects = func(context.Context, []string) ([]modrinth.Project, error) { return nil, errors.New("offline") }
	DetectSides(t.Context(), game, in2, api)
	if in2.Content[0].Side != "" || in2.Content[1].Side != SideClient {
		t.Errorf("offline: %+v", in2.Content)
	}
}
