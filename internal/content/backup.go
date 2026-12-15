package content

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// KeepBackups is how many content backups are kept per instance.
const KeepBackups = 5

const backupIndex = "nexo-content.json"

// BackupInfo describes one backup.
type BackupInfo struct {
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	Size    int64     `json:"size"`
}

// BackupDir is where an instance keeps its backups.
func BackupDir(instDir string) string { return filepath.Join(instDir, "backups") }

// Backup zips the mods, resource packs and shaders folders plus the content list.
// It is a local file for undoing updates; it is never shared.
func Backup(instDir, gameDir string, in *instance.Instance) (string, error) {
	dir := BackupDir(instDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := "content-" + time.Now().Format("20060102-150405") + ".zip"
	path := filepath.Join(dir, name)
	for i := 2; ; i++ { // two backups in the same second
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			break
		}
		path = filepath.Join(dir, strings.TrimSuffix(name, ".zip")+fmt.Sprintf("-%d.zip", i))
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(f)
	err = func() error {
		for _, ct := range types {
			folder := instance.Folder(ct)
			entries, err := os.ReadDir(filepath.Join(gameDir, folder))
			if err != nil {
				continue
			}
			for _, e := range entries {
				if e.IsDir() || !allowedExt(ct, e.Name()) {
					continue
				}
				w, err := zw.CreateHeader(&zip.FileHeader{Name: folder + "/" + e.Name(), Method: zip.Store})
				if err != nil {
					return err
				}
				src, err := os.Open(filepath.Join(gameDir, folder, e.Name()))
				if err != nil {
					return err
				}
				_, err = io.Copy(w, src)
				src.Close()
				if err != nil {
					return err
				}
			}
		}
		w, err := zw.Create(backupIndex)
		if err != nil {
			return err
		}
		return json.NewEncoder(w).Encode(in.Content)
	}()
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	prune(instDir)
	return path, nil
}

// ListBackups returns the backups, newest first.
func ListBackups(instDir string) []BackupInfo {
	out := []BackupInfo{}
	entries, _ := os.ReadDir(BackupDir(instDir))
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "content-") || !strings.HasSuffix(e.Name(), ".zip") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupInfo{Name: e.Name(), Created: info.ModTime(), Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out
}

// prune keeps only the newest KeepBackups backups.
func prune(instDir string) {
	all := ListBackups(instDir)
	for i := KeepBackups; i < len(all); i++ {
		os.Remove(filepath.Join(BackupDir(instDir), all[i].Name))
	}
}

// RestoreBackup puts back the content folders and list from a backup.
func RestoreBackup(instDir, gameDir, name string, in *instance.Instance) error {
	if strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".zip") {
		return fmt.Errorf("bad backup name %q", name)
	}
	zr, err := zip.OpenReader(filepath.Join(BackupDir(instDir), name))
	if err != nil {
		return err
	}
	defer zr.Close()
	var list []instance.Content
	for _, f := range zr.File {
		if f.Name == backupIndex {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			err = json.NewDecoder(rc).Decode(&list)
			rc.Close()
			if err != nil {
				return err
			}
		}
	}
	// Clear the current content files.
	for _, ct := range types {
		folder := filepath.Join(gameDir, instance.Folder(ct))
		entries, _ := os.ReadDir(folder)
		for _, e := range entries {
			if !e.IsDir() && allowedExt(ct, e.Name()) {
				if err := os.Remove(filepath.Join(folder, e.Name())); err != nil {
					return err
				}
			}
		}
	}
	for _, f := range zr.File {
		if f.Name == backupIndex || strings.HasSuffix(f.Name, "/") {
			continue
		}
		dir, file, ok := strings.Cut(f.Name, "/")
		if !ok || strings.ContainsAny(file, `/\`) || file == ".." || file == "" {
			continue
		}
		valid := false
		for _, ct := range types {
			if instance.Folder(ct) == dir {
				valid = true
			}
		}
		if !valid {
			continue
		}
		dest := filepath.Join(gameDir, dir, file)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(dest)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	if list != nil {
		in.Content = list
	}
	_, err = Sync(gameDir, in)
	return err
}
