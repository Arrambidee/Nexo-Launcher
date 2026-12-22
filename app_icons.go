package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// maxIconBytes keeps instance pictures small enough to send to the UI.
const maxIconBytes = 8 << 20

var iconTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".webp": "image/webp", ".gif": "image/gif",
}

// PickInstanceIcon asks for a picture and uses it as the instance's image.
// It returns nil when the dialog is cancelled.
func (a *App) PickInstanceIcon(id string) (*instance.Instance, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   a.tr("Choose an image for this instance", "Elige una imagen para esta instancia"),
		Filters: []runtime.FileFilter{{DisplayName: a.tr("Images", "Imágenes") + " (*.png, *.jpg, *.webp, *.gif)", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.gif"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	return a.SetInstanceIcon(id, path)
}

// SetInstanceIcon copies an image into the instance folder and uses it.
func (a *App) SetInstanceIcon(id, path string) (*instance.Instance, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if iconTypes[ext] == "" {
		return nil, errors.New("use a PNG, JPG, WEBP or GIF image")
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.Size() > maxIconBytes {
		return nil, fmt.Errorf("image is too big (max %d MB)", maxIconBytes>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// A new name each time so the UI never shows a stale picture.
	name := fmt.Sprintf("icon-%d%s", time.Now().UnixMilli(), ext)
	if err := os.WriteFile(filepath.Join(a.instances.Dir(id), name), data, 0o644); err != nil {
		return nil, err
	}
	var old string
	in, err := a.instances.Update(id, func(x *instance.Instance) error {
		old, x.Icon = x.Icon, name
		return nil
	})
	if err != nil {
		os.Remove(filepath.Join(a.instances.Dir(id), name))
		return nil, err
	}
	a.removeIcon(id, old)
	return in, nil
}

// ResetInstanceIcon goes back to the default picture.
func (a *App) ResetInstanceIcon(id string) (*instance.Instance, error) {
	var old string
	in, err := a.instances.Update(id, func(x *instance.Instance) error {
		old, x.Icon = x.Icon, ""
		return nil
	})
	if err == nil {
		a.removeIcon(id, old)
	}
	return in, err
}

// GetInstanceIcon returns the instance's picture as a data URL, or "" for the default one.
func (a *App) GetInstanceIcon(id string) (string, error) {
	in, err := a.instances.Get(id)
	if err != nil || in.Icon == "" {
		return "", err
	}
	mime := iconTypes[strings.ToLower(filepath.Ext(in.Icon))]
	if mime == "" || filepath.Base(in.Icon) != in.Icon {
		return "", nil
	}
	data, err := os.ReadFile(filepath.Join(a.instances.Dir(id), in.Icon))
	if err != nil {
		return "", nil // missing file: fall back to the default picture
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) removeIcon(id, name string) {
	if name != "" && filepath.Base(name) == name && strings.HasPrefix(name, "icon-") {
		os.Remove(filepath.Join(a.instances.Dir(id), name))
	}
}
