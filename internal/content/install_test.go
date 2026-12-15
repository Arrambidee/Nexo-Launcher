package content

import (
	"context"
	"errors"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

type fakeMR struct {
	projects map[string]modrinth.Project
	versions map[string][]modrinth.Version // by project id
}

func (f fakeMR) GetProject(_ context.Context, id string) (*modrinth.Project, error) {
	p, ok := f.projects[id]
	if !ok {
		return nil, errors.New("404")
	}
	return &p, nil
}
func (f fakeMR) GetVersions(_ context.Context, id, _, _ string) ([]modrinth.Version, error) {
	return f.versions[id], nil
}
func (f fakeMR) GetVersion(_ context.Context, id string) (*modrinth.Version, error) {
	for _, vs := range f.versions {
		for _, v := range vs {
			if v.ID == id {
				return &v, nil
			}
		}
	}
	return nil, errors.New("404")
}
func (f fakeMR) GetTeam(context.Context, string) ([]modrinth.TeamMember, error) {
	m := modrinth.TeamMember{Role: "Owner"}
	m.User.Username = "author"
	return []modrinth.TeamMember{m}, nil
}

func ver(id, project, file string, deps ...modrinth.Dependency) modrinth.Version {
	return modrinth.Version{ID: id, ProjectID: project, VersionType: "release",
		Files:        []modrinth.File{{URL: "https://cdn/" + file, Filename: file, Primary: true, Hashes: map[string]string{"sha1": "s"}}},
		Dependencies: deps}
}

func noFetch(t *testing.T) *[]string {
	var got []string
	Fetch = func(_ context.Context, j download.Job) error {
		got = append(got, j.URL)
		return nil
	}
	t.Cleanup(func() { Fetch = download.File })
	return &got
}

func TestModrinthWithDependencies(t *testing.T) {
	fetched := noFetch(t)
	mr := fakeMR{
		projects: map[string]modrinth.Project{
			"sodium-extra": {ID: "sodium-extra", Slug: "sodium-extra", Title: "Sodium Extra", ProjectType: "mod"},
			"sodium":       {ID: "sodium", Slug: "sodium", Title: "Sodium", ProjectType: "mod"},
			"fabric-api":   {ID: "fabric-api", Slug: "fabric-api", Title: "Fabric API", ProjectType: "mod"},
			"nothing":      {ID: "nothing", Slug: "nothing", Title: "Nothing", ProjectType: "mod"},
		},
		versions: map[string][]modrinth.Version{
			"sodium-extra": {ver("se1", "sodium-extra", "sodium-extra.jar",
				modrinth.Dependency{ProjectID: "sodium", DependencyType: "required"},
				modrinth.Dependency{ProjectID: "fabric-api", DependencyType: "required"},
				modrinth.Dependency{ProjectID: "nothing", DependencyType: "required"},
				modrinth.Dependency{ProjectID: "optional", DependencyType: "optional"})},
			"sodium":     {ver("s1", "sodium", "sodium.jar", modrinth.Dependency{ProjectID: "sodium-extra", DependencyType: "required"})},
			"fabric-api": {ver("f1", "fabric-api", "fabric-api.jar")},
		},
	}
	inst := &instance.Instance{GameVersion: "1.20.1", Loader: "fabric",
		Content: []instance.Content{{Title: "Fabric API", Source: instance.SourceCurseForge, ProjectID: "306612"}}}
	in := &Installer{MR: mr, Inst: inst, GameDir: t.TempDir()}
	res, err := in.InstallModrinth(t.Context(), "sodium-extra", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Installed) != 2 || res.Installed[0].Title != "Sodium Extra" || !res.Installed[1].Dependency {
		t.Errorf("installed: %+v", res.Installed)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != "Fabric API" {
		t.Errorf("fabric api from CurseForge should be skipped: %+v", res.Skipped)
	}
	if len(res.Manual) != 1 || res.Manual[0].Title != "Nothing" {
		t.Errorf("manual: %+v", res.Manual)
	}
	if len(*fetched) != 2 || res.Installed[0].Author != "author" {
		t.Errorf("fetched %v", *fetched)
	}
	if len(inst.Content) != 3 {
		t.Errorf("instance content: %d", len(inst.Content))
	}
}

func TestModrinthNoCompatible(t *testing.T) {
	noFetch(t)
	mr := fakeMR{projects: map[string]modrinth.Project{"x": {ID: "x", Title: "X", ProjectType: "mod"}}}
	in := &Installer{MR: mr, Inst: &instance.Instance{GameVersion: "1.20.1", Loader: "forge"}, GameDir: t.TempDir()}
	if _, err := in.InstallModrinth(t.Context(), "x", ""); !errors.Is(err, ErrNoCompatible) {
		t.Errorf("want ErrNoCompatible, got %v", err)
	}
}

type fakeCF struct {
	mods  map[int]curseforge.Mod
	files map[int][]curseforge.File
}

func (f fakeCF) GetMod(_ context.Context, id int) (*curseforge.Mod, error) {
	m, ok := f.mods[id]
	if !ok {
		return nil, errors.New("404")
	}
	return &m, nil
}
func (f fakeCF) GetFiles(_ context.Context, id int, _, _ string) ([]curseforge.File, error) {
	return f.files[id], nil
}

func TestCurseForgeRespectsDistribution(t *testing.T) {
	fetched := noFetch(t)
	no := false
	cf := fakeCF{
		mods: map[int]curseforge.Mod{
			1: {ID: 1, Name: "Main", Slug: "main", ClassID: 6},
			2: {ID: 2, Name: "Locked", Slug: "locked", ClassID: 6, AllowModDistribution: &no},
			3: {ID: 3, Name: "NoURL", Slug: "nourl", ClassID: 6},
		},
		files: map[int][]curseforge.File{
			1: {{ID: 10, FileName: "main.jar", ReleaseType: 1, DownloadURL: "https://edge.forgecdn.net/main.jar",
				GameVersions: []string{"1.20.1", "Forge"},
				Dependencies: []curseforge.FileDependency{{ModID: 2, RelationType: 3}, {ModID: 3, RelationType: 3}, {ModID: 99, RelationType: 2}}}},
			2: {{ID: 20, FileName: "locked.jar", ReleaseType: 1, DownloadURL: "https://edge.forgecdn.net/locked.jar", GameVersions: []string{"1.20.1", "Forge"}}},
			3: {{ID: 30, FileName: "nourl.jar", ReleaseType: 1, GameVersions: []string{"1.20.1", "Forge"}}},
		},
	}
	in := &Installer{MR: fakeMR{}, CF: cf, Inst: &instance.Instance{GameVersion: "1.20.1", Loader: "forge"}, GameDir: t.TempDir()}
	res, err := in.InstallCurseForge(t.Context(), 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Installed) != 1 || len(*fetched) != 1 {
		t.Errorf("only the main mod may be downloaded: %+v %v", res.Installed, *fetched)
	}
	if len(res.Manual) != 2 {
		t.Errorf("locked and no-url files must be manual: %+v", res.Manual)
	}
}

func TestCurseForgeNeedsKey(t *testing.T) {
	in := &Installer{Inst: &instance.Instance{}}
	if _, err := in.InstallCurseForge(t.Context(), 1, 0); !errors.Is(err, curseforge.ErrNoKey) {
		t.Errorf("got %v", err)
	}
}

func TestSafeName(t *testing.T) {
	for _, bad := range []string{"", "..", "a/b.jar", `a\b.jar`, "c:x"} {
		if safeName(bad) == nil {
			t.Errorf("%q should be unsafe", bad)
		}
	}
	if safeName("ok-1.0.jar") != nil {
		t.Error("ok name rejected")
	}
}
