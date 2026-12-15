package bridge

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// Run with NEXO_LIVE_DIR (needs a Java from the game live test at <dir>\java\java-runtime-gamma).
func TestLiveBridge(t *testing.T) {
	dir := os.Getenv("NEXO_LIVE_DIR")
	if dir == "" {
		t.Skip("set NEXO_LIVE_DIR to run")
	}
	mc := filepath.Join(dir, "fake-dot-minecraft")
	javaExe := filepath.Join(dir, "java", "java-runtime-gamma", "bin", "java.exe")
	for _, ld := range []struct{ name, ver string }{{"fabric", "0.16.14"}, {"forge", "47.4.0"}} {
		in := &instance.Instance{ID: "t-" + ld.name, Name: "T " + ld.name, GameVersion: "1.20.1", Loader: ld.name, LoaderVersion: ld.ver}
		id, err := InstallLoader(t.Context(), mc, in, javaExe, filepath.Join(dir, "work"))
		if err != nil {
			t.Fatalf("%s: %v", ld.name, err)
		}
		if _, err := os.Stat(filepath.Join(mc, "versions", id, id+".json")); err != nil {
			t.Errorf("%s: version json missing", id)
		}
		for _, f := range ProfileFiles(mc) {
			if err := WriteProfile(f, ProfileKey(in.ID), Profile{Name: in.Name, Version: id, GameDir: `C:\g`, MemoryMB: 4096, When: time.Now()}); err != nil {
				t.Fatal(err)
			}
		}
		t.Logf("%s → %s", ld.name, id)
	}
	b, _ := os.ReadFile(filepath.Join(mc, "launcher_profiles.json"))
	t.Logf("profiles: %d bytes", len(b))
}
