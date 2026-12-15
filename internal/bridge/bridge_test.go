package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteProfileKeepsOtherData(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "launcher_profiles.json")
	orig := `{"profiles":{"abc":{"name":"Latest","type":"latest-release","lastUsed":"2026-01-01T00:00:00Z"}},
	"settings":{"crashAssistance":true},"version":3,"clientToken":"keep-me"}`
	os.WriteFile(path, []byte(orig), 0o644)

	when := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	err := WriteProfile(path, ProfileKey("my-pack"), Profile{
		Name: "My Pack", Version: "fabric-loader-0.15.11-1.20.1", GameDir: `C:\x\minecraft`, MemoryMB: 6144, When: when,
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["clientToken"] != "keep-me" || doc["settings"].(map[string]any)["crashAssistance"] != true {
		t.Error("other data lost")
	}
	profiles := doc["profiles"].(map[string]any)
	if _, ok := profiles["abc"]; !ok {
		t.Error("existing profile lost")
	}
	p := profiles["nexo-my-pack"].(map[string]any)
	if p["lastVersionId"] != "fabric-loader-0.15.11-1.20.1" || p["gameDir"] != `C:\x\minecraft` || p["type"] != "custom" {
		t.Errorf("profile: %+v", p)
	}
	if p["lastUsed"] != "2026-12-14T10:00:00Z" {
		t.Errorf("lastUsed: %v", p["lastUsed"])
	}
	if s, _ := p["javaArgs"].(string); len(s) < 9 || s[:9] != "-Xmx6144M" {
		t.Errorf("javaArgs: %v", p["javaArgs"])
	}
	if _, err := os.Stat(path + ".nexo-backup"); err != nil {
		t.Error("backup missing")
	}

	// Second write keeps "created" and updates lastUsed.
	created := p["created"]
	WriteProfile(path, ProfileKey("my-pack"), Profile{Name: "My Pack", Version: "v2", GameDir: "g", When: when.Add(time.Hour)})
	b, _ = os.ReadFile(path)
	json.Unmarshal(b, &doc)
	p = doc["profiles"].(map[string]any)["nexo-my-pack"].(map[string]any)
	if p["created"] != created || p["lastVersionId"] != "v2" {
		t.Errorf("update: %+v", p)
	}

	if err := RemoveProfile(path, ProfileKey("my-pack")); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(path)
	json.Unmarshal(b, &doc)
	if _, ok := doc["profiles"].(map[string]any)["nexo-my-pack"]; ok {
		t.Error("profile not removed")
	}
}

func TestWriteProfileNewFileAndBadJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "launcher_profiles.json")
	if err := WriteProfile(path, "nexo-a", Profile{Name: "A", Version: "1.20.1", GameDir: "g", When: time.Now()}); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(path, []byte("{broken"), 0o644)
	if err := WriteProfile(path, "nexo-a", Profile{Name: "A", When: time.Now()}); err == nil {
		t.Error("broken file must not be overwritten")
	}
}

func TestProfileFiles(t *testing.T) {
	dir := t.TempDir()
	if len(ProfileFiles(dir)) != 1 {
		t.Error("only the main file by default")
	}
	os.WriteFile(filepath.Join(dir, "launcher_profiles_microsoft_store.json"), []byte("{}"), 0o644)
	if len(ProfileFiles(dir)) != 2 {
		t.Error("store file should be included")
	}
}
