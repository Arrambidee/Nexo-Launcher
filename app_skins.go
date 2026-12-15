package main

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/auth"
	"github.com/Arrambidee/nexo-launcher/internal/httpx"
	"github.com/Arrambidee/nexo-launcher/internal/skins"
)

// SkinEntry is a saved skin for the UI: its picture as a data URL and whether it is worn now.
type SkinEntry struct {
	skins.Saved
	Image  string `json:"image"`
	Active bool   `json:"active"`
}

func (a *App) skinLibrary() *skins.Library {
	return skins.New(filepath.Join(a.cfg.Dir(), "skins"))
}

// activeSkinURL is the texture of the skin the signed-in account wears ("" if none).
func (a *App) activeSkinURL() string {
	s, err := a.accountStore().Load()
	if err != nil || s == nil {
		return ""
	}
	for _, sk := range s.Profile.Skins {
		if sk.State == "ACTIVE" {
			return sk.URL
		}
	}
	return ""
}

// ListSkins returns the skin library.
func (a *App) ListSkins() ([]SkinEntry, error) {
	lib := a.skinLibrary()
	list, err := lib.List()
	if err != nil {
		return nil, err
	}
	active := a.activeSkinURL()
	out := make([]SkinEntry, 0, len(list))
	for _, s := range list {
		data, err := os.ReadFile(lib.Path(s.ID))
		if err != nil {
			continue
		}
		out = append(out, SkinEntry{
			Saved:  s,
			Image:  "data:image/png;base64," + base64.StdEncoding.EncodeToString(data),
			Active: active != "" && s.URL == active,
		})
	}
	return out, nil
}

// AddSkinFile asks for a skin PNG and saves it in the library (named after the file).
// It returns the saved skin's id, or "" when the user cancelled.
func (a *App) AddSkinFile(variant string) (string, error) {
	path, err := a.PickSkinFile()
	if err != nil || path == "" {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	s, err := a.skinLibrary().Add(data, name, variant, "")
	return s.ID, err
}

// SaveCurrentSkin downloads the skin the account wears now and keeps it in the library.
func (a *App) SaveCurrentSkin(name string) error {
	s, err := a.accountStore().Load()
	if err != nil || s == nil {
		return errors.New("sign in first")
	}
	var cur *auth.Skin
	for i := range s.Profile.Skins {
		if s.Profile.Skins[i].State == "ACTIVE" {
			cur = &s.Profile.Skins[i]
		}
	}
	if cur == nil || cur.URL == "" {
		return errors.New("this account wears the default skin")
	}
	data, err := fetchSkin(a.ctx, cur.URL)
	if err != nil {
		return err
	}
	_, err = a.skinLibrary().Add(data, name, strings.ToLower(cur.Variant), cur.URL)
	return err
}

// UpdateSkin renames a saved skin and sets its model (classic or slim).
func (a *App) UpdateSkin(id, name, variant string) error {
	return a.skinLibrary().Update(id, name, variant)
}

// DeleteSkin removes a saved skin from the library (not from the account).
func (a *App) DeleteSkin(id string) error {
	return a.skinLibrary().Remove(id)
}

// UseSkin puts a saved skin on the account.
func (a *App) UseSkin(id string) (*AccountInfo, error) {
	lib := a.skinLibrary()
	sk, err := lib.Get(id)
	if err != nil {
		return nil, err
	}
	info, err := a.UploadSkin(lib.Path(id), sk.Variant)
	if err != nil {
		return nil, err
	}
	if url := a.activeSkinURL(); url != "" {
		_ = lib.SetURL(id, url)
	}
	return info, nil
}

// fetchSkin fetches a small file (a skin texture), at most 1 MB.
func fetchSkin(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", httpx.UserAgent)
	resp, err := httpx.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("could not download the skin: " + resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}
