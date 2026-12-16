package main

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/gamelogs"
)

// ListLogs lists an instance's game logs and crash reports, newest first.
func (a *App) ListLogs(id string) []gamelogs.File {
	return gamelogs.List(a.instances.GameDir(id))
}

// ReadLog returns the text of one of the files ListLogs gave.
func (a *App) ReadLog(id, name string) (string, error) {
	return gamelogs.Read(a.instances.GameDir(id), name)
}

// OpenLogsFolder opens the instance's crash-reports folder when there is one, else logs/.
func (a *App) OpenLogsFolder(id string, crash bool) error {
	dir := filepath.Join(a.instances.GameDir(id), "logs")
	if crash {
		dir = filepath.Join(a.instances.GameDir(id), "crash-reports")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return openInExplorer(dir)
}

// ReadConsole returns the game's console output written after offset (see gamelogs.Chunk).
func (a *App) ReadConsole(id string, offset int64) (gamelogs.Chunk, error) {
	return gamelogs.ConsoleSince(a.instances.GameDir(id), offset)
}

// DiagnoseLog explains, in plain words, why the game crashed according to one log file.
func (a *App) DiagnoseLog(id, name string) ([]gamelogs.Finding, error) {
	text, err := gamelogs.Read(a.instances.GameDir(id), name)
	if err != nil {
		return nil, err
	}
	return gamelogs.Diagnose(text), nil
}

// crashReason looks at what a crashed game left behind (its console output and any crash
// report written since it started) and returns the likely reasons.
func crashReason(gameDir string, since time.Time) []gamelogs.Finding {
	var b strings.Builder
	for _, f := range gamelogs.List(gameDir) {
		if f.Kind == "crash" && f.Modified >= since.UnixMilli() && !strings.Contains(f.Name, "nexo-crash-") {
			if s, err := gamelogs.Read(gameDir, f.Name); err == nil {
				b.WriteString(s)
				b.WriteString("\n")
			}
		}
	}
	if s, err := gamelogs.Read(gameDir, gamelogs.ConsoleFile); err == nil {
		b.WriteString(s)
	}
	return gamelogs.Diagnose(b.String())
}
