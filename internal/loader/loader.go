// Package loader lists and installs mod loaders: Fabric and Quilt through their
// meta APIs, Forge and NeoForge by running their official installer headless.
package loader

import (
	"archive/zip"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/httpx"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// Loader names.
const (
	Vanilla  = "vanilla"
	Fabric   = "fabric"
	Quilt    = "quilt"
	Forge    = "forge"
	NeoForge = "neoforge"
)

// Endpoints (variables so tests can swap them).
var (
	FabricMeta      = "https://meta.fabricmc.net/v2"
	QuiltMeta       = "https://meta.quiltmc.org/v3"
	ForgeMaven      = "https://maven.minecraftforge.net/net/minecraftforge/forge"
	ForgePromotions = "https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json"
	NeoForgeMaven   = "https://maven.neoforged.net/releases/net/neoforged/neoforge"
	NeoForgeList    = "https://maven.neoforged.net/api/maven/versions/releases/net/neoforged/neoforge"
)

// Version is one loader version.
type Version struct {
	Version     string `json:"version"`
	Stable      bool   `json:"stable"`
	Recommended bool   `json:"recommended"`
}

// Valid reports whether name is a known loader.
func Valid(name string) bool {
	switch name {
	case Vanilla, Fabric, Quilt, Forge, NeoForge:
		return true
	}
	return false
}

// List returns loader versions for a Minecraft version, best first.
func List(ctx context.Context, name, mc string) ([]Version, error) {
	switch name {
	case Fabric:
		return listFabricLike(ctx, FabricMeta, mc)
	case Quilt:
		return listFabricLike(ctx, QuiltMeta, mc)
	case Forge:
		return listForge(ctx, mc)
	case NeoForge:
		return listNeoForge(ctx, mc)
	case Vanilla:
		return nil, nil
	}
	return nil, fmt.Errorf("unknown loader %q", name)
}

// Best picks the recommended, else the first stable, else the first version.
func Best(vs []Version) (Version, bool) {
	for _, v := range vs {
		if v.Recommended {
			return v, true
		}
	}
	for _, v := range vs {
		if v.Stable {
			return v, true
		}
	}
	if len(vs) > 0 {
		return vs[0], true
	}
	return Version{}, false
}

func listFabricLike(ctx context.Context, base, mc string) ([]Version, error) {
	var raw []struct {
		Loader struct {
			Version string `json:"version"`
			Stable  *bool  `json:"stable"`
		} `json:"loader"`
	}
	if err := httpx.GetJSON(ctx, base+"/versions/loader/"+mc, nil, &raw); err != nil {
		return nil, err
	}
	out := make([]Version, 0, len(raw))
	for _, r := range raw {
		stable := !strings.Contains(r.Loader.Version, "beta") && !strings.Contains(r.Loader.Version, "alpha") && !strings.Contains(r.Loader.Version, "rc")
		if r.Loader.Stable != nil {
			stable = *r.Loader.Stable
		}
		out = append(out, Version{Version: r.Loader.Version, Stable: stable})
	}
	return out, nil
}

type mavenMetadata struct {
	Versions []string `xml:"versioning>versions>version"`
}

// ParseForgeMetadata keeps "<mc>-<forge>" entries for one Minecraft version, newest first.
func ParseForgeMetadata(data []byte, mc string) ([]string, error) {
	var m mavenMetadata
	if err := xml.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	var out []string
	for _, v := range m.Versions {
		if strings.HasPrefix(v, mc+"-") {
			out = append(out, strings.TrimPrefix(v, mc+"-"))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return compareVersions(out[i], out[j]) > 0 })
	return out, nil
}

func listForge(ctx context.Context, mc string) ([]Version, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, err := getBytes(ctx, ForgeMaven+"/maven-metadata.xml")
	if err != nil {
		return nil, err
	}
	versions, err := ParseForgeMetadata(data, mc)
	if err != nil {
		return nil, err
	}
	var promos struct {
		Promos map[string]string `json:"promos"`
	}
	_ = httpx.GetJSON(ctx, ForgePromotions, nil, &promos)
	rec := promos.Promos[mc+"-recommended"]
	latest := promos.Promos[mc+"-latest"]
	out := make([]Version, 0, len(versions))
	for _, v := range versions {
		out = append(out, Version{Version: v, Stable: v == rec || v == latest || rec == "", Recommended: v == rec})
	}
	return out, nil
}

// NeoForgePrefix maps a Minecraft version to the NeoForge version prefix:
// 1.21.1 → "21.1.", 1.21 → "21.0.", 26.1 → "26.1.0.", 26.1.2 → "26.1.2.".
func NeoForgePrefix(mc string) string {
	p := strings.Split(mc, ".")
	if p[0] == "1" {
		if len(p) < 2 {
			return ""
		}
		minor := "0"
		if len(p) > 2 {
			minor = p[2]
		}
		return p[1] + "." + minor + "."
	}
	if len(p) < 2 {
		return ""
	}
	patch := "0"
	if len(p) > 2 {
		patch = p[2]
	}
	return p[0] + "." + p[1] + "." + patch + "."
}

// FilterNeoForge keeps versions for mc, newest first.
func FilterNeoForge(all []string, mc string) []Version {
	prefix := NeoForgePrefix(mc)
	if prefix == "" {
		return nil
	}
	var out []Version
	for _, v := range all {
		if strings.HasPrefix(v, prefix) {
			out = append(out, Version{Version: v, Stable: !strings.Contains(v, "beta") && !strings.Contains(v, "alpha")})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return compareVersions(out[i].Version, out[j].Version) > 0 })
	return out
}

func listNeoForge(ctx context.Context, mc string) ([]Version, error) {
	var res struct {
		Versions []string `json:"versions"`
	}
	if err := httpx.GetJSON(ctx, NeoForgeList, nil, &res); err != nil {
		return nil, err
	}
	return FilterNeoForge(res.Versions, mc), nil
}

// compareVersions compares dotted versions numerically ("47.10.0" > "47.9.1").
func compareVersions(a, b string) int {
	pa := strings.FieldsFunc(a, func(r rune) bool { return r == '.' || r == '-' })
	pb := strings.FieldsFunc(b, func(r rune) bool { return r == '.' || r == '-' })
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var sa, sb string
		if i < len(pa) {
			sa = pa[i]
		}
		if i < len(pb) {
			sb = pb[i]
		}
		na, ea := strconv.Atoi(sa)
		nb, eb := strconv.Atoi(sb)
		switch {
		case ea == nil && eb == nil:
			if na != nb {
				if na > nb {
					return 1
				}
				return -1
			}
		case sa != sb:
			// A release ("") sorts after a pre-release tag ("beta").
			if sa == "" {
				return 1
			}
			if sb == "" {
				return -1
			}
			if sa > sb {
				return 1
			}
			return -1
		}
	}
	return 0
}

