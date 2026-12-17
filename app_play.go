package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/Arrambidee/nexo-launcher/internal/launch"
	"os"
	"path/filepath"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/bridge"
	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/game"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/loader"
)

// ErrNoLauncher means the official launcher could not be found.
var ErrNoLauncher = errors.New("the official Minecraft Launcher was not found: install it from minecraft.net or set its path in Settings")

// ErrLauncherOpen means the official launcher is running and would overwrite the profile.
var ErrLauncherOpen = errors.New("close the official Minecraft Launcher first, then press Play again")

func (a *App) launcherDir() string {
	if d := a.cfg.Get().OfficialLauncherDir; d != "" {
		return d
	}
	return bridge.DefaultDir()
}

func (a *App) findLauncher() (bridge.Launcher, bool) {
	if exe := a.cfg.Get().OfficialLauncherExe; exe != "" {
		if _, err := os.Stat(exe); err == nil {
			return bridge.Launcher{Kind: "classic", Path: exe}, true
		}
	}
	return bridge.FindLauncher()
}

// LauncherStatus tells the UI whether bridge mode can work.
type LauncherStatus struct {
	Found   bool   `json:"found"`
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Dir     string `json:"dir"`
	Running bool   `json:"running"`
}

// GetLauncherStatus reports where the official launcher is.
func (a *App) GetLauncherStatus() LauncherStatus {
	l, ok := a.findLauncher()
	return LauncherStatus{Found: ok, Kind: l.Kind, Path: l.Path, Dir: a.launcherDir(), Running: bridge.LauncherRunning()}
}

// PlayInstance launches an instance: directly with the signed-in Microsoft account,
// or through the official launcher (bridge mode) when that is chosen or nobody is signed in.
func (a *App) PlayInstance(id string) (string, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return "", err
	}
	cfg := a.cfg.Get()
	if cfg.LaunchMode == config.LaunchDirect && a.canLaunchDirect() {
		return a.launchDirect(in, launch.QuickPlay{})
	}
	l, ok := a.findLauncher()
	if !ok {
		return "", ErrNoLauncher
	}
	if bridge.LauncherRunning() {
		return "", ErrLauncherOpen
	}
	return a.runJob(id, "Opening "+in.Name, func(ctx context.Context, progress game.Progress) error {
		return a.bridgeLaunch(ctx, in, l, progress)
	})
}

func (a *App) bridgeLaunch(ctx context.Context, in *instance.Instance, l bridge.Launcher, progress game.Progress) error {
	dir := a.launcherDir()
	progress("loader", 0, 0)
	if in.Loader != loader.Vanilla && in.LoaderVersion == "" {
		vs, err := loader.List(ctx, in.Loader, in.GameVersion)
		if err != nil {
			return err
		}
		best, ok := loader.Best(vs)
		if !ok {
			return fmt.Errorf("%s has no version for Minecraft %s", in.Loader, in.GameVersion)
		}
		in.LoaderVersion = best.Version
	}

	javaExe := ""
	if in.Loader == loader.Forge || in.Loader == loader.NeoForge {
		// The Forge/NeoForge installers need Java to run.
		progress("java", 0, 0)
		m, err := a.manifests.Get(ctx)
		if err != nil {
			return err
		}
		van, err := a.cacheDir().FetchVanilla(ctx, m, in.GameVersion)
		if err != nil {
			return err
		}
		javaExe, err = a.javaMgr().Ensure(ctx, van.JavaComponent(), func(d, t int) { progress("java", d, t) })
		if err != nil {
			return err
		}
		progress("loader", 0, 0)
	}
	versionID, err := bridge.InstallLoader(ctx, dir, in, javaExe, filepath.Join(a.cfg.CacheDir(), "installers"))
	if err != nil {
		return err
	}

	progress("bridge", 0, 0)
	mem := in.MemoryMB
	if mem == 0 {
		mem = a.cfg.Get().MemoryMB
	}
	now := time.Now()
	prof := bridge.Profile{Name: in.Name, Version: versionID, GameDir: a.instances.GameDir(in.ID), MemoryMB: mem, When: now}
	for _, f := range bridge.ProfileFiles(dir) {
		// The loader installer adds its own profile that uses the shared .minecraft
		// folder; remove it so only the instance profile (with its own folder) is offered.
		if _, err := bridge.RemoveInstallerProfiles(f, versionID); err != nil {
			return err
		}
		if err := bridge.WriteProfile(f, bridge.ProfileKey(in.ID), prof); err != nil {
			return err
		}
	}
	if _, err := a.instances.Update(in.ID, func(x *instance.Instance) error {
		x.LastPlayed = now
		if x.LoaderVersion == "" {
			x.LoaderVersion = in.LoaderVersion
		}
		return nil
	}); err != nil {
		return err
	}
	progress("launch", 0, 0)
	return l.Open()
}

// removeBridgeProfile cleans the official launcher's profile for a deleted instance.
func (a *App) removeBridgeProfile(id string) {
	for _, f := range bridge.ProfileFiles(a.launcherDir()) {
		_ = bridge.RemoveProfile(f, bridge.ProfileKey(id))
	}
}
