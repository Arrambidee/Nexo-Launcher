package content

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

type fakeUpdCF struct {
	allowed bool
	files   []curseforge.File
}

func (f fakeUpdCF) GetMod(_ context.Context, id int) (*curseforge.Mod, error) {
	a := f.allowed
	return &curseforge.Mod{ID: id, Name: "CF Mod", AllowModDistribution: &a}, nil
}
func (f fakeUpdCF) GetFile(_ context.Context, modID, fileID int) (*curseforge.File, error) {
	for _, x := range f.files {
		if x.ID == fileID {
			return &x, nil
		}
	}
	return nil, os.ErrNotExist
}
func (f fakeUpdCF) GetFiles(context.Context, int, string, string) ([]curseforge.File, error) {
	return f.files, nil
}
func (f fakeUpdCF) Search(context.Context, curseforge.SearchParams) (*curseforge.SearchResult, error) {
	return &curseforge.SearchResult{Data: []curseforge.Mod{{ID: 77, Name: "Sodium", Slug: "sodium"}}}, nil
}

func setup(t *testing.T) (string, *instance.Instance) {
	t.Helper()
	game := t.TempDir()
	os.MkdirAll(filepath.Join(game, "mods"), 0o755)
	os.WriteFile(filepath.Join(game, "mods", "sodium-1.jar"), []byte("old sodium"), 0o644)
	os.WriteFile(filepath.Join(game, "mods", "cfmod-1.jar.disabled"), []byte("old cf"), 0o644)
	in := &instance.Instance{GameVersion: "1.20.1", Loader: "fabric", Content: []instance.Content{
		{FileName: "sodium-1.jar", Type: "mod", Source: instance.SourceModrinth, ProjectID: "AA", VersionID: "v1", VersionNumber: "1", Title: "Sodium", SHA1: "s1", Enabled: true},
		{FileName: "cfmod-1.jar", Type: "mod", Source: instance.SourceCurseForge, ProjectID: "5", VersionID: "50", VersionNumber: "1", Title: "CF Mod", Enabled: false},
	}}
	return game, in
}

