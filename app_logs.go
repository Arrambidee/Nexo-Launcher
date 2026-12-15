package main

import (
	"os"
	"path/filepath"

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
