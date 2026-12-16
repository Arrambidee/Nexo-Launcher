package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/game"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/loader"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// JobEvent is sent to the UI as the "job" event while long work runs.
type JobEvent struct {
	ID         string `json:"id"`
	InstanceID string `json:"instanceId"`
	Title      string `json:"title"`
	Stage      string `json:"stage"`
	Done       int    `json:"done"`
	Total      int    `json:"total"`
	State      string `json:"state"` // running, done, error
	Error      string `json:"error,omitempty"`
}

type busySet struct {
	mu sync.Mutex
	m  map[string]bool
}

func (b *busySet) try(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[string]bool{}
	}
	if b.m[id] {
		return false
	}
	b.m[id] = true
	return true
}

func (b *busySet) done(id string) {
	b.mu.Lock()
	delete(b.m, id)
	b.mu.Unlock()
}

// ErrBusy means another task is running on the same instance.
var ErrBusy = errors.New("this instance is busy with another task, wait for it to finish")

func (a *App) emit(ev JobEvent) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "job", ev)
	}
}

// runJob runs fn in the background and reports progress to the UI.
func (a *App) runJob(instanceID, title string, fn func(ctx context.Context, progress game.Progress) error) (string, error) {
	if !a.busy.try(instanceID) {
		return "", ErrBusy
	}
	id := strconv.FormatInt(time.Now().UnixNano(), 36)
	ev := JobEvent{ID: id, InstanceID: instanceID, Title: title, State: "running"}
	a.emit(ev)
	go func() {
		defer a.busy.done(instanceID)
		var last time.Time
		err := fn(a.ctx, func(stage string, done, total int) {
			// Throttle: at most ~10 updates per second, but always send stage changes and the end.
			if stage == ev.Stage && done != total && time.Since(last) < 100*time.Millisecond {
				return
			}
			last = time.Now()
			ev.Stage, ev.Done, ev.Total = stage, done, total
			a.emit(ev)
		})
		if err != nil {
			ev.State, ev.Error = "error", err.Error()
		} else {
			ev.State = "done"
		}
		a.emit(ev)
	}()
	return id, nil
}

func (a *App) gameEnv() game.Env {
	return game.Env{Cache: a.cacheDir(), Java: a.javaMgr(), Manifests: a.manifests, WorkDir: a.cfg.CacheDir()}
}

// ListInstances returns every instance.
func (a *App) ListInstances() ([]instance.Instance, error) {
	list, err := a.instances.List()
	if list == nil {
		list = []instance.Instance{}
	}
	return list, err
}

// GetInstance returns one instance.
func (a *App) GetInstance(id string) (*instance.Instance, error) {
	return a.instances.Get(id)
}

// NewInstance is what the create dialog sends.
type NewInstance struct {
	Name          string `json:"name"`
	GameVersion   string `json:"gameVersion"`
	Loader        string `json:"loader"`
	LoaderVersion string `json:"loaderVersion"`
	Essential     bool   `json:"essential"` // also install the Essential mod (play with friends)
}

// CreateInstance makes the instance and starts preparing it in the background.
func (a *App) CreateInstance(req NewInstance) (*instance.Instance, error) {
	if req.Loader == "" {
		req.Loader = loader.Vanilla
	}
	if !loader.Valid(req.Loader) {
		return nil, fmt.Errorf("unknown loader %q", req.Loader)
	}
	in, err := a.instances.Create(req.Name, req.GameVersion, req.Loader, req.LoaderVersion)
	if err != nil {
		return nil, err
	}
	if req.Essential && req.Loader != loader.Vanilla {
		go func() {
			a.setEssential(in.ID, true)
			_, _ = a.PrepareInstance(in.ID)
		}()
		return in, nil
	}
	_, _ = a.PrepareInstance(in.ID)
	return in, nil
}

