package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/auth"
)

// Several Microsoft accounts: account.dat holds the one in use; the others wait in
// accounts/<uuid>.dat (same Windows encryption). Switching saves the active one first,
// so its freshest tokens are kept.

// AccountSummary is one saved account for the switcher.
type AccountSummary struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	SkinURL string `json:"skinUrl"`
	Active  bool   `json:"active"`
}

func (a *App) accountsDir() string { return filepath.Join(a.cfg.Dir(), "accounts") }

func (a *App) savedStore(uuid string) auth.Store {
	return auth.Store{Path: filepath.Join(a.accountsDir(), uuid+".dat")}
}

func validUUID(u string) bool {
	if u == "" || len(u) > 64 {
		return false
	}
	for _, r := range u {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F' || r == '-') {
			return false
		}
	}
	return true
}

func summary(s *auth.Session, active bool) AccountSummary {
	out := AccountSummary{UUID: s.Profile.ID, Name: s.Profile.Name, Active: active}
	for _, sk := range s.Profile.Skins {
		if sk.State == "ACTIVE" {
			out.SkinURL = sk.URL
		}
	}
	return out
}

// stashActive keeps the account in use among the saved ones (before another takes its place).
func (a *App) stashActive() error {
	cur, err := a.accountStore().Load()
	if err != nil || cur == nil || !validUUID(cur.Profile.ID) {
		return err
	}
	return a.savedStore(cur.Profile.ID).Save(cur)
}

// ListAccounts returns every account saved on this PC, the active one first.
func (a *App) ListAccounts() []AccountSummary {
	out := []AccountSummary{}
	activeID := ""
	if cur, err := a.accountStore().Load(); err == nil && cur != nil {
		activeID = cur.Profile.ID
		out = append(out, summary(cur, true))
	}
	files, _ := filepath.Glob(filepath.Join(a.accountsDir(), "*.dat"))
	var others []AccountSummary
	for _, f := range files {
		uuid := strings.TrimSuffix(filepath.Base(f), ".dat")
		if uuid == activeID {
			continue
		}
		if s, err := (auth.Store{Path: f}).Load(); err == nil && s != nil {
			others = append(others, summary(s, false))
		}
	}
	sort.Slice(others, func(i, j int) bool { return strings.ToLower(others[i].Name) < strings.ToLower(others[j].Name) })
	return append(out, others...)
}

// SwitchAccount makes a saved account the one Nexo plays with.
func (a *App) SwitchAccount(uuid string) (*AccountInfo, error) {
	if !validUUID(uuid) {
		return nil, errors.New("unknown account")
	}
	cur, _ := a.accountStore().Load()
	if cur != nil && cur.Profile.ID == uuid {
		return a.GetAccount(), nil
	}
	next, err := a.savedStore(uuid).Load()
	if err != nil {
		return nil, err
	}
	if next == nil {
		return nil, errors.New("that account is not saved on this PC any more")
	}
	if err := a.stashActive(); err != nil {
		return nil, err
	}
	if err := a.accountStore().Save(next); err != nil {
		return nil, err
	}
	return a.GetAccount(), nil
}

// RemoveAccount forgets an account on this PC. Removing the active one switches to
// another saved account, if there is one.
func (a *App) RemoveAccount(uuid string) error {
	if !validUUID(uuid) {
		return errors.New("unknown account")
	}
	_ = os.Remove(a.savedStore(uuid).Path)
	cur, _ := a.accountStore().Load()
	if cur == nil || cur.Profile.ID != uuid {
		return nil
	}
	if err := a.accountStore().Clear(); err != nil {
		return err
	}
	for _, s := range a.ListAccounts() {
		if !s.Active {
			_, err := a.SwitchAccount(s.UUID)
			return err
		}
	}
	return nil
}
