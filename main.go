package main

import (
	"embed"
	"log"

	"github.com/szehnder/imagehoarder/pkg/app"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed appicon.png
var icon []byte

func main() {
	// Create an instance of the app structure

	// Setup dependencies before creating the app
	injector, err := config.SetupDependencies(false)
	if err != nil {
		log.Fatalf("Failed to setup dependencies: %v", err)
	}

	// Create the app with the configured injector
	app := app.NewApp(injector)

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "Photo Squirrel",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.Startup,
		Bind: []interface{}{
			app,
		},
		Linux: &linux.Options{
			Icon:                icon,
			WindowIsTranslucent: false,
			ProgramName:         "Photo Squirrel",
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
