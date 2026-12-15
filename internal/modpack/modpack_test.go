package modpack

import (
	"archive/zip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/hashing"
	"github.com/Arrambidee/nexo-launcher/internal/httpx"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

func mkZip(t *testing.T, path string, files map[string]string) {
	t.Helper()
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

func zipNames(t *testing.T, path string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b := new(strings.Builder)
		buf := make([]byte, 4096)
		for {
			n, err := rc.Read(buf)
			b.Write(buf[:n])
			if err != nil {
				break
			}
		}
		rc.Close()
		out[f.Name] = b.String()
	}
	return out
}

func TestSafeJoin(t *testing.T) {
	root := t.TempDir()
	for _, bad := range []string{"../x", "a/../../x", `..\x`, "C:/x", "", "."} {
		if _, err := SafeJoin(root, bad); err == nil {
			t.Errorf("SafeJoin(%q) should fail", bad)
		}
	}
	p, err := SafeJoin(root, "config/a.toml")
	if err != nil || p != filepath.Join(root, "config", "a.toml") {
		t.Errorf("got %q %v", p, err)
	}
	if p, _ := SafeJoin(root, "/mods/a.jar"); p != filepath.Join(root, "mods", "a.jar") {
		t.Errorf("leading slash: %q", p)
	}
}

func TestLoaders(t *testing.T) {
	cases := map[string][2]string{
		"forge-47.2.0":    {"forge", "47.2.0"},
		"neoforge-21.1.1": {"neoforge", "21.1.1"},
		"fabric-0.15.11":  {"fabric", "0.15.11"},
		"weird":           {"vanilla", ""},
	}
	for in, want := range cases {
		l, v := ParseCFLoaderID(in)
		if l != want[0] || v != want[1] {
			t.Errorf("%s → %s %s", in, l, v)
		}
	}
	ix := MrIndex{Dependencies: map[string]string{"minecraft": "1.20.1", "fabric-loader": "0.15.0"}}
	if mc, l, v := ix.Loader(); mc != "1.20.1" || l != "fabric" || v != "0.15.0" {
		t.Errorf("mr loader %s %s %s", mc, l, v)
	}
	if !MrAllowedHost("https://cdn.modrinth.com/data/a/versions/b/x.jar") || MrAllowedHost("https://evil.example/x.jar") || MrAllowedHost("http://cdn.modrinth.com/x") {
		t.Error("host whitelist")
	}
	if p, v := mrIDsFromURL("https://cdn.modrinth.com/data/AANobbMI/versions/Q5eO2uNw/sodium.jar"); p != "AANobbMI" || v != "Q5eO2uNw" {
		t.Errorf("ids %s %s", p, v)
	}
}

func TestReadDetectsFormat(t *testing.T) {
	dir := t.TempDir()
	mr := filepath.Join(dir, "a.mrpack")
	mkZip(t, mr, map[string]string{"modrinth.index.json": `{"formatVersion":1,"game":"minecraft","versionId":"1.2","name":"Pack","files":[{"path":"mods/a.jar"}],"dependencies":{"minecraft":"1.20.1","neoforge":"20.4.1"}}`})
	p, err := Read(mr)
	if err != nil || p.Format != FormatModrinth || p.Name != "Pack" || p.Loader != "neoforge" || p.ModCount != 1 {
		t.Errorf("mrpack: %+v %v", p, err)
	}
	cf := filepath.Join(dir, "b.zip")
	mkZip(t, cf, map[string]string{"manifest.json": `{"minecraft":{"version":"1.20.1","modLoaders":[{"id":"forge-47.2.0","primary":true}]},"manifestType":"minecraftModpack","name":"CF","version":"3","author":"me","files":[{"projectID":1,"fileID":2,"required":true}]}`})
	p, err = Read(cf)
	if err != nil || p.Format != FormatCurseForge || p.Loader != "forge" || p.LoaderVersion != "47.2.0" || p.cf.Overrides != "overrides" {
		t.Errorf("cf: %+v %v", p, err)
	}
	junk := filepath.Join(dir, "c.zip")
	mkZip(t, junk, map[string]string{"readme.txt": "x"})
	if _, err := Read(junk); err == nil {
		t.Error("junk zip should fail")
	}
}

func TestImportMrpack(t *testing.T) {
	jar := []byte("fake jar bytes")
	h := hashing.Bytes(jar)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(jar) }))
	defer srv.Close()
	defer useServer(srv.URL)()

	dir := t.TempDir()
	pack := filepath.Join(dir, "p.mrpack")
	ix := MrIndex{FormatVersion: 1, Game: "minecraft", Name: "P", Dependencies: map[string]string{"minecraft": "1.20.1", "fabric-loader": "0.15.0"},
		Files: []MrFile{
			{Path: "mods/a.jar", Hashes: map[string]string{"sha1": h.SHA1}, Downloads: []string{"https://cdn.modrinth.com/data/P1/versions/V1/a.jar"}, FileSize: int64(len(jar))},
			{Path: "mods/server-only.jar", Env: &MrEnv{Client: "unsupported", Server: "required"}, Downloads: []string{"https://cdn.modrinth.com/x"}},
			{Path: "mods/evil.jar", Downloads: []string{"https://evil.example/evil.jar"}},
		}}
	b, _ := json.Marshal(ix)
	mkZip(t, pack, map[string]string{"modrinth.index.json": string(b), "overrides/config/a.toml": "x=1", "overrides/../escape.txt": "no"})
	p, err := Read(pack)
	if err != nil {
		t.Fatal(err)
	}
	game := t.TempDir()
	in := &instance.Instance{}
	_, err = (&Importer{}).Install(context.Background(), pack, p, game, in)
	if err == nil {
		t.Fatal("pack with an escaping override path must fail")
	}

	mkZip(t, pack, map[string]string{"modrinth.index.json": string(b), "overrides/config/a.toml": "x=1"})
	p, _ = Read(pack)
	res, err := (&Importer{}).Install(context.Background(), pack, p, game, in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Installed != 1 || len(res.Manual) != 1 {
		t.Errorf("result %+v", res)
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "a.jar")); err != nil {
		t.Error("mod not downloaded")
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "server-only.jar")); err == nil {
		t.Error("server-only file downloaded")
	}
	if b, _ := os.ReadFile(filepath.Join(game, "config", "a.toml")); string(b) != "x=1" {
		t.Error("override missing")
	}
	if i := in.FindFile("mod", "a.jar"); i < 0 || in.Content[i].ProjectID != "P1" {
		t.Errorf("content %+v", in.Content)
	}
}

