package main

import (
	"embed"
	win "github.com/wailsapp/wails/v2/pkg/options/windows"
	"os"
	"slices"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()
	app.cloudPaused.Store(slices.Contains(os.Args[1:], "--offline"))

	// Create application with options
	err := wails.Run(&options.App{
		Windows: &win.Options{WindowClassName: windowClass()}, Title: "RemoteVIX",
		Width:  1180,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup, OnShutdown: app.shutdown, MinWidth: 780, MinHeight: 540, EnableDefaultContextMenu: true,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
