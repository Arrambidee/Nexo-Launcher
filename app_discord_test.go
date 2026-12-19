package main

import (
	"strings"
	"testing"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

func TestGameActivity(t *testing.T) {
	a := gameActivity(&instance.Instance{Name: "Survival", GameVersion: "1.21.1", Loader: "fabric"}, time.Unix(50, 0))
	if a.Details != "Minecraft 1.21.1 · Fabric" || a.State != "Survival" || a.Start != 50 {
		t.Fatalf("%+v", a)
	}
	v := gameActivity(&instance.Instance{Name: "X", GameVersion: "1.8.9", Loader: "vanilla"}, time.Now())
	if v.Details != "Minecraft 1.8.9" || v.State != "X " {
		t.Fatalf("%+v", v)
	}
	long := gameActivity(&instance.Instance{Name: strings.Repeat("a", 300), GameVersion: "1"}, time.Now())
	if n := len([]rune(long.State)); n != maxDiscordTx {
		t.Fatalf("len %d", n)
	}
}

func TestDiscordClientID(t *testing.T) {
	old := builtInDiscordClientID
	defer func() { builtInDiscordClientID = old }()
	builtInDiscordClientID = "built-in"
	if got := discordClientID(config.Config{}); got != "built-in" {
		t.Fatal(got)
	}
	if got := discordClientID(config.Config{DiscordClientID: " mine "}); got != "mine" {
		t.Fatal(got)
	}
}

func TestDropPlaying(t *testing.T) {
	l := []playingGame{{id: "a"}, {id: "b"}, {id: "a"}}
	got := dropPlaying(l, "a")
	if len(got) != 1 || got[0].id != "b" || len(l) != 3 {
		t.Fatalf("%v", got)
	}
}
