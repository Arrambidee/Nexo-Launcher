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
	setTitleBar(cfg.Get().Theme)

	err = wails.Run(&options.App{
		Title:     "Nexo",
		Width:     1180,
		Height:    760,
		MinWidth:  940,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: backgroundColour(cfg.Get().Theme),
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		OnStartup: app.startup,
		Bind:      []interface{}{app},
		Windows: &windows.Options{
			Theme:       windows.Dark,
			CustomTheme: &titleBar,
		},
	})
	if err != nil {
		log.Println("Error:", err)
	}
}
