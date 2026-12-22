package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/game"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modpack"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

// ManualEvent tells the UI which files the user has to download by hand.
type ManualEvent struct {
	InstanceID string           `json:"instanceId"`
	Title      string           `json:"title"`
	Items      []content.Manual `json:"items"`
}

// PickPackFile asks for a .mrpack / CurseForge .zip.
func (a *App) PickPackFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: a.tr("Import a modpack", "Importar un modpack"),
		Filters: []runtime.FileFilter{
			{DisplayName: "Modpacks (*.mrpack, *.zip)", Pattern: "*.mrpack;*.zip"},
		},
	})
}

// PickPackFolder asks for an instance folder to import.
func (a *App) PickPackFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: a.tr("Choose the folder to import", "Elige la carpeta que quieres importar")})
}

// PreviewPack reads a pack file or folder without installing it.
func (a *App) PreviewPack(path string) (*modpack.Pack, error) {
	if st, err := os.Stat(path); err == nil && st.IsDir() {
		return modpack.FolderInfo(path)
	}
	return modpack.Read(path)
}

func (a *App) packImporter(progress game.Progress) *modpack.Importer {
	cf := a.curseforge()
	im := &modpack.Importer{Identify: content.LiveIdentify(cf), Progress: progress}
	if cf != nil {
		im.CF = cf
	}
	im.External = func(ctx context.Context, inst *instance.Instance, e modpack.External) (content.Result, error) {
		ins := &content.Installer{MR: content.LiveModrinth, Inst: inst, GameDir: a.instances.GameDir(inst.ID)}
		if cf != nil {
			ins.CF = cf
		}
		switch e.Source {
		case instance.SourceModrinth:
			return ins.InstallModrinth(ctx, e.ProjectID, e.VersionID)
		case instance.SourceCurseForge:
			if cf == nil {
				return content.Result{}, curseforge.ErrNoKey
			}
			mod, err1 := strconv.Atoi(e.ProjectID)
			file, _ := strconv.Atoi(e.VersionID)
			if err1 != nil {
				return content.Result{}, fmt.Errorf("bad CurseForge id %q", e.ProjectID)
			}
			return ins.InstallCurseForge(ctx, mod, file)
		}
		return content.Result{}, fmt.Errorf("unknown source %q", e.Source)
	}
	return im
}

// ImportPack creates an instance from a pack file or folder and installs it in the background.
func (a *App) ImportPack(path, name string) (*instance.Instance, error) {
	return a.importPack(path, name, nil)
}

func (a *App) importPack(path, name string, info *instance.PackInfo) (*instance.Instance, error) {
	p, err := a.PreviewPack(path)
	if err != nil {
		return nil, err
	}
	if p.Format == modpack.FormatCurseForge && p.ModCount > 0 && a.curseforge() == nil {
		return nil, errors.New("this is a CurseForge pack: add your CurseForge API key in Settings to install it")
	}
	if strings.TrimSpace(name) == "" {
		name = p.Name
	}
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	in, err := a.instances.Create(name, p.GameVersion, p.Loader, p.LoaderVersion)
	if err != nil {
		return nil, err
	}
	if info == nil {
		info = &instance.PackInfo{Source: p.Format, Name: p.Name, Version: p.Version}
	}
	gameDir := a.instances.GameDir(in.ID)
	_, err = a.runJob(in.ID, "Installing "+name, func(ctx context.Context, progress game.Progress) error {
		var manual []content.Manual
		if p.Format == modpack.FormatFolder {
			if err := modpack.CopyFolder(path, gameDir, func(d, t int) { progress("pack.copy", d, t) }); err != nil {
				return err
			}
			if _, err := a.instances.Update(in.ID, func(x *instance.Instance) error {
				x.Pack = info
				if _, err := content.Sync(gameDir, x); err != nil {
					return err
				}
				_, _ = content.Identify(ctx, gameDir, x, content.LiveIdentify(a.curseforge()))
				return nil
			}); err != nil {
				return err
			}
		} else {
			cur, err := a.instances.Get(in.ID)
			if err != nil {
				return err
			}
			res, ierr := a.packImporter(progress).Install(ctx, path, p, gameDir, cur)
			// Save what got installed even when a later step failed.
			if _, err := a.instances.Update(in.ID, func(x *instance.Instance) error {
				x.Content, x.Pack = cur.Content, info
				return nil
			}); err != nil {
				return err
			}
			if ierr != nil {
				return ierr
			}
			manual = res.Manual
		}
		if _, err := a.instancesGetAndPrepare(ctx, in.ID, progress); err != nil {
			return err
		}
		if len(manual) > 0 && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "manual", ManualEvent{InstanceID: in.ID, Title: name, Items: manual})
		}
		return nil
	})
	return in, err
}

