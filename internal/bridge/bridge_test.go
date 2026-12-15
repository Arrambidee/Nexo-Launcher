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

func TestRemoveInstallerProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "launcher_profiles.json")
	doc := `{"profiles":{
	  "forge":{"name":"forge","type":"custom","lastVersionId":"1.21.1-forge-52.1.20","lastUsed":"2026-12-15T01:25:14.308Z"},
	  "mine":{"name":"My Forge","type":"custom","lastVersionId":"1.21.1-forge-52.1.20","gameDir":"C:\\games\\x"},
	  "old":{"name":"forge","type":"custom","lastVersionId":"1.20.1-forge-47.4.0"},
	  "nexo-a":{"name":"Nexo · a","type":"custom","lastVersionId":"1.21.1-forge-52.1.20","gameDir":"C:\\n"}
	},"selectedProfile":"forge","settings":{"keep":true}}`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := RemoveInstallerProfiles(path, "1.21.1-forge-52.1.20")
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	raw, _ := os.ReadFile(path)
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	ps := got["profiles"].(map[string]any)
	if ps["forge"] != nil || ps["mine"] == nil || ps["old"] == nil || ps["nexo-a"] == nil {
		t.Fatalf("wrong profiles left: %v", ps)
	}
	if _, ok := got["selectedProfile"]; ok {
		t.Fatal("selectedProfile should be cleared when it pointed at a removed profile")
	}
	if got["settings"] == nil {
		t.Fatal("other fields must be kept")
	}
	if n, _ := RemoveInstallerProfiles(filepath.Join(t.TempDir(), "none.json"), "x"); n != 0 {
		t.Fatal("missing file is fine")
	}
}
