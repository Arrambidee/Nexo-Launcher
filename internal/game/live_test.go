package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/java"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// Downloads real files. Run with:
//
//	NEXO_LIVE_DIR=F:\some\dir NEXO_LIVE_LOADER=fabric NEXO_LIVE_MC=1.20.1 go test ./internal/game -run Live -v -timeout 30m
func TestLivePrepare(t *testing.T) {
	dir := os.Getenv("NEXO_LIVE_DIR")
	if dir == "" {
		t.Skip("set NEXO_LIVE_DIR to run")
	}
	ld, mc := os.Getenv("NEXO_LIVE_LOADER"), os.Getenv("NEXO_LIVE_MC")
	if ld == "" {
		ld = "fabric"
	}
	if mc == "" {
		mc = "1.20.1"
	}
	env := Env{
		Cache:     minecraft.GameDir{Root: filepath.Join(dir, "cache")},
		Java:      java.Manager{Dir: filepath.Join(dir, "java")},
		Manifests: &minecraft.ManifestCache{Path: filepath.Join(dir, "cache", "manifest.json")},
		WorkDir:   filepath.Join(dir, "work"),
	}
	in := &instance.Instance{GameVersion: mc, Loader: ld}
	last := ""
	p, err := Prepare(t.Context(), env, in, func(stage string, d, tot int) {
		if stage != last {
			t.Logf("stage %s", stage)
			last = stage
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("version %s, loader %s, java %s (%s), %d libraries", p.VersionID, p.LoaderVersion, p.JavaComponent, p.JavaExe, len(p.Version.Libraries))
}
