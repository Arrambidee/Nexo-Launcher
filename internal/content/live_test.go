package content

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// Run with: NEXO_LIVE=1 go test ./internal/content -run Live -v  (add NEXO_CF_KEY for CurseForge)
func TestLiveInstall(t *testing.T) {
	if os.Getenv("NEXO_LIVE") == "" {
		t.Skip("set NEXO_LIVE=1 to run")
	}
	dir := t.TempDir()
	inst := &instance.Instance{GameVersion: "1.20.1", Loader: "fabric"}
	in := &Installer{MR: LiveModrinth, Inst: inst, GameDir: dir}
	// Sodium Extra requires Sodium.
	res, err := in.InstallModrinth(t.Context(), "sodium-extra", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range res.Installed {
		if _, err := os.Stat(filepath.Join(dir, "mods", c.FileName)); err != nil {
			t.Errorf("missing file %s", c.FileName)
		}
		t.Logf("installed %s %s by %s (dep=%v)", c.Title, c.VersionNumber, c.Author, c.Dependency)
	}
	if len(res.Installed) < 2 {
		t.Errorf("expected the mod plus its dependency, got %d", len(res.Installed))
	}
	if key := os.Getenv("NEXO_CF_KEY"); key != "" {
		in.CF = curseforge.New(key)
		in.Inst = &instance.Instance{GameVersion: "1.20.1", Loader: "forge"}
		res, err := in.InstallCurseForge(t.Context(), 238222, 0) // JEI
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("curseforge: %+v", res)
	}
}
