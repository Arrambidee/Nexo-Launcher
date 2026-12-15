package main

import (
	"errors"
	"os/exec"
	"sync"
)

// Games Nexo started itself (direct launch), by instance id, so the UI can show
// "Close" instead of "Play" and stop them.
var (
	runningMu sync.Mutex
	running   = map[string]*runningGame{}
)

type runningGame struct {
	cmd     *exec.Cmd
	stopped bool // closed from Nexo, so its exit is not an error
}

func trackGame(id string, cmd *exec.Cmd) {
	runningMu.Lock()
	running[id] = &runningGame{cmd: cmd}
	runningMu.Unlock()
}

// untrackGame forgets the game and reports whether Nexo closed it on purpose.
func untrackGame(id string) (stoppedByUser bool) {
	runningMu.Lock()
	defer runningMu.Unlock()
	g := running[id]
	delete(running, id)
	return g != nil && g.stopped
}

// RunningInstances lists the instances whose game Nexo is running right now.
func (a *App) RunningInstances() []string {
	runningMu.Lock()
	defer runningMu.Unlock()
	ids := make([]string, 0, len(running))
	for id := range running {
		ids = append(ids, id)
	}
	return ids
}

// StopInstance closes the game that Nexo started for this instance.
func (a *App) StopInstance(id string) error {
	runningMu.Lock()
	g := running[id]
	if g != nil {
		g.stopped = true
	}
	runningMu.Unlock()
	if g == nil || g.cmd.Process == nil {
		return errors.New("this instance is not running")
	}
	return g.cmd.Process.Kill()
}
