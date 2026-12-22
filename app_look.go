package main

import (
	"archive/zip"
	"encoding/base64"
	"io"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// titleBar is shared with Wails, which reads it again each time it paints the title bar.
// Its colour continues the fringe that hangs right below it: grass, or slate in the dark theme.
var titleBar windows.ThemeSettings

// setTitleBar fills titleBar with the theme's colours.
func setTitleBar(theme string) {
	bar, idle, edge := windows.RGB(99, 129, 61), windows.RGB(78, 101, 49), windows.RGB(21, 13, 8)
	switch theme {
	case config.ThemeDark:
		bar, idle, edge = windows.RGB(42, 42, 45), windows.RGB(32, 32, 35), windows.RGB(6, 6, 8)
	case config.ThemeBSide:
		bar, idle, edge = windows.RGB(0, 0, 0), windows.RGB(28, 28, 28), windows.RGB(0, 0, 0)
	}
	titleBar = windows.ThemeSettings{
		DarkModeTitleBar: bar, DarkModeTitleBarInactive: idle,
		DarkModeTitleText: windows.RGB(255, 255, 255), DarkModeTitleTextInactive: windows.RGB(214, 220, 204),
		DarkModeBorder: edge, DarkModeBorderInactive: edge,
	}
}

// backgroundColour is what the window shows for an instant before the page is drawn (--bg-app).
func backgroundColour(theme string) *options.RGBA {
	switch theme {
	case config.ThemeDark:
		return &options.RGBA{R: 21, G: 21, B: 25, A: 255}
	case config.ThemeBSide:
		return &options.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return &options.RGBA{R: 43, G: 30, B: 21, A: 255}
}

// repaintTitleBar shows a theme change without restarting (setting the mode makes Wails repaint).
func (a *App) repaintTitleBar(theme string) {
	setTitleBar(theme)
	runtime.WindowSetDarkTheme(a.ctx)
	go setWindowIcon(theme)
}

// gameArt lists the game textures used by Nexo's own look, with older paths as a second choice.
var gameArt = map[string][]string{
	"dirt":      {"block/dirt.png"},
	"planks":    {"block/spruce_planks.png"},
	"deepslate": {"block/deepslate.png"},
	"bricks":    {"block/deepslate_bricks.png"},
	"grass":     {"block/grass_block_side_overlay.png"},
	"steve":     {"entity/player/wide/steve.png", "entity/steve.png"},
	"xp":        {"gui/sprites/hud/experience_bar_progress.png"},
	"xpEmpty":   {"gui/sprites/hud/experience_bar_background.png"},
}

// GetGameArt returns those textures as data URLs, read like the block textures: from the game
// already on this PC. What is missing is left out and the page keeps Nexo's own drawings.
func (a *App) GetGameArt() map[string]string {
	out := map[string]string{}
	jar := a.findClientJar()
	if jar == "" {
		return out
	}
	zr, err := zip.OpenReader(jar)
	if err != nil {
		return out
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	for key, paths := range gameArt {
		for _, p := range paths {
			f := files["assets/minecraft/textures/"+p]
			if f == nil {
				continue
			}
			if key == "xp" || key == "xpEmpty" {
				out[key] = rawPNG(f)
			} else {
				tint := ""
				if key == "grass" {
					tint = "grass_block_top"
				}
				out[key] = readTexture(f, tint)
			}
			if out[key] != "" {
				break
			}
			delete(out, key)
		}
	}
	return out
}

// rawPNG returns a small image file as it is.
func rawPNG(f *zip.File) string {
	rc, err := f.Open()
	if err != nil {
		return ""
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, 1<<20))
	if err != nil || len(b) == 0 {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}