type fakeCF struct{ allowed bool }

func (f fakeCF) GetMods(_ context.Context, ids []int) ([]curseforge.Mod, error) {
	a := f.allowed
	return []curseforge.Mod{{ID: 10, Name: "Ten", ClassID: curseforge.ClassMods, AllowModDistribution: &a}, {ID: 11, Name: "Eleven", ClassID: curseforge.ClassMods}}, nil
}

func (f fakeCF) GetFilesByID(_ context.Context, ids []int) ([]curseforge.File, error) {
	return []curseforge.File{
		{ID: 100, ModID: 10, FileName: "ten.jar", DownloadURL: "https://edge.forgecdn.net/files/ten.jar"},
		{ID: 110, ModID: 11, FileName: "eleven.jar", DownloadURL: "https://edge.forgecdn.net/files/eleven.jar"},
	}, nil
}

func TestImportCurseForgeRespectsDistribution(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("jar")) }))
	defer srv.Close()
	defer useServer(srv.URL)()

	pack := filepath.Join(t.TempDir(), "cf.zip")
	mkZip(t, pack, map[string]string{"manifest.json": `{"minecraft":{"version":"1.20.1","modLoaders":[{"id":"forge-47.2.0","primary":true}]},"manifestType":"minecraftModpack","name":"CF","files":[{"projectID":10,"fileID":100},{"projectID":11,"fileID":110}],"overrides":"overrides"}`})
	p, _ := Read(pack)

	if _, err := (&Importer{}).Install(context.Background(), pack, p, t.TempDir(), &instance.Instance{}); err == nil {
		t.Error("CurseForge pack without key must fail")
	}
	game := t.TempDir()
	in := &instance.Instance{}
	res, err := (&Importer{CF: fakeCF{allowed: false}}).Install(context.Background(), pack, p, game, in)
	if err != nil {
		t.Fatal(err)
	}
	if res.Installed != 1 || len(res.Manual) != 1 || res.Manual[0].Title != "Ten" {
		t.Errorf("result %+v", res)
	}
	if _, err := os.Stat(filepath.Join(game, "mods", "ten.jar")); err == nil {
		t.Error("distribution-blocked file was downloaded")
	}
	if i := in.FindFile("mod", "eleven.jar"); i < 0 || in.Content[i].Source != instance.SourceCurseForge {
		t.Errorf("content %+v", in.Content)
	}
}

