package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/java"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App holds Nexo's services. Its exported methods are callable from the frontend.
type App struct {
	ctx       context.Context
	cfg       *config.Store
	manifests *minecraft.ManifestCache
	instances *instance.Manager
	busy      busySet
}

// NewApp creates the app around an opened config store.
func NewApp(cfg *config.Store) *App {
	a := &App{
		cfg:       cfg,
		manifests: &minecraft.ManifestCache{Path: filepath.Join(cfg.CacheDir(), "version_manifest_v2.json")},
		instances: &instance.Manager{Root: cfg.InstancesDir()},
	}
	// CurseForge's CDN wants the key on downloads too.
	download.CurseForgeKey = a.curseForgeKey
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if theme := a.cfg.Get().Theme; theme != config.ThemeWorkshop { // the .exe already has that one
		go setWindowIcon(theme)
	}
}

// cacheDir is the shared .minecraft-style cache (versions, libraries, assets).
func (a *App) cacheDir() minecraft.GameDir { return minecraft.GameDir{Root: a.cfg.CacheDir()} }

func (a *App) javaMgr() java.Manager { return java.Manager{Dir: a.cfg.JavaDir()} }

// curseforge returns a client for the configured key, or nil without a key.
// builtInCurseForgeKey is empty in normal builds. A private test build can set it with
// -ldflags "-X main.builtInCurseForgeKey=..." so testers get CurseForge without their own
// key. It is never written in the code or in config.json, and never shown in Settings.
var builtInCurseForgeKey string

// builtInCurseForgeProxy is the address of Nexo's CurseForge proxy (see proxy/), set at
// build time with -ldflags "-X main.builtInCurseForgeProxy=https://....workers.dev/v1".
// The proxy holds the key, so builds shared with friends carry no key at all.
var builtInCurseForgeProxy string

// builtInAzureClientID works like builtInCurseForgeKey for the Microsoft sign-in app ID
// (not a secret): a test build can set it so testers can sign in without typing it.
var builtInAzureClientID string

// azureClientID is the ID from Settings, else the build's (if any).
func azureClientID(c config.Config) string {
	if id := strings.TrimSpace(c.AzureClientID); id != "" {
		return id
	}
	return builtInAzureClientID
}

// curseForgeKey is the user's own key from Settings, else the build's key (if any).
func (a *App) curseForgeKey() string {
	if k := strings.TrimSpace(a.cfg.Get().CurseForgeAPIKey); k != "" {
		return k
	}
	return builtInCurseForgeKey
}

// curseforge prefers the user's own key, then a key baked into a private build, then
// the proxy. Nil means no CurseForge (Modrinth only).
func (a *App) curseforge() *curseforge.Client {
	if c := curseforge.New(a.curseForgeKey()); c != nil {
		return c
	}
	if builtInCurseForgeProxy != "" {
		return curseforge.NewProxy(builtInCurseForgeProxy)
	}
	return nil
}

// AppInfo is static information shown in Settings.
type AppInfo struct {
	Version string `json:"version"`
	DataDir string `json:"dataDir"`
}

// GetAppInfo returns the version and data folder.
func (a *App) GetAppInfo() AppInfo {
	return AppInfo{Version: config.AppVersion, DataDir: a.cfg.Dir()}
}

// GetConfig returns the current settings.
func (a *App) GetConfig() config.Config {
	return a.cfg.Get()
}

// SaveConfig stores new settings and returns them as saved (normalized).
func (a *App) SaveConfig(c config.Config) (config.Config, error) {
	before := a.cfg.Get().Theme
	saved, err := a.cfg.Save(c)
	if err == nil && saved.Theme != before {
		a.repaintTitleBar(saved.Theme)
	}
	return saved, err
}

// OpenURL opens a link in the user's default browser.
func (a *App) OpenURL(url string) {
	runtime.BrowserOpenURL(a.ctx, url)
}

// OpenDataFolder opens %APPDATA%\Nexo in Explorer.
func (a *App) OpenDataFolder() error {
	return openInExplorer(a.cfg.Dir())
}

func openInExplorer(path string) error {
	return exec.Command("explorer", path).Start()
}