// instancesGetAndPrepare runs game.Prepare for an instance and records the result.
func (a *App) instancesGetAndPrepare(ctx context.Context, id string, progress game.Progress) (*game.Prepared, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return nil, err
	}
	p, err := game.Prepare(ctx, a.gameEnv(), in, progress)
	if err != nil {
		return nil, err
	}
	_, err = a.instances.Update(id, func(x *instance.Instance) error {
		x.VersionID, x.LoaderVersion, x.JavaComponent, x.Ready = p.VersionID, p.LoaderVersion, p.JavaComponent, true
		return nil
	})
	return p, err
}

// PackRequest installs a modpack found in Browse.
type PackRequest struct {
	Source    string `json:"source"`
	ProjectID string `json:"projectId"`
	VersionID string `json:"versionId"` // optional: newest when empty
	Title     string `json:"title"`
}

// InstallModpack downloads a modpack from Modrinth or CurseForge and imports it.
func (a *App) InstallModpack(req PackRequest) (*instance.Instance, error) {
	ctx := a.ctx
	dir := filepath.Join(a.cfg.CacheDir(), "packs")
	var url, file, sha1 string
	info := &instance.PackInfo{Source: req.Source, ProjectID: req.ProjectID, Name: req.Title}
	switch req.Source {
	case instance.SourceModrinth:
		var v *modrinth.Version
		if req.VersionID != "" {
			x, err := modrinth.GetVersion(ctx, req.VersionID)
			if err != nil {
				return nil, err
			}
			v = x
		} else {
			vs, err := modrinth.GetVersions(ctx, req.ProjectID, "", "")
			if err != nil {
				return nil, err
			}
			for i := range vs {
				if vs[i].VersionType == "release" {
					v = &vs[i]
					break
				}
			}
			if v == nil && len(vs) > 0 {
				v = &vs[0]
			}
		}
		if v == nil {
			return nil, errors.New("this modpack has no versions")
		}
		f, ok := v.PrimaryFile()
		if !ok {
			return nil, errors.New("this modpack version has no file")
		}
		url, file, sha1 = f.URL, f.Filename, f.Hashes["sha1"]
		info.VersionID, info.Version = v.ID, v.VersionNumber
	case instance.SourceCurseForge:
		cf := a.curseforge()
		if cf == nil {
			return nil, curseforge.ErrNoKey
		}
		modID, err := strconv.Atoi(req.ProjectID)
		if err != nil {
			return nil, fmt.Errorf("bad CurseForge id %q", req.ProjectID)
		}
		mod, err := cf.GetMod(ctx, modID)
		if err != nil {
			return nil, err
		}
		files, err := cf.GetFiles(ctx, modID, "", "")
		if err != nil {
			return nil, err
		}
		f, ok := curseforge.PickLatest(files, "", "")
		if !ok {
			return nil, errors.New("this modpack has no files")
		}
		// Rule: respect the author's distribution setting.
		if !mod.DistributionAllowed() || !f.Downloadable() {
			a.OpenURL(mod.PageURL())
			return nil, errors.New("the author does not allow downloads from other apps: download the pack from its page, then use Import")
		}
		url, file, sha1 = f.DownloadURL, f.FileName, f.SHA1()
		info.VersionID, info.Version = strconv.Itoa(f.ID), f.DisplayName
	default:
		return nil, fmt.Errorf("unknown source %q", req.Source)
	}
	if strings.ContainsAny(file, `/\`) || file == "" {
		return nil, fmt.Errorf("bad pack file name %q", file)
	}
	dest := filepath.Join(dir, file)
	if err := download.File(ctx, download.Job{URL: url, Dest: dest, SHA1: sha1}); err != nil {
		return nil, err
	}
	return a.importPack(dest, req.Title, info)
}

// ExportInstance writes the instance as a pack: format is mrpack, curseforge or folder.
// It returns nil (and no error) when the user cancels the dialog.
func (a *App) ExportInstance(id, format string) (*modpack.ExportResult, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return nil, err
	}
	gameDir := a.instances.GameDir(id)
	if _, err := content.Sync(gameDir, in); err != nil {
		return nil, err
	}
	base := instance.Slug(in.Name)
	opt := modpack.ExportOptions{Name: in.Name, Author: "", ModrinthVersion: modrinth.GetVersion}
	switch format {
	case modpack.FormatModrinth, modpack.FormatCurseForge:
		ext, label := ".mrpack", a.tr("Modrinth modpack", "Modpack de Modrinth")+" (*.mrpack)"
		if format == modpack.FormatCurseForge {
			ext, label = ".zip", a.tr("CurseForge modpack", "Modpack de CurseForge")+" (*.zip)"
		}
		dest, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
			Title: a.tr("Export ", "Exportar ") + in.Name, DefaultFilename: base + ext,
			Filters: []runtime.FileFilter{{DisplayName: label, Pattern: "*" + ext}},
		})
		if err != nil || dest == "" {
			return nil, err
		}
		if !strings.HasSuffix(strings.ToLower(dest), ext) {
			dest += ext
		}
		if format == modpack.FormatModrinth {
			return modpack.ExportMrpack(a.ctx, in, gameDir, dest, opt)
		}
		return modpack.ExportCurseForge(in, gameDir, dest, opt)
	case modpack.FormatFolder:
		dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: a.tr("Choose where to save the backup", "Elige dónde guardar el respaldo"), CanCreateDirectories: true})
		if err != nil || dir == "" {
			return nil, err
		}
		if !a.busy.try(id) {
			return nil, ErrBusy
		}
		defer a.busy.done(id)
		return modpack.ExportFolder(in, gameDir, dir, nil)
	}
	return nil, fmt.Errorf("unknown export format %q", format)
}

// RevealFile opens Explorer with a file selected.
func (a *App) RevealFile(path string) error {
	return openInExplorer("/select," + path)
}

// ShareResult is a Nexo share code for an instance.
type ShareResult struct {
	Code    string   `json:"code"`
	Count   int      `json:"count"`
	Skipped []string `json:"skipped"` // added by hand: can't go in a code
}

// ShareCode makes a Nexo share code for an instance: its mods as Modrinth/CurseForge
// references in one line of text, nothing uploaded.
func (a *App) ShareCode(id string) (*ShareResult, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return nil, err
	}
	s, skipped := modpack.ShareFromInstance(in)
	code, err := modpack.EncodeShare(s)
	if err != nil {
		return nil, err
	}
	return &ShareResult{Code: code, Count: len(s.Items), Skipped: skipped}, nil
}

// CodePreview is a pasted code turned into a pack file ready for ImportPack.
type CodePreview struct {
	Kind string        `json:"kind"` // nexo or curseforge
	Path string        `json:"path"`
	Pack *modpack.Pack `json:"pack"`
}

// PreviewCode reads a Nexo share code or a CurseForge app profile code. For a CurseForge
// code it downloads the shared profile (a normal CurseForge pack) from CurseForge.
func (a *App) PreviewCode(code string) (*CodePreview, error) {
	dir := filepath.Join(os.TempDir(), "nexo-share")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var kind, path string
	switch {
	case modpack.IsNexoCode(code):
		s, err := modpack.DecodeShare(code)
		if err != nil {
			return nil, err
		}
		kind, path = "nexo", filepath.Join(dir, fmt.Sprintf("code-%d.mrpack", time.Now().UnixNano()))
		if err := modpack.WriteSharePack(s, path); err != nil {
			return nil, err
		}
	case modpack.LooksLikeCFCode(code):
		ctx, cancel := context.WithTimeout(a.ctx, 3*time.Minute)
		defer cancel()
		link, err := modpack.ResolveCFCode(ctx, code)
		if err != nil {
			return nil, err
		}
		kind, path = "curseforge", filepath.Join(dir, fmt.Sprintf("code-%d.zip", time.Now().UnixNano()))
		if err := modpack.DownloadCFShare(ctx, link, path); err != nil {
			return nil, err
		}
	default:
		return nil, modpack.ErrBadShareCode
	}
	p, err := modpack.Read(path)
	if err != nil {
		return nil, err
	}
	return &CodePreview{Kind: kind, Path: path, Pack: p}, nil
}
