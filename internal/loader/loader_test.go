package loader

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestNeoForgePrefix(t *testing.T) {
	cases := map[string]string{
		"1.21.1": "21.1.",
		"1.21":   "21.0.",
		"1.20.4": "20.4.",
		"26.1":   "26.1.0.",
		"26.1.2": "26.1.2.",
	}
	for mc, want := range cases {
		if got := NeoForgePrefix(mc); got != want {
			t.Errorf("NeoForgePrefix(%q)=%q want %q", mc, got, want)
		}
	}
}

func TestFilterNeoForge(t *testing.T) {
	all := []string{"21.0.1-beta", "21.1.9", "21.1.10", "21.1.2-beta", "21.10.1", "20.4.1"}
	got := FilterNeoForge(all, "1.21.1")
	if len(got) != 3 || got[0].Version != "21.1.10" || got[1].Version != "21.1.9" || got[2].Stable {
		t.Errorf("got %+v", got)
	}
	b, _ := Best(got)
	if b.Version != "21.1.10" {
		t.Errorf("best %+v", b)
	}
}

func TestParseForgeMetadata(t *testing.T) {
	xml := `<metadata><versioning><versions>
	<version>1.20.1-47.1.0</version><version>1.20.1-47.10.0</version><version>1.20.1-47.2.0</version>
	<version>1.19.2-43.2.0</version></versions></versioning></metadata>`
	got, err := ParseForgeMetadata([]byte(xml), "1.20.1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0] != "47.10.0" || got[2] != "47.1.0" {
		t.Errorf("got %v", got)
	}
}

func TestCompareVersions(t *testing.T) {
	if compareVersions("1.2.10", "1.2.9") <= 0 || compareVersions("1.0", "1.0") != 0 || compareVersions("21.1.1", "21.1.1-beta") <= 0 {
		t.Error("compareVersions")
	}
}

func TestBestPrefersRecommended(t *testing.T) {
	vs := []Version{{Version: "3", Stable: false}, {Version: "2", Stable: true}, {Version: "1", Recommended: true, Stable: true}}
	if b, _ := Best(vs); b.Version != "1" {
		t.Errorf("best %v", b)
	}
	if b, _ := Best(vs[:2]); b.Version != "2" {
		t.Errorf("best stable %v", b)
	}
	if _, ok := Best(nil); ok {
		t.Error("empty")
	}
}

func makeJar(t *testing.T, files map[string]string) string {
	p := filepath.Join(t.TempDir(), "installer.jar")
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	for name, body := range files {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	f.Close()
	return p
}

func TestInstallerVersionID(t *testing.T) {
	id, err := InstallerVersionID(makeJar(t, map[string]string{"version.json": `{"id":"1.20.1-forge-47.2.0"}`}))
	if err != nil || id != "1.20.1-forge-47.2.0" {
		t.Errorf("modern: %q %v", id, err)
	}
	id, err = InstallerVersionID(makeJar(t, map[string]string{"install_profile.json": `{"install":{"target":"1.12.2-forge-14.23.5.2860"}}`}))
	if err != nil || id != "1.12.2-forge-14.23.5.2860" {
		t.Errorf("legacy: %q %v", id, err)
	}
	if _, err := InstallerVersionID(makeJar(t, map[string]string{"x": "y"})); err == nil {
		t.Error("expected error")
	}
}

func TestEnsureLauncherProfiles(t *testing.T) {
	dir := t.TempDir()
	if err := EnsureLauncherProfiles(dir); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "launcher_profiles.json"), []byte("keep"), 0o644)
	EnsureLauncherProfiles(dir)
	b, _ := os.ReadFile(filepath.Join(dir, "launcher_profiles.json"))
	if string(b) != "keep" {
		t.Error("existing file must not be overwritten")
	}
}
