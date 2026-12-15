package main

import (
	"errors"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// canLaunchDirect reports whether Nexo can start the game itself (needs a signed-in
// Microsoft account that owns Minecraft). Filled in by the Microsoft login milestone.
func (a *App) canLaunchDirect() bool { return false }

func (a *App) launchDirect(in *instance.Instance) (string, error) {
	return "", errors.New("direct launch is not available yet")
}
