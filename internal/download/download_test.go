package download

import (
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func sum(b []byte) string {
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:])
}

func TestFileVerifiesAndSkips(t *testing.T) {
	body := []byte("hello nexo")
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		w.Write(body)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "a", "b.txt")
	j := Job{URL: srv.URL + "/f", Dest: dest, SHA1: sum(body)}
	if err := File(t.Context(), j); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != string(body) {
		t.Fatalf("content %q", got)
	}
	if err := File(t.Context(), j); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Errorf("second call should skip, hits=%d", hits.Load())
	}

	bad := Job{URL: srv.URL + "/f", Dest: filepath.Join(t.TempDir(), "c"), SHA1: "0000"}
	if err := File(t.Context(), bad); err == nil {
		t.Error("hash mismatch should fail")
	}
	if _, err := os.Stat(bad.Dest); err == nil {
		t.Error("bad file must not be kept")
	}
	if err := File(t.Context(), Job{URL: srv.URL + "/missing", Dest: filepath.Join(t.TempDir(), "m")}); err == nil {
		t.Error("404 should fail")
	}
}

func TestMany(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.URL.Path))
	}))
	defer srv.Close()
	dir := t.TempDir()
	var jobs []Job
	for i := 0; i < 20; i++ {
		jobs = append(jobs, Job{URL: srv.URL + "/" + string(rune('a'+i)), Dest: filepath.Join(dir, string(rune('a'+i)))})
	}
	var last int
	if err := Many(t.Context(), jobs, 4, func(done, total int) {
		if total != 20 {
			t.Errorf("total %d", total)
		}
		if done > last {
			last = done
		}
	}); err != nil {
		t.Fatal(err)
	}
	if last != 20 {
		t.Errorf("progress reached %d", last)
	}
}

func TestCurseForgeCDNDetection(t *testing.T) {
	if !isCurseForgeCDN("https://edge.forgecdn.net/files/1/2/a.jar") || !isCurseForgeCDN("https://mediafilez.forgecdn.net/x") {
		t.Error("forgecdn not detected")
	}
	if isCurseForgeCDN("https://cdn.modrinth.com/data/x.jar") {
		t.Error("modrinth wrongly detected")
	}
}
