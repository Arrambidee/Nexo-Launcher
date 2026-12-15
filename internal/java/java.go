// Package java downloads the Java runtimes Mojang publishes for the official launcher,
// so each Minecraft version gets the Java it expects.
package java

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/httpx"
)

// AllURL lists every runtime for every platform.
var AllURL = "https://launchermeta.mojang.com/v1/products/java-runtime/2ec0cc96c44e5a76b9c8b7c39df7210883d12871/all.json"

// Platform is Mojang's key for this machine.
func Platform() string {
	switch runtime.GOARCH {
	case "arm64":
		return "windows-arm64"
	case "386":
		return "windows-x86"
	default:
		return "windows-x64"
	}
}

type entry struct {
	Manifest struct {
		SHA1 string `json:"sha1"`
		URL  string `json:"url"`
	} `json:"manifest"`
	Version struct {
		Name string `json:"name"`
	} `json:"version"`
}

// RuntimeFile is one entry of a runtime manifest.
type RuntimeFile struct {
	Type       string `json:"type"` // file, directory, link
	Executable bool   `json:"executable"`
	Downloads  struct {
		Raw struct {
			SHA1 string `json:"sha1"`
			Size int64  `json:"size"`
			URL  string `json:"url"`
		} `json:"raw"`
	} `json:"downloads"`
}

// Manifest of one runtime.
type Manifest struct {
	Files map[string]RuntimeFile `json:"files"`
}

// Jobs turns a runtime manifest into download jobs under dir (directories are created).
func (m Manifest) Jobs(dir string) ([]download.Job, error) {
	paths := make([]string, 0, len(m.Files))
	for p := range m.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var jobs []download.Job
	for _, p := range paths {
		f := m.Files[p]
		clean := filepath.Clean(filepath.FromSlash(p))
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			return nil, fmt.Errorf("unsafe path in runtime manifest: %s", p)
		}
		dest := filepath.Join(dir, clean)
		switch f.Type {
		case "directory":
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return nil, err
			}
		case "file":
			jobs = append(jobs, download.Job{URL: f.Downloads.Raw.URL, Dest: dest, SHA1: f.Downloads.Raw.SHA1, Size: f.Downloads.Raw.Size})
		}
	}
	return jobs, nil
}

// Manager installs runtimes under one folder (%APPDATA%\Nexo\java).
type Manager struct {
	Dir string
}

// RuntimeDir is where a component lives.
func (m Manager) RuntimeDir(component string) string { return filepath.Join(m.Dir, component) }

// Javaw is the windowless Java executable of a component.
func (m Manager) Javaw(component string) string {
	return filepath.Join(m.RuntimeDir(component), "bin", "javaw.exe")
}

// JavaExe is java.exe (with a console, used for installers).
func (m Manager) JavaExe(component string) string {
	return filepath.Join(m.RuntimeDir(component), "bin", "java.exe")
}

func (m Manager) marker(component string) string {
	return filepath.Join(m.RuntimeDir(component), ".nexo-version")
}

// Installed returns the installed version name, or "".
func (m Manager) Installed(component string) string {
	b, err := os.ReadFile(m.marker(component))
	if err != nil {
		return ""
	}
	if _, err := os.Stat(m.JavaExe(component)); err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// Ensure installs a component if it's missing and returns the path to java.exe.
func (m Manager) Ensure(ctx context.Context, component string, progress func(done, total int)) (string, error) {
	if m.Installed(component) != "" {
		return m.JavaExe(component), nil
	}
	var all map[string]map[string][]entry
	if err := httpx.GetJSON(ctx, AllURL, nil, &all); err != nil {
		return "", fmt.Errorf("java runtime list: %w", err)
	}
	list := all[Platform()][component]
	if len(list) == 0 {
		return "", fmt.Errorf("Mojang has no %s runtime for %s", component, Platform())
	}
	e := list[0]
	var man Manifest
	if err := httpx.GetJSON(ctx, e.Manifest.URL, nil, &man); err != nil {
		return "", fmt.Errorf("java runtime manifest: %w", err)
	}
	dir := m.RuntimeDir(component)
	jobs, err := man.Jobs(dir)
	if err != nil {
		return "", err
	}
	if err := download.Many(ctx, jobs, 8, progress); err != nil {
		return "", err
	}
	if err := os.WriteFile(m.marker(component), []byte(e.Version.Name), 0o644); err != nil {
		return "", err
	}
	return m.JavaExe(component), nil
}
