package main

import (
	"embed"
	"log"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dir, err := config.DefaultDataDir()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	app := NewApp(cfg)

	err = wails.Run(&options.App{
		Title:     "Nexo",
		Width:     1180,
		Height:    760,
		MinWidth:  940,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 12, G: 4, B: 36, A: 255},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			Theme: windows.Dark,
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar:          windows.RGB(12, 4, 36),
				DarkModeTitleBarInactive:  windows.RGB(12, 4, 36),
				DarkModeTitleText:         windows.RGB(244, 241, 255),
				DarkModeTitleTextInactive: windows.RGB(180, 166, 220),
				DarkModeBorder:            windows.RGB(22, 7, 64),
				DarkModeBorderInactive:    windows.RGB(22, 7, 64),
			},
		},
	})
	if err != nil {
		log.Println("Error:", err)
	}
}
