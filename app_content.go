package main

import (
	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// withContent runs fn on an instance under the busy guard and saves it.
func (a *App) withContent(id string, fn func(gameDir string, in *instance.Instance) error) (*instance.Instance, error) {
	if !a.busy.try(id) {
		return nil, ErrBusy
	}
	defer a.busy.done(id)
	gameDir := a.instances.GameDir(id)
	return a.instances.Update(id, func(in *instance.Instance) error {
		if _, err := content.Sync(gameDir, in); err != nil {
			return err
		}
		return fn(gameDir, in)
	})
}

// SyncInstance re-reads the instance folders (files added or removed by hand).
func (a *App) SyncInstance(id string) (*instance.Instance, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return nil, err
	}
	changed, err := content.Sync(a.instances.GameDir(id), in)
	if err != nil || !changed {
		return in, err
	}
	return a.instances.Update(id, func(x *instance.Instance) error {
		_, err := content.Sync(a.instances.GameDir(id), x)
		return err
	})
}

// SetContentEnabled turns a mod/pack on or off (renames it to .disabled).
func (a *App) SetContentEnabled(id, contentType, fileName string, enabled bool) (*instance.Instance, error) {
	return a.withContent(id, func(gameDir string, in *instance.Instance) error {
		return content.SetEnabled(gameDir, in, contentType, fileName, enabled)
	})
}

// RemoveContent deletes a mod/pack file from the instance.
func (a *App) RemoveContent(id, contentType, fileName string) (*instance.Instance, error) {
	return a.withContent(id, func(gameDir string, in *instance.Instance) error {
		return content.Remove(gameDir, in, contentType, fileName)
	})
}

// AddFilesResult reports dropped files.
type AddFilesResult struct {
	Added      int      `json:"added"`
	Identified int      `json:"identified"`
	Errors     []string `json:"errors"`
}

// AddContentFiles copies dropped .jar/.zip files into an instance and tries to identify them.
func (a *App) AddContentFiles(id string, paths []string) (*AddFilesResult, error) {
	res := &AddFilesResult{Errors: []string{}}
	_, err := a.withContent(id, func(gameDir string, in *instance.Instance) error {
		added, errs := content.AddFiles(gameDir, in, paths)
		res.Added = len(added)
		res.Errors = append(res.Errors, errs...)
		if len(added) > 0 {
			n, err := content.Identify(a.ctx, gameDir, in, content.LiveIdentify(a.curseforge()))
			if err != nil {
				res.Errors = append(res.Errors, "identify: "+err.Error())
			}
			res.Identified = n
		}
		return nil
	})
	return res, err
}

// IdentifyContent looks up manual files on Modrinth and CurseForge.
func (a *App) IdentifyContent(id string) (int, error) {
	n := 0
	_, err := a.withContent(id, func(gameDir string, in *instance.Instance) error {
		var err error
		n, err = content.Identify(a.ctx, gameDir, in, content.LiveIdentify(a.curseforge()))
		return err
	})
	return n, err
}

// DetectSides works out which mods are client-only, server-only or both (once per mod).
func (a *App) DetectSides(id string) (*instance.Instance, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return nil, err
	}
	gameDir := a.instances.GameDir(id)
	api := content.LiveSides(a.curseforge())
	if content.DetectSides(a.ctx, gameDir, in, api) == 0 {
		return in, nil
	}
	found := map[string]string{}
	for _, c := range in.Content {
		if c.Side != "" {
			found[c.Type+"/"+c.FileName] = c.Side
		}
	}
	return a.instances.Update(id, func(x *instance.Instance) error {
		for i := range x.Content {
			if s, ok := found[x.Content[i].Type+"/"+x.Content[i].FileName]; ok && x.Content[i].Side == "" {
				x.Content[i].Side = s
			}
		}
		return nil
	})
}
