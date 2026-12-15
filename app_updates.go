package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/game"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// CheckUpdates lists newer files for an instance, including notices from the other platform.
func (a *App) CheckUpdates(id string) ([]content.Update, error) {
	in, err := a.SyncInstance(id)
	if err != nil {
		return nil, err
	}
	return content.CheckUpdates(a.ctx, a.instances.GameDir(id), in, content.LiveUpdateAPI(a.curseforge()), true)
}

// ApplyUpdates backs up the content folders, then installs the chosen updates in the background.
func (a *App) ApplyUpdates(id string, ups []content.Update) (string, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return "", err
	}
	if len(ups) == 0 {
		return "", nil
	}
	return a.runJob(id, "Updating "+in.Name, func(ctx context.Context, progress game.Progress) error {
		progress("backup", 0, 1)
		cur, err := a.instances.Get(id)
		if err != nil {
			return err
		}
		gameDir := a.instances.GameDir(id)
		if _, err := content.Backup(a.instances.Dir(id), gameDir, cur); err != nil {
			return fmt.Errorf("backup failed, nothing was changed: %w", err)
		}
		var res content.ApplyResult
		for i, u := range ups {
			progress("mods", i, len(ups))
			r := content.ApplyUpdates(ctx, gameDir, cur, []content.Update{u}, content.LiveUpdateAPI(a.curseforge()))
			res.Updated = append(res.Updated, r.Updated...)
			res.Manual = append(res.Manual, r.Manual...)
			res.Failed = append(res.Failed, r.Failed...)
		}
		progress("mods", len(ups), len(ups))
		if _, err := a.instances.Update(id, func(x *instance.Instance) error {
			x.Content = cur.Content
			return nil
		}); err != nil {
			return err
		}
		if len(res.Manual) > 0 && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "manual", ManualEvent{InstanceID: id, Title: cur.Name, Items: res.Manual})
		}
		if len(res.Failed) > 0 {
			return fmt.Errorf("%d updated, %d failed: %s", len(res.Updated), len(res.Failed), strings.Join(res.Failed, "; "))
		}
		return nil
	})
}

// ListBackups lists the content backups of an instance (newest first).
func (a *App) ListBackups(id string) []content.BackupInfo {
	return content.ListBackups(a.instances.Dir(id))
}

// RestoreBackup puts back the mods/resource packs/shaders from a backup.
func (a *App) RestoreBackup(id, name string) (*instance.Instance, error) {
	if !a.busy.try(id) {
		return nil, ErrBusy
	}
	defer a.busy.done(id)
	return a.instances.Update(id, func(in *instance.Instance) error {
		return content.RestoreBackup(a.instances.Dir(id), a.instances.GameDir(id), name, in)
	})
}
