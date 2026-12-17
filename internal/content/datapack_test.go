package content

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

type loaderMR struct {
	fakeMR
	loader *string
}

func (f loaderMR) GetVersions(ctx context.Context, id, loader, gv string) ([]modrinth.Version, error) {
	*f.loader = loader
	return f.fakeMR.GetVersions(ctx, id, loader, gv)
}

func TestInstallDatapack(t *testing.T) {
	var dests []string
	Fetch = func(_ context.Context, j download.Job) error { dests = append(dests, j.Dest); return nil }
	t.Cleanup(func() { Fetch = download.File })
	dir := t.TempDir()

	var asked string
	mr := loaderMR{fakeMR{
		projects: map[string]modrinth.Project{"tl": {ID: "tl", Slug: "terralith", Title: "Terralith", ProjectType: "mod"}},
		versions: map[string][]modrinth.Version{"tl": {ver("v1", "tl", "Terralith.zip")}},
	}, &asked}
	d, err := InstallDatapack(t.Context(), mr, nil, "modrinth", "tl", "1.21.1", dir)
	if err != nil {
		t.Fatal(err)
	}
	if asked != "datapack" || d.FileName != "Terralith.zip" || d.Author != "author" || d.PageURL != "https://modrinth.com/datapack/terralith" {
		t.Fatalf("modrinth: loader %q, %+v", asked, d)
	}
	if dests[0] != filepath.Join(dir, "Terralith.zip") {
		t.Fatalf("dest %v", dests)
	}

	no := false
	cf := fakeCF{
		mods: map[int]curseforge.Mod{
			5: {ID: 5, Name: "Open", Slug: "open", ClassID: 6945},
			6: {ID: 6, Name: "Locked", Slug: "locked", ClassID: 6945, AllowModDistribution: &no},
		},
		files: map[int][]curseforge.File{
			5: {{ID: 50, FileName: "open.zip", ReleaseType: 1, DownloadURL: "https://edge.forgecdn.net/open.zip", GameVersions: []string{"1.21.1"}}},
			6: {{ID: 60, FileName: "locked.zip", ReleaseType: 1, DownloadURL: "https://edge.forgecdn.net/locked.zip", GameVersions: []string{"1.21.1"}}},
		},
	}
	d, err = InstallDatapack(t.Context(), mr, cf, "curseforge", "5", "1.21.1", dir)
	if err != nil || d.FileName != "open.zip" || d.Manual != nil {
		t.Fatalf("cf open: %+v %v", d, err)
	}
	d, err = InstallDatapack(t.Context(), mr, cf, "curseforge", "6", "1.21.1", dir)
	if err != nil || d.Manual == nil || d.FileName != "" || len(dests) != 2 {
		t.Fatalf("cf locked must not download: %+v %v %v", d, err, dests)
	}
	if _, err := InstallDatapack(t.Context(), mr, nil, "curseforge", "5", "1.21.1", dir); !errors.Is(err, curseforge.ErrNoKey) {
		t.Fatalf("no key: %v", err)
	}
	if _, err := InstallDatapack(t.Context(), mr, cf, "curseforge", "5", "1.12.2", dir); !errors.Is(err, ErrNoCompatible) {
		t.Fatalf("wrong version: %v", err)
	}
}
