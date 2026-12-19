package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Arrambidee/nexo-launcher/internal/auth"
	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/Arrambidee/nexo-launcher/internal/game"
	"github.com/Arrambidee/nexo-launcher/internal/gamelogs"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/launch"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// Direct launch needs a Microsoft account that owns the game. Until Mojang approves
// Nexo's Azure app, Microsoft sign-in stops at the Minecraft step, so bridge mode stays
// the default. DevOfflineLaunch (hidden, config file only) is for testing this code path.

var (
	accountMu   sync.Mutex
	loginCancel context.CancelFunc
)

func (a *App) accountStore() auth.Store {
	return auth.Store{Path: filepath.Join(a.cfg.Dir(), "account.dat")}
}

// AccountInfo is what the UI shows about the signed-in player (never tokens).
type AccountInfo struct {
	SignedIn    bool        `json:"signedIn"`
	Name        string      `json:"name"`
	UUID        string      `json:"uuid"`
	Skins       []auth.Skin `json:"skins"`
	Capes       []auth.Cape `json:"capes"`
	HasClientID bool        `json:"hasClientId"`
	Direct      bool        `json:"direct"` // direct launch is selected in Settings
	Error       string      `json:"error,omitempty"`
}

func infoFrom(s *auth.Session, cfg config.Config) *AccountInfo {
	info := &AccountInfo{HasClientID: azureClientID(cfg) != "", Direct: cfg.LaunchMode == config.LaunchDirect,
		Skins: []auth.Skin{}, Capes: []auth.Cape{}}
	if s != nil {
		info.SignedIn, info.Name, info.UUID = true, s.Profile.Name, s.Profile.ID
		if s.Profile.Skins != nil {
			info.Skins = s.Profile.Skins
		}
		if s.Profile.Capes != nil {
			info.Capes = s.Profile.Capes
		}
	}
	return info
}

// GetAccount returns the signed-in account, if any.
func (a *App) GetAccount() *AccountInfo {
	s, err := a.accountStore().Load()
	info := infoFrom(s, a.cfg.Get())
	if err != nil {
		info.Error = err.Error()
	}
	return info
}

// LoginEvent reports the end of a sign-in ("login" event).
type LoginEvent struct {
	State string `json:"state"` // done, error
	Error string `json:"error,omitempty"`
	Name  string `json:"name,omitempty"`
}

// StartLogin begins the Microsoft device-code sign-in and opens the Microsoft page.
func (a *App) StartLogin() (*auth.DeviceCode, error) {
	clientID := azureClientID(a.cfg.Get())
	dc, err := auth.StartDeviceCode(a.ctx, clientID)
	if err != nil {
		return nil, err
	}
	accountMu.Lock()
	if loginCancel != nil {
		loginCancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	loginCancel = cancel
	accountMu.Unlock()
	go func() {
		defer cancel()
		ev := LoginEvent{State: "done"}
		ms, err := auth.PollDeviceCode(ctx, clientID, dc)
		var s *auth.Session
		if err == nil {
			s, err = auth.Minecraft(ctx, ms)
		}
		if err == nil {
			// Signing in adds an account: the one in use is kept for the switcher.
			if cur, _ := a.accountStore().Load(); cur != nil && cur.Profile.ID != s.Profile.ID {
				_ = a.stashActive()
			}
			_ = os.Remove(a.savedStore(s.Profile.ID).Path)
			err = a.accountStore().Save(s)
		}
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			ev = LoginEvent{State: "error", Error: err.Error()}
		} else {
			ev.Name = s.Profile.Name
		}
		runtime.EventsEmit(a.ctx, "login", ev)
	}()
	runtime.BrowserOpenURL(a.ctx, dc.VerificationURI)
	return dc, nil
}

// CancelLogin stops waiting for a sign-in.
func (a *App) CancelLogin() {
	accountMu.Lock()
	defer accountMu.Unlock()
	if loginCancel != nil {
		loginCancel()
		loginCancel = nil
	}
}

