package curseforge

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestLoaderTypes(t *testing.T) {
	for name, id := range map[string]int{"forge": 1, "fabric": 4, "quilt": 5, "neoforge": 6, "vanilla": 0, "": 0} {
		if got := LoaderType(name); got != id {
			t.Errorf("LoaderType(%q)=%d want %d", name, got, id)
		}
		if id != 0 && LoaderName(id) != name {
			t.Errorf("LoaderName(%d)=%q", id, LoaderName(id))
		}
	}
}

func TestClassIDs(t *testing.T) {
	for pt, id := range map[string]int{"mod": 6, "modpack": 4471, "resourcepack": 12, "shader": 6552} {
		if ClassIDFor(pt) != id || ProjectTypeFor(id) != pt {
			t.Errorf("class mapping broken for %s", pt)
		}
	}
}

func TestSearchPath(t *testing.T) {
	p := SearchPath(SearchParams{Query: "jei", ProjectType: "mod", GameVersion: "1.20.1", Loader: "forge"})
	u, _ := url.Parse(p)
	q := u.Query()
	if !strings.HasPrefix(p, "/mods/search?") || q.Get("gameId") != "432" || q.Get("classId") != "6" ||
		q.Get("searchFilter") != "jei" || q.Get("gameVersion") != "1.20.1" || q.Get("modLoaderType") != "1" {
		t.Errorf("bad path: %s", p)
	}
	p = SearchPath(SearchParams{ProjectType: "shader", Loader: "fabric"})
	if strings.Contains(p, "modLoaderType") {
		t.Errorf("shader search should not filter loader: %s", p)
	}
}

func TestNilClient(t *testing.T) {
	if New("  ") != nil {
		t.Fatal("blank key should give nil client")
	}
	var c *Client
	if _, err := c.Search(t.Context(), SearchParams{}); err == nil {
		t.Fatal("nil client should error")
	}
}

func TestParseModAndDistribution(t *testing.T) {
	raw := `{"data":[{"id":238222,"name":"JEI","slug":"jei","summary":"items","downloadCount":1.5e8,"classId":6,
	"allowModDistribution":false,"links":{"websiteUrl":"https://www.curseforge.com/minecraft/mc-mods/jei"},
	"logo":{"thumbnailUrl":"t.png","url":"l.png"},"authors":[{"name":"mezz"},{"name":"other"}]}],
	"pagination":{"index":0,"pageSize":20,"resultCount":1,"totalCount":1}}`
	var res SearchResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatal(err)
	}
	m := res.Data[0]
	if m.DistributionAllowed() || m.IconURL() != "t.png" || m.AuthorNames() != "mezz, other" {
		t.Errorf("mod parse: %+v", m)
	}
	m.AllowModDistribution = nil
	if !m.DistributionAllowed() {
		t.Errorf("missing flag should count as allowed")
	}
	m.Links.WebsiteURL = ""
	m.ClassID = ClassShaders
	if m.PageURL() != "https://www.curseforge.com/minecraft/shaders/jei" {
		t.Errorf("page url fallback: %s", m.PageURL())
	}
}

func TestPickLatest(t *testing.T) {
	now := time.Now()
	files := []File{
		{ID: 1, ReleaseType: 1, FileDate: now.Add(-48 * time.Hour), GameVersions: []string{"1.20.1", "Forge"}},
		{ID: 2, ReleaseType: 2, FileDate: now, GameVersions: []string{"1.20.1", "Forge"}},
		{ID: 3, ReleaseType: 1, FileDate: now, GameVersions: []string{"1.20.1", "Fabric"}},
		{ID: 4, ReleaseType: 1, FileDate: now.Add(-24 * time.Hour), GameVersions: []string{"1.20.1", "Forge"}, DownloadURL: "x"},
	}
	f, ok := PickLatest(files, "1.20.1", "forge")
	if !ok || f.ID != 4 {
		t.Errorf("want newest forge release (4), got %+v", f)
	}
	if !f.Downloadable() {
		t.Errorf("file 4 has a downloadUrl")
	}
	if _, ok := PickLatest(files, "1.19.2", "forge"); ok {
		t.Errorf("no file for 1.19.2")
	}
}
