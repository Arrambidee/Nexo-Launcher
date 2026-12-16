// Package bridge launches instances through the official Minecraft Launcher:
// it installs the loader into the launcher's folder, writes a profile that points
// to the instance's game folder, marks it as most recent and opens the launcher.
// The user presses Play there (Nexo never clicks it).
package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/loader"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// DefaultDir is %APPDATA%\.minecraft.
func DefaultDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, ".minecraft")
}

// ProfileKey is the key Nexo uses for an instance in launcher_profiles.json.
func ProfileKey(instanceID string) string { return "nexo-" + instanceID }

// InstallLoader makes versionID available in the official launcher's folder.
// Vanilla needs nothing (the launcher downloads it). Fabric/Quilt get their profile
// JSON (the launcher fetches the libraries). Forge/NeoForge run their installer.
func InstallLoader(ctx context.Context, dir string, in *instance.Instance, javaExe, workDir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := loader.EnsureLauncherProfiles(dir); err != nil {
		return "", err
	}
	return loader.Install(ctx, in.Loader, in.GameVersion, in.LoaderVersion, minecraft.GameDir{Root: dir}, javaExe, workDir)
}

// ProfileFiles are the profile files the official launcher may read.
func ProfileFiles(dir string) []string {
	files := []string{filepath.Join(dir, "launcher_profiles.json")}
	// The Microsoft Store / Xbox app launcher keeps its own copy.
	store := filepath.Join(dir, "launcher_profiles_microsoft_store.json")
	if _, err := os.Stat(store); err == nil {
		files = append(files, store)
	}
	return files
}

// Profile is what Nexo writes for an instance.
type Profile struct {
	Name     string
	Version  string
	GameDir  string
	MemoryMB int
	When     time.Time
}

// WriteProfile adds or updates Nexo's profile in one launcher_profiles.json, keeping
// everything else in the file as it was. The first time, a backup is kept.
func WriteProfile(path, key string, p Profile) error {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	doc := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("%s is not valid JSON: %w", filepath.Base(path), err)
		}
		backup := path + ".nexo-backup"
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			_ = os.WriteFile(backup, raw, 0o644)
		}
	}
	profiles, _ := doc["profiles"].(map[string]any)
	if profiles == nil {
		profiles = map[string]any{}
	}
	prof, _ := profiles[key].(map[string]any)
	if prof == nil {
		prof = map[string]any{"created": p.When.UTC().Format(time.RFC3339Nano)}
	}
	prof["name"] = "Nexo · " + p.Name
	prof["type"] = "custom"
	prof["icon"] = "Enchanting_Table"
	prof["lastVersionId"] = p.Version
	prof["gameDir"] = p.GameDir
	prof["lastUsed"] = p.When.UTC().Format(time.RFC3339Nano)
	if p.MemoryMB > 0 {
		prof["javaArgs"] = fmt.Sprintf("-Xmx%dM -Xms512M -XX:+UnlockExperimentalVMOptions -XX:+UseG1GC -XX:G1NewSizePercent=20 -XX:G1ReservePercent=20 -XX:MaxGCPauseMillis=50 -XX:G1HeapRegionSize=32M", p.MemoryMB)
	}
	profiles[key] = prof
	doc["profiles"] = profiles
	// Older launchers select by this field.
	if _, ok := doc["selectedProfile"]; ok {
		doc["selectedProfile"] = key
	}
	if _, ok := doc["version"]; !ok {
		doc["version"] = 3
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// RemoveProfile deletes Nexo's profile for an instance (used when an instance is deleted).
func RemoveProfile(path, key string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	doc := map[string]any{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	profiles, _ := doc["profiles"].(map[string]any)
	if _, ok := profiles[key]; !ok {
		return nil
	}
	delete(profiles, key)
	out, _ := json.MarshalIndent(doc, "", "  ")
	return os.WriteFile(path, out, 0o644)
}

// Launcher is how to start the official launcher.
type Launcher struct {
	Kind string // classic, store
	Path string
}

const storeApp = `Microsoft.4297127D64EC6_8wekyb3d8bbwe`

// FindLauncher looks for the official launcher (classic installer or Microsoft Store app).
func FindLauncher() (Launcher, bool) {
	var candidates []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := os.Getenv(env); base != "" {
			candidates = append(candidates,
				filepath.Join(base, "Minecraft Launcher", "MinecraftLauncher.exe"),
				filepath.Join(base, "Minecraft", "MinecraftLauncher.exe"))
		}
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return Launcher{Kind: "classic", Path: c}, true
		}
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		if _, err := os.Stat(filepath.Join(local, "Packages", storeApp)); err == nil {
			return Launcher{Kind: "store", Path: `shell:AppsFolder\` + storeApp + `!Minecraft`}, true
		}
	}
	return Launcher{}, false
}

// Open starts the official launcher without waiting for it.
func (l Launcher) Open() error {
	var cmd *exec.Cmd
	switch l.Kind {
	case "classic":
		cmd = exec.Command(l.Path)
		cmd.Dir = filepath.Dir(l.Path)
	case "store":
		cmd = exec.Command("explorer.exe", l.Path)
	default:
		return errors.New("official launcher not found")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}
	return cmd.Start()
}

// LauncherRunning reports whether the official launcher is open (it would
// overwrite profile changes when it saves, so the user should close it first).
func LauncherRunning() bool {
	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW: no console flash
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	s := strings.ToLower(string(out))
	return strings.Contains(s, `"minecraftlauncher.exe"`) || strings.Contains(s, `"minecraft.exe"`)
}

// installerProfile reports whether a profile looks like one a loader installer adds
// (Forge "forge", NeoForge "NeoForge", "fabric-loader-…", "quilt-loader-…").
func installerProfile(key string, prof map[string]any) bool {
	if strings.HasPrefix(key, "nexo-") {
		return false
	}
	if dir, _ := prof["gameDir"].(string); dir != "" {
		return false // someone set a folder for it: not the installer's default profile
	}
	for _, s := range []string{strings.ToLower(key), strings.ToLower(fmt.Sprint(prof["name"]))} {
		if s == "forge" || s == "neoforge" || strings.HasPrefix(s, "fabric-loader") || strings.HasPrefix(s, "quilt-loader") {
			return true
		}
	}
	return false
}

// RemoveInstallerProfiles deletes the profiles that the Forge/NeoForge/Fabric/Quilt
// installers add for versionID. They use the shared .minecraft folder, so if the
// player picked one by mistake the game would start without the instance's mods,
// worlds and settings. Returns how many were removed.
func RemoveInstallerProfiles(path, versionID string) (int, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	doc := map[string]any{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return 0, fmt.Errorf("%s is not valid JSON: %w", filepath.Base(path), err)
	}
	profiles, _ := doc["profiles"].(map[string]any)
	n := 0
	for key, v := range profiles {
		prof, _ := v.(map[string]any)
		if prof == nil || prof["lastVersionId"] != versionID || !installerProfile(key, prof) {
			continue
		}
		delete(profiles, key)
		n++
	}
	if n == 0 {
		return 0, nil
	}
	if sel, _ := doc["selectedProfile"].(string); sel != "" && profiles[sel] == nil {
		delete(doc, "selectedProfile")
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return 0, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o644); err != nil {
		return 0, err
	}
	return n, os.Rename(tmp, path)
}