// PrepareInstance downloads Java, the loader and libraries for an instance.
func (a *App) PrepareInstance(id string) (string, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return "", err
	}
	return a.runJob(id, "Preparing "+in.Name, func(ctx context.Context, progress game.Progress) error {
		p, err := game.Prepare(ctx, a.gameEnv(), in, progress)
		if err != nil {
			return err
		}
		_, err = a.instances.Update(id, func(x *instance.Instance) error {
			x.VersionID, x.LoaderVersion, x.JavaComponent, x.Ready = p.VersionID, p.LoaderVersion, p.JavaComponent, true
			return nil
		})
		return err
	})
}

// RenameInstance changes the display name and memory override.
func (a *App) UpdateInstanceSettings(id, name string, memoryMB int) (*instance.Instance, error) {
	return a.instances.Update(id, func(in *instance.Instance) error {
		if name != "" {
			in.Name = name
		}
		if memoryMB < 0 {
			memoryMB = 0
		}
		in.MemoryMB = memoryMB
		return nil
	})
}

// DeleteInstance removes an instance and its folder.
func (a *App) DeleteInstance(id string) error {
	if !a.busy.try(id) {
		return ErrBusy
	}
	defer a.busy.done(id)
	if err := a.instances.Delete(id); err != nil {
		return err
	}
	a.removeBridgeProfile(id)
	return nil
}

// OpenInstanceFolder opens the instance's game folder in Explorer.
func (a *App) OpenInstanceFolder(id string) error {
	if _, err := a.instances.Get(id); err != nil {
		return err
	}
	return openInExplorer(a.instances.GameDir(id))
}

// GetLoaderVersions lists loader versions for the create dialog.
func (a *App) GetLoaderVersions(name, gameVersion string) ([]loader.Version, error) {
	vs, err := loader.List(a.ctx, name, gameVersion)
	if vs == nil {
		vs = []loader.Version{}
	}
	return vs, err
}

// InstallRequest asks to install a project into an instance.
type InstallRequest struct {
	InstanceID string `json:"instanceId"`
	Source     string `json:"source"` // modrinth or curseforge
	ProjectID  string `json:"projectId"`
	VersionID  string `json:"versionId"` // optional
}

// InstallContent installs a project and its required dependencies.
func (a *App) InstallContent(req InstallRequest) (*content.Result, error) {
	if !a.busy.try(req.InstanceID) {
		return nil, ErrBusy
	}
	defer a.busy.done(req.InstanceID)
	return a.installContent(req)
}

// installContent is InstallContent without the busy guard (the caller holds it).
func (a *App) installContent(req InstallRequest) (*content.Result, error) {
	in, err := a.instances.Get(req.InstanceID)
	if err != nil {
		return nil, err
	}
	inst := &content.Installer{MR: content.LiveModrinth, Inst: in, GameDir: a.instances.GameDir(in.ID)}
	if cf := a.curseforge(); cf != nil {
		inst.CF = cf
	}
	var res content.Result
	switch req.Source {
	case instance.SourceModrinth:
		res, err = inst.InstallModrinth(a.ctx, req.ProjectID, req.VersionID)
	case instance.SourceCurseForge:
		modID, e := strconv.Atoi(req.ProjectID)
		if e != nil {
			return nil, fmt.Errorf("bad CurseForge id %q", req.ProjectID)
		}
		fileID, _ := strconv.Atoi(req.VersionID)
		if inst.CF == nil {
			return nil, curseforge.ErrNoKey
		}
		res, err = inst.InstallCurseForge(a.ctx, modID, fileID)
	default:
		return nil, fmt.Errorf("unknown source %q", req.Source)
	}
	// Save whatever was installed, even if a later step failed.
	if len(res.Installed) > 0 {
		if _, e := a.instances.Update(in.ID, func(x *instance.Instance) error {
			for _, c := range res.Installed {
				if x.FindFile(c.Type, c.FileName) < 0 {
					x.Content = append(x.Content, c)
				}
			}
			return nil
		}); e != nil && err == nil {
			err = e
		}
	}
	if res.Installed == nil {
		res.Installed = []instance.Content{}
	}
	if res.Manual == nil {
		res.Manual = []content.Manual{}
	}
	if res.Skipped == nil {
		res.Skipped = []string{}
	}
	return &res, err
}
