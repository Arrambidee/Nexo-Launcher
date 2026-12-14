package main

import (
	"context"
	"os/exec"
	"path/filepath"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App holds Nexo's services. Its exported methods are callable from the frontend.
type App struct {
	ctx       context.Context
	cfg       *config.Store
	manifests *minecraft.ManifestCache
}

// NewApp creates the app around an opened config store.
func NewApp(cfg *config.Store) *App {
	return &App{
		cfg:       cfg,
		manifests: &minecraft.ManifestCache{Path: filepath.Join(cfg.CacheDir(), "version_manifest_v2.json")},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// curseforge returns a client for the configured key, or nil without a key.
func (a *App) curseforge() *curseforge.Client {
	return curseforge.New(a.cfg.Get().CurseForgeAPIKey)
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
	return a.cfg.Save(c)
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
