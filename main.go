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
		BackgroundColour: &options.RGBA{R: 43, G: 30, B: 21, A: 255}, // --bg-app
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		OnStartup: app.startup,
		Bind:      []interface{}{app},
		Windows: &windows.Options{
			Theme: windows.Dark,
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar:          windows.RGB(84, 132, 48), // grass: the fringe under it hangs from here
				DarkModeTitleBarInactive:  windows.RGB(66, 100, 40),
				DarkModeTitleText:         windows.RGB(255, 255, 255),
				DarkModeTitleTextInactive: windows.RGB(214, 226, 200),
				DarkModeBorder:            windows.RGB(21, 13, 8),
				DarkModeBorderInactive:    windows.RGB(21, 13, 8),
			},
		},
	})
	if err != nil {
		log.Println("Error:", err)
	}
}
