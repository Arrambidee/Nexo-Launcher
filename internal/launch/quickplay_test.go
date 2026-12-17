package launch

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

const modernQuick = `{"id":"1.21.1","mainClass":"net.minecraft.client.main.Main",
  "arguments":{"game":["--version","${version_name}",
    {"rules":[{"action":"allow","features":{"is_quick_play_singleplayer":true}}],"value":["--quickPlaySingleplayer","${quickPlaySingleplayer}"]},
    {"rules":[{"action":"allow","features":{"is_quick_play_multiplayer":true}}],"value":["--quickPlayMultiplayer","${quickPlayMultiplayer}"]}],
  "jvm":["-cp","${classpath}"]}}`

func TestQuickPlayModern(t *testing.T) {
	o := opts(t, modernQuick)
	args, _ := Command(o)
	if strings.Contains(strings.Join(args, " "), "quickPlay") {
		t.Fatalf("quick play without asking: %v", args)
	}
	o.QuickPlay = QuickPlay{World: "My World"}
	args, err := Command(o)
	if err != nil {
		t.Fatal(err)
	}
	j := strings.Join(args, "|")
	if !strings.Contains(j, "--quickPlaySingleplayer|My World") || strings.Contains(j, "Multiplayer") {
		t.Fatalf("world: %v", args)
	}
	o = opts(t, modernQuick)
	o.QuickPlay = QuickPlay{Server: "play.example.net:25570"}
	args, _ = Command(o)
	if j := strings.Join(args, "|"); !strings.Contains(j, "--quickPlayMultiplayer|play.example.net:25570") || strings.Contains(j, "Singleplayer") {
		t.Fatalf("server: %v", args)
	}
}

func TestQuickPlayOld(t *testing.T) {
	old := `{"id":"1.16.5","mainClass":"net.minecraft.client.main.Main","arguments":{"game":["--version","${version_name}"],"jvm":["-cp","${classpath}"]}}`
	o := opts(t, old)
	o.QuickPlay = QuickPlay{Server: "mc.example.net"}
	args, err := Command(o)
	if err != nil {
		t.Fatal(err)
	}
	if j := strings.Join(args, "|"); !strings.HasSuffix(j, "--server|mc.example.net|--port|25565") {
		t.Fatalf("old server: %v", args)
	}
	o = opts(t, old)
	o.QuickPlay = QuickPlay{World: "w"}
	if _, err := Command(o); !errors.Is(err, ErrNoWorldJoin) {
		t.Fatalf("want ErrNoWorldJoin, got %v", err)
	}
}

func TestSplitServer(t *testing.T) {
	for in, want := range map[string]string{"a.net": "a.net:25565", "a.net:1234": "a.net:1234", "[::1]:99": "::1:99", " b.org ": "b.org:25565"} {
		h, p := SplitServer(in)
		if got := h + ":" + strconv.Itoa(p); got != want {
			t.Errorf("%q → %s, want %s", in, got, want)
		}
	}
}