// Logout forgets the account in use on this PC (another saved account takes its place).
func (a *App) Logout() error {
	cur, _ := a.accountStore().Load()
	if cur == nil {
		return a.accountStore().Clear()
	}
	return a.RemoveAccount(cur.Profile.ID)
}

// session returns a usable session, refreshing the tokens when they are old.
func (a *App) session(ctx context.Context) (*auth.Session, error) {
	st := a.accountStore()
	s, err := st.Load()
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, errors.New("sign in with your Microsoft account first (Account page)")
	}
	if s.Valid() {
		return s, nil
	}
	ms, err := auth.Refresh(ctx, azureClientID(a.cfg.Get()), s.RefreshToken)
	if err != nil {
		return nil, errors.New("your sign-in expired: sign in again on the Account page")
	}
	fresh, err := auth.Minecraft(ctx, ms)
	if err != nil {
		return nil, err
	}
	if err := st.Save(fresh); err != nil {
		return nil, err
	}
	return fresh, nil
}

func (a *App) saveProfile(s *auth.Session, p *auth.Profile) (*AccountInfo, error) {
	if p.ID != "" {
		s.Profile = *p
	}
	if err := a.accountStore().Save(s); err != nil {
		return nil, err
	}
	return infoFrom(s, a.cfg.Get()), nil
}

// RefreshProfile reloads skins and capes from Minecraft services.
func (a *App) RefreshProfile() (*AccountInfo, error) {
	s, err := a.session(a.ctx)
	if err != nil {
		return nil, err
	}
	p, err := auth.GetProfile(a.ctx, s.MinecraftToken)
	if err != nil {
		return nil, err
	}
	return a.saveProfile(s, p)
}

// PickSkinFile asks for a skin PNG.
func (a *App) PickSkinFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a skin",
		Filters: []runtime.FileFilter{{DisplayName: "Skin (*.png)", Pattern: "*.png"}},
	})
}

// UploadSkin sets a new skin. variant is classic or slim.
func (a *App) UploadSkin(path, variant string) (*AccountInfo, error) {
	s, err := a.session(a.ctx)
	if err != nil {
		return nil, err
	}
	p, err := auth.UploadSkin(a.ctx, s.MinecraftToken, path, variant)
	if err != nil {
		return nil, err
	}
	return a.saveProfile(s, p)
}

// ResetSkin goes back to the default skin.
func (a *App) ResetSkin() (*AccountInfo, error) {
	s, err := a.session(a.ctx)
	if err != nil {
		return nil, err
	}
	p, err := auth.ResetSkin(a.ctx, s.MinecraftToken)
	if err != nil {
		return nil, err
	}
	return a.saveProfile(s, p)
}

// SetCape shows one of the player's capes ("" hides it).
func (a *App) SetCape(capeID string) (*AccountInfo, error) {
	s, err := a.session(a.ctx)
	if err != nil {
		return nil, err
	}
	p, err := auth.SetCape(a.ctx, s.MinecraftToken, capeID)
	if err != nil {
		return nil, err
	}
	return a.saveProfile(s, p)
}

// canLaunchDirect reports whether Nexo can start the game itself.
func (a *App) canLaunchDirect() bool {
	if a.cfg.Get().DevOfflineLaunch {
		return true
	}
	s, err := a.accountStore().Load()
	return err == nil && s != nil
}

