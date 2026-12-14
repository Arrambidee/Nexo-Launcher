package modrinth

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func TestFacets(t *testing.T) {
	got := Facets(SearchParams{ProjectType: "mod", GameVersion: "1.20.1", Loader: "fabric"})
	want := `[["project_type:mod"],["versions:1.20.1"],["categories:fabric"]]`
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}
	// Loader is ignored for shaders and for vanilla.
	if got := Facets(SearchParams{ProjectType: "shader", Loader: "fabric"}); got != `[["project_type:shader"]]` {
		t.Errorf("shader facets: %s", got)
	}
	if got := Facets(SearchParams{ProjectType: "mod", Loader: "vanilla"}); got != `[["project_type:mod"]]` {
		t.Errorf("vanilla facets: %s", got)
	}
	if Facets(SearchParams{}) != "" {
		t.Errorf("empty params should give no facets")
	}
}

func TestSearchURL(t *testing.T) {
	u, err := url.Parse(SearchURL(SearchParams{Query: "sodium", ProjectType: "mod", Offset: 20, Limit: 500}))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("query") != "sodium" || q.Get("offset") != "20" || q.Get("limit") != "20" {
		t.Errorf("bad query: %v", q)
	}
	if !strings.HasSuffix(u.Path, "/search") {
		t.Errorf("bad path %s", u.Path)
	}
}

func TestParseSearchAndVersion(t *testing.T) {
	raw := `{"hits":[{"project_id":"AANobbMI","slug":"sodium","title":"Sodium","description":"fast","author":"jelly","downloads":12,"icon_url":"x","project_type":"mod"}],"offset":0,"limit":20,"total_hits":1}`
	var res SearchResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 1 || res.Hits[0].URL() != "https://modrinth.com/mod/sodium" {
		t.Errorf("parse: %+v", res)
	}

	vraw := `{"id":"v1","project_id":"p","version_number":"1.0","game_versions":["1.20.1"],"loaders":["fabric"],
	"files":[{"url":"a","filename":"a.jar","primary":false},{"url":"b","filename":"b.jar","primary":true,"hashes":{"sha1":"abc"}}],
	"dependencies":[{"project_id":"fabric-api","dependency_type":"required"}]}`
	var v Version
	if err := json.Unmarshal([]byte(vraw), &v); err != nil {
		t.Fatal(err)
	}
	f, ok := v.PrimaryFile()
	if !ok || f.Filename != "b.jar" || f.Hashes["sha1"] != "abc" {
		t.Errorf("primary file: %+v", f)
	}
	if v.Dependencies[0].DependencyType != "required" {
		t.Errorf("deps: %+v", v.Dependencies)
	}
}

func TestVersionsURL(t *testing.T) {
	u, _ := url.Parse(VersionsURL("sodium", "fabric", "1.20.1"))
	if u.Query().Get("loaders") != `["fabric"]` || u.Query().Get("game_versions") != `["1.20.1"]` {
		t.Errorf("bad versions url %s", u)
	}
	u, _ = url.Parse(VersionsURL("x", "vanilla", ""))
	if u.RawQuery != "" {
		t.Errorf("vanilla should not filter loaders: %s", u)
	}
}