func TestExportNeverShipsJars(t *testing.T) {
	game := t.TempDir()
	os.MkdirAll(filepath.Join(game, "mods"), 0o755)
	os.MkdirAll(filepath.Join(game, "config"), 0o755)
	os.WriteFile(filepath.Join(game, "mods", "mr.jar"), []byte("mr"), 0o644)
	os.WriteFile(filepath.Join(game, "mods", "cf.jar"), []byte("cf"), 0o644)
	os.WriteFile(filepath.Join(game, "mods", "manual.jar"), []byte("??"), 0o644)
	os.WriteFile(filepath.Join(game, "config", "x.toml"), []byte("a=1"), 0o644)
	os.WriteFile(filepath.Join(game, "config", "sneaky.jar"), []byte("j"), 0o644)
	os.WriteFile(filepath.Join(game, "options.txt"), []byte("fov:1"), 0o644)
	in := &instance.Instance{Name: "My Pack", GameVersion: "1.20.1", Loader: "fabric", LoaderVersion: "0.15.0", Content: []instance.Content{
		{FileName: "mr.jar", Type: "mod", Source: instance.SourceModrinth, ProjectID: "P", VersionID: "V", Title: "MR", Enabled: true, DownloadURL: "https://cdn.modrinth.com/data/P/versions/V/mr.jar"},
		{FileName: "cf.jar", Type: "mod", Source: instance.SourceCurseForge, ProjectID: "10", VersionID: "100", Title: "CF", Author: "Bob", PageURL: "https://www.curseforge.com/minecraft/mc-mods/cf", Enabled: true},
		{FileName: "manual.jar", Type: "mod", Source: instance.SourceManual, Title: "Manual", Enabled: true},
	}}
	out := t.TempDir()

	mrPath := filepath.Join(out, "p.mrpack")
	res, err := ExportMrpack(context.Background(), in, game, mrPath, ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Referenced != 1 || res.External != 1 || len(res.Left) != 1 {
		t.Errorf("mr result %+v", res)
	}
	files := zipNames(t, mrPath)
	for n := range files {
		if strings.HasSuffix(n, ".jar") {
			t.Errorf("jar in mrpack: %s", n)
		}
	}
	if files["overrides/config/x.toml"] != "a=1" || files["overrides/options.txt"] != "fov:1" {
		t.Errorf("overrides missing: %v", files)
	}
	var ix MrIndex
	json.Unmarshal([]byte(files["modrinth.index.json"]), &ix)
	if len(ix.Files) != 1 || ix.Files[0].Hashes["sha512"] == "" || ix.Dependencies["fabric-loader"] != "0.15.0" {
		t.Errorf("index %+v", ix)
	}
	// Round trip: Nexo reads its own pack.
	if p, err := Read(mrPath); err != nil || p.ModCount != 2 || len(p.external) != 1 {
		t.Errorf("reread %+v %v", p, err)
	}

	cfPath := filepath.Join(out, "p.zip")
	res, err = ExportCurseForge(in, game, cfPath, ExportOptions{Author: "me"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Referenced != 1 || res.External != 1 {
		t.Errorf("cf result %+v", res)
	}
	files = zipNames(t, cfPath)
	for n := range files {
		if strings.HasSuffix(n, ".jar") {
			t.Errorf("jar in cf zip: %s", n)
		}
	}
	if !strings.Contains(files["modlist.html"], "CF</a> (by Bob)") {
		t.Errorf("credits: %s", files["modlist.html"])
	}
	var m CFManifest
	json.Unmarshal([]byte(files["manifest.json"]), &m)
	if len(m.Files) != 1 || m.Files[0].ProjectID != 10 || m.Minecraft.ModLoaders[0].ID != "fabric-0.15.0" {
		t.Errorf("manifest %+v", m)
	}

	res, err = ExportFolder(in, game, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(res.Path, "mods", "manual.jar")); err != nil {
		t.Error("folder backup should keep everything")
	}
	if p, err := FolderInfo(res.Path); err != nil || p.Loader != "fabric" || p.Name != "My Pack" {
		t.Errorf("folder info %+v %v", p, err)
	}
}

var _ = content.Manual{}

type rewrite struct{ to *url.URL }

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = r.to.Scheme, r.to.Host
	return http.DefaultTransport.RoundTrip(req)
}

// useServer sends every request to the test server (so whitelisted hosts work offline).
func useServer(raw string) func() {
	u, _ := url.Parse(raw)
	old := httpx.Client.Transport
	httpx.Client.Transport = rewrite{u}
	return func() { httpx.Client.Transport = old }
}
