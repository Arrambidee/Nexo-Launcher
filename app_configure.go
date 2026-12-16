package main

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/loader"
)

// EssentialProjectID is the Essential mod on Modrinth (modrinth.com/mod/essential). It's an
// ordinary mod: it runs inside the game and needs no other launcher.
const EssentialProjectID = "k2ZPuTBm"

func isEssential(c instance.Content) bool {
	if c.Type != "mod" {
		return false
	}
	if c.Source == instance.SourceModrinth && c.ProjectID == EssentialProjectID {
		return true
	}
	f := strings.ToLower(c.FileName)
	return strings.HasPrefix(f, "essential-") || strings.HasPrefix(f, "essential_")
}

// HasEssential reports whether an instance has the Essential mod.
func (a *App) HasEssential(id string) bool {
	in, err := a.instances.Get(id)
	if err != nil {
		return false
	}
	for _, c := range in.Content {
		if isEssential(c) {
			return true
		}
	}
	return false
}

// setEssential installs (on) or removes (off) the Essential mod. A failure is shown to
// the user as a job error, since it runs after the dialog closed.
func (a *App) setEssential(id string, on bool) error {
	err := a.changeEssential(id, on)
	if err != nil {
		in, _ := a.instances.Get(id)
		name := id
		if in != nil {
			name = in.Name
		}
		a.emit(JobEvent{
			ID: strconv.FormatInt(time.Now().UnixNano(), 36), InstanceID: id, Title: "Essential · " + name,
			State: "error", Error: err.Error(),
		})
	}
	return err
}

func (a *App) changeEssential(id string, on bool) error {
	if on == a.HasEssential(id) {
		return nil
	}
	if !on {
		_, err := a.withContent(id, func(gameDir string, in *instance.Instance) error {
			for _, c := range append([]instance.Content{}, in.Content...) {
				if isEssential(c) {
					if err := content.Remove(gameDir, in, c.Type, c.FileName); err != nil {
						return err
					}
				}
			}
			return nil
		})
		return err
	}
	in, err := a.instances.Get(id)
	if err != nil {
		return err
	}
	if in.Loader == loader.Vanilla {
		return errors.New("Essential needs a mod loader (Fabric, Forge or NeoForge)")
	}
	if !a.busy.try(id) {
		return ErrBusy
	}
	defer a.busy.done(id)
	res, err := a.installContent(InstallRequest{InstanceID: id, Source: instance.SourceModrinth, ProjectID: EssentialProjectID})
	if err == nil && len(res.Installed) == 0 {
		err = errors.New("Essential has no version for " + in.GameVersion + " with " + in.Loader)
	}
	if err != nil {
		return errors.New("could not add Essential: " + err.Error())
	}
	return nil
}

// InstanceConfig is what the Configure dialog sends.
type InstanceConfig struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	GameVersion   string `json:"gameVersion"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion"` // "" = latest
	MemoryMB      int    `json:"memoryMb"`      // 0 = use the global setting
	Essential     bool   `json:"essential"`
}

// ConfigureInstance changes an instance's name, Minecraft version, loader, memory and the
// Essential switch. A new version or loader makes Nexo prepare the instance again; the mods
// stay, and "Update all" in the Mods tab moves them to the new version.
func (a *App) ConfigureInstance(cfg InstanceConfig) (*instance.Instance, error) {
	if cfg.Loader == "" {
		cfg.Loader = loader.Vanilla
	}
	if !loader.Valid(cfg.Loader) {
		return nil, errors.New("unknown loader " + cfg.Loader)
	}
	if cfg.GameVersion == "" {
		return nil, errors.New("choose a Minecraft version")
	}
	runningMu.Lock()
	_, isRunning := running[cfg.ID]
	runningMu.Unlock()
	if isRunning {
		return nil, errors.New("close the game before changing this instance")
	}
	if !a.busy.try(cfg.ID) {
		return nil, ErrBusy
	}
	changedGame := false
	in, err := a.instances.Update(cfg.ID, func(x *instance.Instance) error {
		if n := strings.TrimSpace(cfg.Name); n != "" {
			x.Name = n
		}
		if cfg.MemoryMB < 0 {
			cfg.MemoryMB = 0
		}
		x.MemoryMB = cfg.MemoryMB
		if x.GameVersion != cfg.GameVersion || x.Loader != cfg.Loader || (cfg.LoaderVersion != "" && x.LoaderVersion != cfg.LoaderVersion) {
			changedGame = true
			x.GameVersion, x.Loader, x.LoaderVersion = cfg.GameVersion, cfg.Loader, cfg.LoaderVersion
			x.Ready, x.VersionID, x.JavaComponent = false, "", ""
		}
		return nil
	})
	a.busy.done(cfg.ID)
	if err != nil {
		return nil, err
	}
	if changedGame {
		a.removeBridgeProfile(cfg.ID)
	}

	wantEssential := cfg.Essential && cfg.Loader != loader.Vanilla
	go func() {
		// A new game version needs Essential's matching build: swap it.
		if changedGame && a.HasEssential(cfg.ID) {
			_ = a.setEssential(cfg.ID, false)
		}
		_ = a.setEssential(cfg.ID, wantEssential)
		if changedGame {
			_, _ = a.PrepareInstance(cfg.ID)
		}
	}()
	return in, nil
}
