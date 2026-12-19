package projectpage

import (
	"testing"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

func TestCFTags(t *testing.T) {
	v, l := cfTags([]string{"1.21.1", "NeoForge", "Client", "Java 21", "Fabric", "24w14a", "1.21-pre1"})
	if len(v) != 3 || v[0] != "1.21.1" || v[1] != "24w14a" || v[2] != "1.21-pre1" {
		t.Fatalf("versions %v", v)
	}
	if len(l) != 2 || l[0] != "neoforge" || l[1] != "fabric" {
		t.Fatalf("loaders %v", l)
	}
}

func TestBuildModrinthWins(t *testing.T) {
	yes := true
	mr := &modrinth.Project{Slug: "sodium", ProjectType: "mod", Body: "# Hi", Categories: []string{"optimization"},
		Gallery:   []modrinth.GalleryImage{{URL: "b", Ordering: 1}, {URL: "a", Featured: true, Ordering: 5}},
		SourceURL: "https://github.com/x", IssuesURL: "javascript:alert(1)"}
	cf := &curseforge.Mod{ID: 1, Slug: "sodium", ClassID: curseforge.ClassMods, AllowModDistribution: &yes}
	cf.Categories = append(cf.Categories, struct {
		Name string `json:"name"`
	}{"Optimization"})
	cf.Links.SourceURL = "https://github.com/x"
	now := time.Now()
	p := Build(Input{
		MR:         mr,
		MRVersions: []modrinth.Version{{ID: "v1", DatePublished: now.Add(-time.Hour)}},
		CF:         cf, CFHTML: "<p>cf</p>",
		CFFiles: []curseforge.File{{ID: 9, FileDate: now, DownloadURL: "https://edge.forgecdn.net/x", GameVersions: []string{"1.21.1", "Fabric"}}},
	})
	if p.BodySource != "modrinth" || p.HTML != "" || p.Markdown != "# Hi" {
		t.Fatalf("body %+v", p)
	}
	if len(p.Gallery) != 2 || p.Gallery[0].URL != "a" {
		t.Fatalf("gallery %+v", p.Gallery)
	}
	if len(p.Categories) != 1 {
		t.Fatalf("categories %v", p.Categories)
	}
	if len(p.Links) != 1 || p.Links[0].Kind != "source" {
		t.Fatalf("links %v (javascript: must be dropped, duplicates merged)", p.Links)
	}
	if len(p.Versions) != 2 || p.Versions[0].Source != "curseforge" || !p.Versions[0].Allowed || p.Versions[0].Loaders[0] != "fabric" {
		t.Fatalf("versions %+v", p.Versions)
	}
	if p.ModrinthURL == "" || p.CurseForgeURL == "" {
		t.Fatal("missing page links")
	}
}

func TestBuildCurseForgeOnlyBlocked(t *testing.T) {
	no := false
	p := Build(Input{CF: &curseforge.Mod{ID: 1, Slug: "x", ClassID: curseforge.ClassMods, AllowModDistribution: &no}, CFHTML: "<p>x</p>",
		CFFiles: []curseforge.File{{ID: 2, DownloadURL: "https://edge.forgecdn.net/x"}}})
	if p.BodySource != "curseforge" || p.HTML == "" {
		t.Fatalf("%+v", p)
	}
	if p.Versions[0].Allowed {
		t.Fatal("blocked file must not be installable")
	}
}
