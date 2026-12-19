package main

import (
	"strings"
	"sync"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/discord"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/loader"
)

// builtInDiscordClientID works like builtInAzureClientID for the Discord app ID
// (not a secret): a build can set it with -ldflags "-X main.builtInDiscordClientID=...".
var builtInDiscordClientID string

// discordClientID is the ID from Settings, else the build's (if any).
func discordClientID(c config.Config) string {
	if id := strings.TrimSpace(c.DiscordClientID); id != "" {
		return id
	}
	return builtInDiscordClientID
}

const (
	nexoRepoURL  = "https://github.com/Arrambidee/Nexo-Launcher"
	nexoLogoURL  = "https://raw.githubusercontent.com/Arrambidee/Nexo-Launcher/main/assets/logo.png"
	maxDiscordTx = 128 // Discord rejects longer details/state
)

var loaderNames = map[string]string{
	loader.Fabric: "Fabric", loader.Quilt: "Quilt", loader.Forge: "Forge", loader.NeoForge: "NeoForge",
}

func clip(s string) string {
	r := []rune(s)
	if len(r) > maxDiscordTx {
		return string(r[:maxDiscordTx-1]) + "…"
	}
	if len(r) == 1 {
		return s + " " // Discord wants at least 2 characters
	}
	return s
}

// gameActivity is what Discord shows while an instance is being played.
func gameActivity(in *instance.Instance, started time.Time) *discord.Activity {
	details := "Minecraft " + in.GameVersion
	if l, ok := loaderNames[in.Loader]; ok {
		details += " · " + l
	}
	return &discord.Activity{
		Details:    clip(details),
		State:      clip(in.Name),
		Start:      started.Unix(),
		LargeImage: nexoLogoURL,
		LargeText:  "Nexo Launcher",
		ButtonText: "Nexo Launcher",
		ButtonURL:  nexoRepoURL,
	}
}

// Games being played, newest last, so closing one shows the one still open.
var (
	presence  = discord.NewPresence()
	playingMu sync.Mutex
	playing   []playingGame
)

type playingGame struct {
	id  string
	act *discord.Activity
}

// discordStarted shows the instance as "Playing" on Discord.
func (a *App) discordStarted(in *instance.Instance, started time.Time) {
	playingMu.Lock()
	playing = append(dropPlaying(playing, in.ID), playingGame{in.ID, gameActivity(in, started)})
	playingMu.Unlock()
	go a.refreshDiscord()
}

// discordClosed shows the next open game, or clears the status.
func (a *App) discordClosed(id string) {
	playingMu.Lock()
	playing = dropPlaying(playing, id)
	playingMu.Unlock()
	go a.refreshDiscord()
}

func dropPlaying(list []playingGame, id string) []playingGame {
	out := list[:0:0]
	for _, g := range list {
		if g.id != id {
			out = append(out, g)
		}
	}
	return out
}

// refreshDiscord sends the current status. Discord being closed is fine: nothing happens.
func (a *App) refreshDiscord() {
	cfg := a.cfg.Get()
	playingMu.Lock()
	var act *discord.Activity
	if n := len(playing); n > 0 && !cfg.HideDiscordActivity {
		act = playing[n-1].act
	}
	playingMu.Unlock()
	_ = presence.Set(discordClientID(cfg), act)
}

// DiscordAvailable reports whether this build or Settings has a Discord app ID.
func (a *App) DiscordAvailable() bool { return discordClientID(a.cfg.Get()) != "" }