func getBytes(ctx context.Context, url string) ([]byte, error) {
	tmp, err := os.CreateTemp("", "nexo-*")
	if err != nil {
		return nil, err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	if err := download.File(ctx, download.Job{URL: url, Dest: tmp.Name() + ".dl"}); err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name() + ".dl")
	return os.ReadFile(tmp.Name() + ".dl")
}

// Install puts the loader into gd and returns the version id to launch.
// javaExe is needed for Forge and NeoForge installers.
func Install(ctx context.Context, name, mc, version string, gd minecraft.GameDir, javaExe, workDir string) (string, error) {
	switch name {
	case Vanilla, "":
		return mc, nil
	case Fabric:
		return installFabricLike(ctx, FabricMeta, mc, version, gd)
	case Quilt:
		return installFabricLike(ctx, QuiltMeta, mc, version, gd)
	case Forge:
		full := mc + "-" + version
		url := fmt.Sprintf("%s/%s/forge-%s-installer.jar", ForgeMaven, full, full)
		return runInstaller(ctx, url, gd, javaExe, workDir)
	case NeoForge:
		url := fmt.Sprintf("%s/%s/neoforge-%s-installer.jar", NeoForgeMaven, version, version)
		return runInstaller(ctx, url, gd, javaExe, workDir)
	}
	return "", fmt.Errorf("unknown loader %q", name)
}

func installFabricLike(ctx context.Context, base, mc, version string, gd minecraft.GameDir) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	raw, err := getBytes(ctx, fmt.Sprintf("%s/versions/loader/%s/%s/profile/json", base, mc, version))
	if err != nil {
		return "", err
	}
	var head struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &head); err != nil || head.ID == "" {
		return "", fmt.Errorf("bad loader profile: %v", err)
	}
	if err := gd.WriteVersion(head.ID, raw); err != nil {
		return "", err
	}
	return head.ID, nil
}

// InstallerVersionID reads the id of the version an installer jar will create.
func InstallerVersionID(jarPath string) (string, error) {
	zr, err := zip.OpenReader(jarPath)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	read := func(name string) ([]byte, error) {
		for _, f := range zr.File {
			if f.Name == name {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, 16<<20))
			}
		}
		return nil, os.ErrNotExist
	}
	if b, err := read("version.json"); err == nil {
		var v struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(b, &v) == nil && v.ID != "" {
			return v.ID, nil
		}
	}
	// Old installers: install_profile.json → install.target
	if b, err := read("install_profile.json"); err == nil {
		var p struct {
			Version string `json:"version"`
			Install struct {
				Target string `json:"target"`
			} `json:"install"`
		}
		if json.Unmarshal(b, &p) == nil {
			if p.Version != "" {
				return p.Version, nil
			}
			if p.Install.Target != "" {
				return p.Install.Target, nil
			}
		}
	}
	return "", errors.New("installer has no version id")
}

// EnsureLauncherProfiles creates the launcher_profiles.json the installers insist on.
func EnsureLauncherProfiles(root string) error {
	p := filepath.Join(root, "launcher_profiles.json")
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(`{"profiles":{},"settings":{},"version":3}`), 0o644)
}

func runInstaller(ctx context.Context, url string, gd minecraft.GameDir, javaExe, workDir string) (string, error) {
	if javaExe == "" {
		return "", errors.New("java is needed to run the loader installer")
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return "", err
	}
	jar := filepath.Join(workDir, filepath.Base(url))
	if err := download.File(ctx, download.Job{URL: url, Dest: jar}); err != nil {
		return "", fmt.Errorf("installer download: %w", err)
	}
	id, err := InstallerVersionID(jar)
	if err != nil {
		return "", err
	}
	if gd.HasVersion(id) {
		return id, nil
	}
	if err := EnsureLauncherProfiles(gd.Root); err != nil {
		return "", err
	}
	logPath := jar + ".log"
	logf, err := os.Create(logPath)
	if err != nil {
		return "", err
	}
	defer logf.Close()
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, javaExe, "-jar", jar, "--installClient", gd.Root)
	cmd.Dir = workDir
	cmd.Stdout = logf
	cmd.Stderr = logf
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("loader installer failed (see %s): %w", logPath, err)
	}
	if !gd.HasVersion(id) {
		return "", fmt.Errorf("installer finished but %s was not created (see %s)", id, logPath)
	}
	return id, nil
}
