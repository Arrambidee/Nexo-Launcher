package java

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestManifestJobs(t *testing.T) {
	raw := `{"files":{
	 "bin":{"type":"directory"},
	 "bin/java.exe":{"type":"file","executable":true,"downloads":{"raw":{"sha1":"aa","size":3,"url":"u1"}}},
	 "legal/x":{"type":"link","target":"../y"}
	}}`
	var m Manifest
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	jobs, err := m.Jobs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0].Dest != filepath.Join(dir, "bin", "java.exe") || jobs[0].SHA1 != "aa" {
		t.Errorf("jobs: %+v", jobs)
	}
	if st, err := os.Stat(filepath.Join(dir, "bin")); err != nil || !st.IsDir() {
		t.Error("directory not created")
	}
}

func TestManifestRejectsEscape(t *testing.T) {
	m := Manifest{Files: map[string]RuntimeFile{"../evil.exe": {Type: "file"}}}
	if _, err := m.Jobs(t.TempDir()); err == nil {
		t.Error("path escape should fail")
	}
}

func TestInstalledNeedsMarkerAndExe(t *testing.T) {
	m := Manager{Dir: t.TempDir()}
	if m.Installed("jre-legacy") != "" {
		t.Error("empty dir is not installed")
	}
	os.MkdirAll(filepath.Join(m.RuntimeDir("jre-legacy"), "bin"), 0o755)
	os.WriteFile(m.marker("jre-legacy"), []byte("8u51"), 0o644)
	if m.Installed("jre-legacy") != "" {
		t.Error("marker without java.exe is not installed")
	}
	os.WriteFile(m.JavaExe("jre-legacy"), []byte("x"), 0o755)
	if m.Installed("jre-legacy") != "8u51" {
		t.Error("should be installed")
	}
}
