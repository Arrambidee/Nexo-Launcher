package launch

import (
	"errors"
	"net"
	"strconv"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// QuickPlay makes the game skip the title screen. Set one of the two.
type QuickPlay struct {
	World  string // folder name inside saves/
	Server string // host or host:port
}

// ErrNoWorldJoin means this Minecraft version can't open a world from the launcher (1.20+ only).
var ErrNoWorldJoin = errors.New("opening a world straight from the launcher needs Minecraft 1.20 or newer")

// Feature names Mojang uses in version files (1.20+).
const (
	featureSingleplayer = "is_quick_play_singleplayer"
	featureMultiplayer  = "is_quick_play_multiplayer"
)

// hasFeature reports whether the version's game arguments know a quick play feature.
func hasFeature(v *minecraft.Version, name string) bool {
	if v.Arguments == nil {
		return false
	}
	for _, a := range v.Arguments.Game {
		for _, r := range a.Rules {
			if _, ok := r.Features[name]; ok {
				return true
			}
		}
	}
	return false
}

// SupportsWorldJoin reports whether a world can be opened straight from the launcher.
func SupportsWorldJoin(v *minecraft.Version) bool { return hasFeature(v, featureSingleplayer) }

// quickPlay turns the features on (1.20+) or returns the old --server/--port arguments.
// It mutates o.Env.Features, which Command already made non-nil.
func quickPlay(o Options) ([]string, error) {
	q := o.QuickPlay
	switch {
	case q.World != "":
		if !SupportsWorldJoin(o.Version) {
			return nil, ErrNoWorldJoin
		}
		o.Env.Features[featureSingleplayer] = true
	case q.Server != "":
		if hasFeature(o.Version, featureMultiplayer) {
			o.Env.Features[featureMultiplayer] = true
			return nil, nil
		}
		host, port := SplitServer(q.Server)
		return []string{"--server", host, "--port", strconv.Itoa(port)}, nil
	}
	return nil, nil
}

// SplitServer reads "host", "host:port" or "[v6]:port"; the port defaults to 25565.
func SplitServer(s string) (string, int) {
	s = strings.TrimSpace(s)
	if h, p, err := net.SplitHostPort(s); err == nil {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
			return h, n
		}
		return h, 25565
	}
	return strings.Trim(s, "[]"), 25565
}
