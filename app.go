package main

import (
	"context"
	"os/exec"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App holds Nexo's services. Its exported methods are callable from the frontend.
type App struct {
	ctx context.Context
	cfg *config.Store
}

// NewApp creates the app around an opened config store.
func NewApp(cfg *config.Store) *App {
	return &App{cfg: cfg}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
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
