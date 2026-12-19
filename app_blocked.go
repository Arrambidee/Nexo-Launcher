package main

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// Files the author keeps to CurseForge's site: the user downloads them in the browser,
// and Nexo installs each one when it shows up in the Downloads folder with the right hash.

const (
	blockedEvery   = 2 * time.Second
	blockedGiveUp  = 30 * time.Minute // stop watching this long after the last request
	blockedEventID = "blocked"
)

type blockedItem struct {
	instanceID string
	m          content.Manual
}

var (
	blockedMu      sync.Mutex
	blockedPending = map[string]blockedItem{}
	blockedRunning bool
	blockedUntil   time.Time
)

// BlockedEvent tells the UI a watched file was installed (or could not be).
type BlockedEvent struct {
	InstanceID string `json:"instanceId"`
	FileName   string `json:"fileName"`
	Title      string `json:"title"`
	Error      string `json:"error,omitempty"`
}

// downloadsDir is the user's Downloads folder (wherever Windows says it is).
func downloadsDir() string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0); err == nil && p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

func blockedKey(instanceID, fileName string) string { return instanceID + "\x00" + fileName }

// WatchBlocked starts watching the Downloads folder for these files and installs each
// one into the instance when it appears. Returns how many files are watched.
func (a *App) WatchBlocked(instanceID string, items []content.Manual) int {
	if a.instances == nil || instanceID == "" {
		return 0
	}
	if _, err := a.instances.Get(instanceID); err != nil {
		return 0
	}
	blockedMu.Lock()
	defer blockedMu.Unlock()
	n := 0
	for _, m := range items {
		if !m.Watchable() {
			continue
		}
		blockedPending[blockedKey(instanceID, m.FileName)] = blockedItem{instanceID, m}
		n++
	}
	if n == 0 {
		return 0
	}
	blockedUntil = time.Now().Add(blockedGiveUp)
	if !blockedRunning {
		blockedRunning = true
		go a.watchBlocked()
	}
	return n
}

// StopWatchBlocked forgets every file still waiting.
func (a *App) StopWatchBlocked() {
	blockedMu.Lock()
	blockedPending = map[string]blockedItem{}
	blockedMu.Unlock()
}

// OpenDownloadsFolder opens the Downloads folder in Explorer.
func (a *App) OpenDownloadsFolder() error { return openInExplorer(downloadsDir()) }

func (a *App) watchBlocked() {
	t := time.NewTicker(blockedEvery)
	defer t.Stop()
	for range t.C {
		blockedMu.Lock()
		if len(blockedPending) == 0 || time.Now().After(blockedUntil) {
			blockedPending = map[string]blockedItem{}
			blockedRunning = false
			blockedMu.Unlock()
			return
		}
		items := make([]blockedItem, 0, len(blockedPending))
		for _, it := range blockedPending {
			items = append(items, it)
		}
		blockedMu.Unlock()

		dir := downloadsDir()
		for _, it := range items {
			src, ok := content.FindDownloaded(dir, it.m)
			if !ok {
				continue
			}
			ev := BlockedEvent{InstanceID: it.instanceID, FileName: it.m.FileName, Title: it.m.Title}
			gameDir := a.instances.GameDir(it.instanceID)
			_, err := a.instances.Update(it.instanceID, func(x *instance.Instance) error {
				return content.InstallDownloaded(gameDir, x, it.m, src)
			})
			if err != nil {
				ev.Error = err.Error()
			}
			blockedMu.Lock()
			delete(blockedPending, blockedKey(it.instanceID, it.m.FileName))
			blockedMu.Unlock()
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, blockedEventID, ev)
			}
		}
	}
}
