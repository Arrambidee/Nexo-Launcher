package modpack

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

func TestShareCodeRoundTrip(t *testing.T) {
	in := &instance.Instance{Name: "Mi pack", GameVersion: "1.21.1", Loader: "fabric", LoaderVersion: "0.16.9", Content: []instance.Content{
		{Type: "mod", Source: instance.SourceModrinth, ProjectID: "AANobbMI", VersionID: "u1OrZh0s", Title: "Sodium", FileName: "sodium.jar", Enabled: true},
		{Type: "mod", Source: instance.SourceCurseForge, ProjectID: "238222", VersionID: "5101366", Title: "JEI", FileName: "jei.jar", Enabled: true},
		{Type: "shader", Source: instance.SourceModrinth, ProjectID: "HVnmMxH1", VersionID: "abcd1234", Title: "Complementary", FileName: "c.zip", Enabled: true},
		{Type: "mod", Source: instance.SourceManual, Title: "My own mod", FileName: "mine.jar", Enabled: true},
		{Type: "mod", Source: instance.SourceModrinth, ProjectID: "P7dR8mSH", VersionID: "zzzz9999", Title: "Off", FileName: "off.jar", Enabled: false},
	}}
	s, skipped := ShareFromInstance(in)
	if len(s.Items) != 3 || len(skipped) != 1 || skipped[0] != "My own mod" {
		t.Fatalf("items %d skipped %v", len(s.Items), skipped)
	}
	code, err := EncodeShare(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(code, SharePrefix) || strings.ContainsAny(code, " +/=") {
		t.Fatalf("code %q", code)
	}
	// Chat apps may break the line or add spaces.
	pasted := " " + code[:20] + "\n" + code[20:] + " "
	got, err := DecodeShare(pasted)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Mi pack" || got.GameVersion != "1.21.1" || got.Loader != "fabric" || got.LoaderVersion != "0.16.9" || len(got.Items) != 3 {
		t.Fatalf("decoded %+v", got)
	}
	types := map[string]string{}
	for _, it := range got.Items {
		types[it.ProjectID] = it.Source + "/" + it.Type + "/" + it.VersionID
	}
	if types["238222"] != "curseforge/mod/5101366" || types["HVnmMxH1"] != "modrinth/shader/abcd1234" || types["AANobbMI"] != "modrinth/mod/u1OrZh0s" {
		t.Fatalf("items %v", types)
	}

	if _, err := DecodeShare(code[:len(code)-6]); !errors.Is(err, ErrBadShareCode) {
		t.Errorf("cut code: %v", err)
	}
	if _, err := DecodeShare("hello"); !errors.Is(err, ErrBadShareCode) {
		t.Errorf("not a code: %v", err)
	}
	if !LooksLikeCFCode("aB3dE9xQ") || LooksLikeCFCode(code) || LooksLikeCFCode("no spaces allowed?") {
		t.Error("code kinds")
	}
}

func TestSharePackImports(t *testing.T) {
	s := Share{Name: "Shared", GameVersion: "1.20.1", Loader: "forge", LoaderVersion: "47.2.0",
		Items: []ShareItem{{Source: instance.SourceModrinth, ProjectID: "AANobbMI", VersionID: "u1OrZh0s", Type: "mod"}}}
	dest := filepath.Join(t.TempDir(), "s.mrpack")
	if err := WriteSharePack(s, dest); err != nil {
		t.Fatal(err)
	}
	p, err := Read(dest)
	if err != nil {
		t.Fatal(err)
	}
	if p.Format != FormatModrinth || p.GameVersion != "1.20.1" || p.Loader != "forge" || p.LoaderVersion != "47.2.0" || p.ModCount != 1 || p.external[0].VersionID != "u1OrZh0s" {
		t.Fatalf("pack %+v %+v", p, p.external)
	}
}

func TestResolveCFCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good":
			http.Redirect(w, r, "https://shared-profile-media.forgecdn.net/x/profile.zip", http.StatusFound)
		case "/evil":
			http.Redirect(w, r, "https://example.com/x.zip", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	old := cfShareBase
	cfShareBase = srv.URL + "/"
	defer func() { cfShareBase = old }()

	if u, err := ResolveCFCode(context.Background(), " good "); err != nil || u != "https://shared-profile-media.forgecdn.net/x/profile.zip" {
		t.Fatalf("good: %q %v", u, err)
	}
	if _, err := ResolveCFCode(context.Background(), "missing"); !errors.Is(err, ErrCFCodeNotFound) {
		t.Errorf("missing: %v", err)
	}
	if _, err := ResolveCFCode(context.Background(), "evil"); err == nil {
		t.Error("a redirect off forgecdn.net must be refused")
	}
}

func TestFlattenManifest(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{"My pack/manifest.json": `{"minecraft":{"version":"1.20.1"}}`, "My pack/overrides/config/a.txt": "x"} {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	out, err := FlattenManifest(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	zr, _ := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	if !names["manifest.json"] || !names["overrides/config/a.txt"] {
		t.Fatalf("names %v", names)
	}
}
