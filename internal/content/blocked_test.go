package content

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

func sum(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

func TestSameFileName(t *testing.T) {
	for _, c := range []struct {
		have string
		ok   bool
	}{
		{"mod-1.0.jar", true}, {"MOD-1.0.JAR", true}, {"mod-1.0 (1).jar", true}, {"mod-1.0 (12).jar", true},
		{"mod-1.0.zip", false}, {"mod-1.0(1).jar", false}, {"other.jar", false}, {"mod-1.0 (x).jar", false},
	} {
		if got := sameFileName(c.have, "mod-1.0.jar"); got != c.ok {
			t.Errorf("%q: got %v", c.have, got)
		}
	}
}

func TestBlockedCurseForge(t *testing.T) {
	m := &curseforge.Mod{ID: 7, Name: "Cool", Slug: "cool", ClassID: curseforge.ClassMods}
	f := curseforge.File{ID: 99, FileName: "cool-1.jar", FileLength: 3, Hashes: []curseforge.FileHash{{Value: "ABC", Algo: 1}}}
	mm := BlockedCurseForge(m, f, instance.Content{Type: "mod", Title: "Cool"})
	if !mm.Watchable() || mm.SHA1 != "abc" || mm.DownloadPage != "https://www.curseforge.com/minecraft/mc-mods/cool/download/99" {
		t.Fatalf("%+v", mm)
	}
	if mm.Entry.FileName != "cool-1.jar" || !mm.Entry.Enabled || mm.Entry.Size != 3 {
		t.Fatalf("entry %+v", mm.Entry)
	}
	bad := BlockedCurseForge(m, curseforge.File{ID: 1, FileName: `..\evil.jar`}, instance.Content{})
	if bad.Watchable() {
		t.Fatal("unsafe file name must not be watched")
	}
}

func TestFindDownloaded(t *testing.T) {
	dir := t.TempDir()
	data := []byte("real mod bytes")
	m := Manual{FileName: "cool-1.jar", SHA1: sum(data), Size: int64(len(data)), Entry: &instance.Content{Type: "mod"}}

	if _, ok := FindDownloaded(dir, m); ok {
		t.Fatal("empty folder")
	}
	// Same name, wrong content (same size): rejected.
	os.WriteFile(filepath.Join(dir, "cool-1.jar"), []byte("fake mod bytes"), 0o644)
	if _, ok := FindDownloaded(dir, m); ok {
		t.Fatal("wrong hash accepted")
	}
	// The browser saved the real one as a second copy.
	os.WriteFile(filepath.Join(dir, "cool-1 (1).jar"), data, 0o644)
	p, ok := FindDownloaded(dir, m)
	if !ok || filepath.Base(p) != "cool-1 (1).jar" {
		t.Fatalf("got %q %v", p, ok)
	}
	// Renamed by the user but same bytes: found by size + hash.
	dir2 := t.TempDir()
	os.WriteFile(filepath.Join(dir2, "renamed.jar"), data, 0o644)
	if _, ok := FindDownloaded(dir2, m); !ok {
		t.Fatal("renamed file not found by hash")
	}
	// No hash from CurseForge: only the exact name and size count.
	noHash := m
	noHash.SHA1 = ""
	if _, ok := FindDownloaded(dir2, noHash); ok {
		t.Fatal("renamed file accepted without a hash")
	}
}

func TestInstallDownloaded(t *testing.T) {
	game, dl := t.TempDir(), t.TempDir()
	src := filepath.Join(dl, "cool-2.jar")
	os.WriteFile(src, []byte("new"), 0o644)
	mods := filepath.Join(game, "mods")
	os.MkdirAll(mods, 0o755)
	os.WriteFile(filepath.Join(mods, "cool-1.jar.disabled"), []byte("old"), 0o644)

	in := &instance.Instance{Content: []instance.Content{{FileName: "cool-1.jar", Type: "mod", Enabled: false, Title: "Cool"}}}
	m := Manual{Title: "Cool", FileName: "cool-2.jar", Replaces: "cool-1.jar",
		Entry: &instance.Content{FileName: "cool-2.jar", Type: "mod", Enabled: true, Title: "Cool", Author: "Me"}}
	if err := InstallDownloaded(game, in, m, src); err != nil {
		t.Fatal(err)
	}
	if len(in.Content) != 1 || in.Content[0].FileName != "cool-2.jar" || in.Content[0].Enabled || in.Content[0].Author != "Me" {
		t.Fatalf("%+v", in.Content)
	}
	if _, err := os.Stat(filepath.Join(mods, "cool-1.jar.disabled")); !os.IsNotExist(err) {
		t.Fatal("old file kept")
	}
	if b, err := os.ReadFile(filepath.Join(mods, "cool-2.jar.disabled")); err != nil || string(b) != "new" {
		t.Fatalf("new file (stays disabled like the old one): %v", err)
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("the download must stay in Downloads (copied, not moved)")
	}
	// Twice is fine (no duplicate entry).
	if err := InstallDownloaded(game, in, m, src); err != nil || len(in.Content) != 1 {
		t.Fatalf("second run: %v %d", err, len(in.Content))
	}
}
