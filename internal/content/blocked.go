package content

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// BlockedReason is shown for files the author keeps to CurseForge's own site.
const BlockedReason = "the author only allows downloads from CurseForge: download it there and Nexo installs it from your Downloads folder"

// BlockedCurseForge describes a CurseForge file Nexo may not download itself, with
// everything needed to spot it in the Downloads folder and record it with credit.
func BlockedCurseForge(m *curseforge.Mod, f curseforge.File, entry instance.Content) Manual {
	page := m.PageURL()
	mm := Manual{Title: m.Name, URL: page, Reason: BlockedReason}
	if safeName(f.FileName) != nil {
		return mm
	}
	mm.FileName, mm.SHA1, mm.Size = f.FileName, strings.ToLower(f.SHA1()), f.FileLength
	if strings.HasPrefix(page, "https://www.curseforge.com/") {
		mm.DownloadPage = strings.TrimRight(page, "/") + "/download/" + strconv.Itoa(f.ID)
	} else {
		mm.DownloadPage = page
	}
	e := entry
	e.FileName, e.Enabled = f.FileName, true
	if e.SHA1 == "" {
		e.SHA1 = mm.SHA1
	}
	if e.Size == 0 {
		e.Size = f.FileLength
	}
	mm.Entry = &e
	return mm
}

// Watchable reports whether Nexo can install m by itself once it is downloaded.
func (m Manual) Watchable() bool { return m.FileName != "" && m.Entry != nil }

// "name (1).jar", "name (12).jar": what browsers call a second copy.
var copySuffix = regexp.MustCompile(`^(.*) \(\d{1,3}\)$`)

func sameFileName(have, want string) bool {
	if strings.EqualFold(have, want) {
		return true
	}
	ext := filepath.Ext(have)
	if !strings.EqualFold(ext, filepath.Ext(want)) {
		return false
	}
	if m := copySuffix.FindStringSubmatch(strings.TrimSuffix(have, ext)); m != nil {
		return strings.EqualFold(m[1]+ext, want)
	}
	return false
}

// FindDownloaded looks in dir (the Downloads folder) for the file m describes. A file
// counts only if its SHA-1 matches (or, when CurseForge gave none, its name and size).
func FindDownloaded(dir string, m Manual) (string, bool) {
	if !m.Watchable() {
		return "", false
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || (m.Size > 0 && info.Size() != m.Size) {
			continue
		}
		byName := sameFileName(e.Name(), m.FileName)
		if !byName && (m.SHA1 == "" || m.Size == 0) {
			continue // without a hash, only trust the exact name and size
		}
		p := filepath.Join(dir, e.Name())
		if m.SHA1 == "" {
			return p, true
		}
		if sum, err := download.FileSHA1(p); err == nil && strings.EqualFold(sum, m.SHA1) {
			return p, true
		}
	}
	return "", false
}

// InstallDownloaded copies the found file into the instance and records it. For an
// update it removes the older file of the same project first.
func InstallDownloaded(gameDir string, in *instance.Instance, m Manual, src string) error {
	if !m.Watchable() {
		return errors.New("nothing to install")
	}
	if err := safeName(m.FileName); err != nil {
		return err
	}
	e := *m.Entry
	folder := filepath.Join(gameDir, instance.Folder(e.Type))
	dest := filepath.Join(folder, m.FileName)
	if m.Replaces != "" && m.Replaces != m.FileName && safeName(m.Replaces) == nil {
		if i := in.FindFile(e.Type, m.Replaces); i >= 0 {
			e.Enabled = in.Content[i].Enabled
			in.Content = append(in.Content[:i], in.Content[i+1:]...)
		}
		_ = os.Remove(filepath.Join(folder, m.Replaces))
		_ = os.Remove(filepath.Join(folder, m.Replaces+instance.DisabledSuffix))
	}
	if !e.Enabled {
		dest += instance.DisabledSuffix
	}
	if _, err := os.Stat(dest); err != nil {
		if err := copyFile(src, dest); err != nil {
			return fmt.Errorf("%s: %w", m.Title, err)
		}
	}
	if i := in.FindFile(e.Type, m.FileName); i >= 0 {
		in.Content[i] = e
	} else {
		in.Content = append(in.Content, e)
	}
	return nil
}