func TestCheckAndApplyUpdates(t *testing.T) {
	game, in := setup(t)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cf := fakeUpdCF{allowed: true, files: []curseforge.File{
		{ID: 50, ModID: 5, FileName: "cfmod-1.jar", DisplayName: "1", FileDate: day, ReleaseType: 1, GameVersions: []string{"1.20.1", "Fabric"}, DownloadURL: "https://edge.forgecdn.net/1"},
		{ID: 51, ModID: 5, FileName: "cfmod-2.jar", DisplayName: "2", FileDate: day.Add(240 * time.Hour), ReleaseType: 1, GameVersions: []string{"1.20.1", "Fabric"}, DownloadURL: "https://edge.forgecdn.net/2"},
	}}
	api := UpdateAPI{
		MRLatest: func(_ context.Context, sums []string, l, g string) (map[string]modrinth.Version, error) {
			if l != "fabric" || g != "1.20.1" {
				t.Errorf("filters %s %s", l, g)
			}
			return map[string]modrinth.Version{"s1": {ID: "v2", ProjectID: "AA", VersionNumber: "2"}}, nil
		},
		MRVersion: func(_ context.Context, id string) (*modrinth.Version, error) {
			return &modrinth.Version{ID: id, ProjectID: "AA", VersionNumber: "2", Files: []modrinth.File{{URL: "https://cdn.modrinth.com/x", Filename: "sodium-2.jar", Primary: true}}}, nil
		},
		CF: cf,
	}
	ups, err := CheckUpdates(context.Background(), game, in, api, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(ups) != 2 {
		t.Fatalf("updates: %+v", ups)
	}

	old := Fetch
	Fetch = func(_ context.Context, j download.Job) error { return os.WriteFile(j.Dest, []byte("new"), 0o644) }
	defer func() { Fetch = old }()
	res := ApplyUpdates(context.Background(), game, in, ups, api)
	if len(res.Updated) != 2 || len(res.Failed) != 0 {
		t.Fatalf("apply: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "sodium-1.jar")); !os.IsNotExist(err) {
		t.Error("old file kept")
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "cfmod-2.jar.disabled")); err != nil {
		t.Error("disabled mod should stay disabled after update")
	}
	if i := in.FindFile("mod", "sodium-2.jar"); i < 0 || in.Content[i].VersionID != "v2" || !in.Content[i].Enabled {
		t.Errorf("content %+v", in.Content)
	}
}

func TestUpdateRespectsDistribution(t *testing.T) {
	game, in := setup(t)
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cf := fakeUpdCF{allowed: false, files: []curseforge.File{
		{ID: 50, FileName: "cfmod-1.jar", FileDate: day, ReleaseType: 1, GameVersions: []string{"1.20.1", "Fabric"}},
		{ID: 51, FileName: "cfmod-2.jar", FileDate: day.Add(240 * time.Hour), ReleaseType: 1, GameVersions: []string{"1.20.1", "Fabric"}, DownloadURL: "https://edge.forgecdn.net/2"},
	}}
	api := UpdateAPI{
		MRLatest: func(context.Context, []string, string, string) (map[string]modrinth.Version, error) { return nil, nil },
		CF:       cf,
	}
	ups, _ := CheckUpdates(context.Background(), game, in, api, false)
	if len(ups) != 1 || ups[0].Allowed {
		t.Fatalf("updates: %+v", ups)
	}
	res := ApplyUpdates(context.Background(), game, in, ups, api)
	if len(res.Manual) != 1 || len(res.Updated) != 0 {
		t.Errorf("apply: %+v", res)
	}
}

func TestCrossPlatformNotice(t *testing.T) {
	game, in := setup(t)
	in.Content = in.Content[:1] // only the Modrinth Sodium
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cf := fakeUpdCF{allowed: true, files: []curseforge.File{
		{ID: 900, FileName: "sodium-cf.jar", DisplayName: "Sodium 3", FileDate: day.Add(30 * 24 * time.Hour), ReleaseType: 1, GameVersions: []string{"1.20.1", "Fabric"}, DownloadURL: "https://edge.forgecdn.net/s"},
	}}
	api := UpdateAPI{
		MRLatest: func(context.Context, []string, string, string) (map[string]modrinth.Version, error) {
			return map[string]modrinth.Version{"s1": {ID: "v1"}}, nil // already newest on Modrinth
		},
		MRCurrent: func(context.Context, []string) (map[string]modrinth.Version, error) {
			return map[string]modrinth.Version{"s1": {ID: "v1", DatePublished: day}}, nil
		},
		CF: cf,
	}
	ups, err := CheckUpdates(context.Background(), game, in, api, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(ups) != 1 || !ups[0].Cross || ups[0].Platform != instance.SourceCurseForge || ups[0].ProjectID != "77" {
		t.Errorf("cross: %+v", ups)
	}
	// Without the cross check, nothing.
	if ups, _ := CheckUpdates(context.Background(), game, in, api, false); len(ups) != 0 {
		t.Errorf("no cross: %+v", ups)
	}
}

func TestBackupRestore(t *testing.T) {
	game, in := setup(t)
	instDir := t.TempDir()
	path, err := Backup(instDir, game, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	// Break things, then restore.
	os.Remove(filepath.Join(game, "mods", "sodium-1.jar"))
	os.WriteFile(filepath.Join(game, "mods", "new.jar"), []byte("n"), 0o644)
	in.Content = nil
	list := ListBackups(instDir)
	if len(list) != 1 {
		t.Fatalf("list %+v", list)
	}
	if err := RestoreBackup(instDir, game, list[0].Name, in); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(game, "mods", "sodium-1.jar")); string(b) != "old sodium" {
		t.Error("file not restored")
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "new.jar")); !os.IsNotExist(err) {
		t.Error("extra file should be gone")
	}
	if len(in.Content) != 2 || in.Content[0].VersionID != "v1" || in.Content[1].Enabled {
		t.Errorf("content %+v", in.Content)
	}
	if err := RestoreBackup(instDir, game, "../x.zip", in); err == nil {
		t.Error("bad name accepted")
	}
	// Pruning keeps KeepBackups.
	for i := 0; i < KeepBackups+2; i++ {
		os.WriteFile(filepath.Join(BackupDir(instDir), "content-2000010"+string(rune('0'+i))+"-000000.zip"), []byte("x"), 0o644)
	}
	Backup(instDir, game, in)
	if n := len(ListBackups(instDir)); n != KeepBackups {
		t.Errorf("kept %d", n)
	}
}

func TestNoBetaForStableInstall(t *testing.T) {
	game, in := setup(t)
	in.Content = in.Content[:1]
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	api := UpdateAPI{
		MRLatest: func(context.Context, []string, string, string) (map[string]modrinth.Version, error) {
			return map[string]modrinth.Version{"s1": {ID: "beta", ProjectID: "AA", VersionType: "beta", DatePublished: day.Add(72 * time.Hour)}}, nil
		},
		MRCurrent: func(context.Context, []string) (map[string]modrinth.Version, error) {
			return map[string]modrinth.Version{"s1": {ID: "v1", VersionType: "release", DatePublished: day}}, nil
		},
		MRVersions: func(context.Context, string, string, string) ([]modrinth.Version, error) {
			return []modrinth.Version{
				{ID: "beta", VersionType: "beta", DatePublished: day.Add(72 * time.Hour)},
				{ID: "rel2", VersionNumber: "1.1", VersionType: "release", DatePublished: day.Add(24 * time.Hour)},
				{ID: "v1", VersionType: "release", DatePublished: day},
			}, nil
		},
	}
	ups, err := CheckUpdates(context.Background(), game, in, api, false)
	if err != nil || len(ups) != 1 || ups[0].VersionID != "rel2" {
		t.Fatalf("want release update, got %+v %v", ups, err)
	}
	// If the newest release is what is installed, no update.
	api.MRVersions = func(context.Context, string, string, string) ([]modrinth.Version, error) {
		return []modrinth.Version{{ID: "beta", VersionType: "beta"}, {ID: "v1", VersionType: "release", DatePublished: day}}, nil
	}
	if ups, _ := CheckUpdates(context.Background(), game, in, api, false); len(ups) != 0 {
		t.Errorf("no update expected, got %+v", ups)
	}
}