// launchDirect prepares everything and starts the game with Nexo's own Java.
func (a *App) launchDirect(in *instance.Instance, qp launch.QuickPlay) (string, error) {
	return a.runJob(in.ID, "Starting "+in.Name, func(ctx context.Context, progress game.Progress) error {
		var player launch.Player
		if s, err := a.session(ctx); err == nil {
			player = launch.Player{Name: s.Profile.Name, UUID: s.Profile.ID, AccessToken: s.MinecraftToken, XUID: s.XUID, UserType: "msa"}
		} else if a.cfg.Get().DevOfflineLaunch {
			player = launch.OfflinePlayer("NexoDev") // hidden developer/test option only
		} else {
			return err
		}
		if !in.Ready || in.VersionID == "" {
			p, err := game.Prepare(ctx, a.gameEnv(), in, progress)
			if err != nil {
				return err
			}
			in.VersionID, in.JavaComponent = p.VersionID, p.JavaComponent
			if _, err := a.instances.Update(in.ID, func(x *instance.Instance) error {
				x.VersionID, x.LoaderVersion, x.JavaComponent, x.Ready = p.VersionID, p.LoaderVersion, p.JavaComponent, true
				return nil
			}); err != nil {
				return err
			}
		}
		progress("metadata", 0, 0)
		m, err := a.manifests.Get(ctx)
		if err != nil {
			return err
		}
		cache := a.cacheDir()
		v, err := cache.Resolve(ctx, m, in.VersionID)
		if err != nil {
			return err
		}
		env := minecraft.CurrentEnv()
		if err := cache.InstallClient(ctx, v, env, minecraft.Progress(progress)); err != nil {
			return err
		}
		idx, err := cache.InstallAssets(ctx, v, minecraft.Progress(progress))
		if err != nil {
			return err
		}
		progress("java", 0, 0)
		jm := a.javaMgr()
		if _, err := jm.Ensure(ctx, v.JavaComponent(), func(d, t int) { progress("java", d, t) }); err != nil {
			return err
		}
		mem := in.MemoryMB
		if mem <= 0 {
			mem = a.cfg.Get().MemoryMB
		}
		o := launch.Options{
			Cache: cache, Version: v, GameDir: a.instances.GameDir(in.ID),
			NativesDir: filepath.Join(a.instances.Dir(in.ID), "natives"), Java: jm.Javaw(v.JavaComponent()),
			MemoryMB: mem, Player: player, Env: env, AssetsIndex: idx, QuickPlay: qp,
		}
		progress("launch", 0, 0)
		if err := launch.ExtractNatives(o); err != nil {
			return err
		}
		if err := launch.PrepareLegacyAssets(o); err != nil {
			return err
		}
		args, err := launch.Command(o)
		if err != nil {
			return err
		}
		started := time.Now()
		cmd, err := launch.Start(o, args, func(err error) {
			ev := GameEvent{InstanceID: in.ID, Name: in.Name, State: "closed"}
			a.discordClosed(in.ID)
			if stopped := untrackGame(in.ID); err != nil && !stopped {
				// Keep the console output: nexo-launch.log is rewritten on the next start.
				ev.Error = "the game closed with an error: open the instance's Console tab to see why"
				fs := crashReason(o.GameDir, started)
				if len(fs) > 0 {
					ev.Reason = fs[0].Title
					ev.ReasonKey = fs[0].Key
					if ev.ReasonKey == "" {
						ev.ReasonKey = fs[0].ID
					}
				}
				gamelogs.KeepLaunchLog(o.GameDir, time.Now(), gamelogs.FormatNotes(fs))
				ev.Crashed = true
			}
			runtime.EventsEmit(a.ctx, "game", ev)
		})
		if err != nil {
			return err
		}
		trackGame(in.ID, cmd)
		a.discordStarted(in, started)
		runtime.EventsEmit(a.ctx, "game", GameEvent{InstanceID: in.ID, Name: in.Name, State: "started"})
		_, err = a.instances.Update(in.ID, func(x *instance.Instance) error {
			x.LastPlayed = time.Now()
			return nil
		})
		return err
	})
}

// GameEvent is sent when a game started by Nexo closes.
type GameEvent struct {
	InstanceID string `json:"instanceId"`
	Name       string `json:"name"`
	State      string `json:"state"` // started, closed
	Error      string `json:"error,omitempty"`
	Crashed    bool   `json:"crashed,omitempty"`   // closed with an error; its output was kept in crash-reports/
	Reason     string `json:"reason,omitempty"`    // the likely cause of a crash, in plain words
	ReasonKey  string `json:"reasonKey,omitempty"` // its finding key, to show it in other languages
}
