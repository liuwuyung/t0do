package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:         "T0Do",
		Width:         450,
		Height:        56,
		MinWidth:      450,
		MinHeight:     56,
		MaxWidth:      450,
		MaxHeight:     570,
		DisableResize: true,
		Frameless:     true,
		AlwaysOnTop:   true,
		StartHidden:   false,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Bind: []any{
			app,
		},
		OnStartup: func(ctx context.Context) {
			app.Start(ctx)
		},
		OnShutdown: func(ctx context.Context) {
			stopTray()
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
