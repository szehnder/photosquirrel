//go:build test
// +build test

package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/app"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/testing"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

var (
	testMode = flag.Bool("test-mode", false, "Enable test mode")
	testSpec = flag.String("test-spec", "", "Test specification file to run")
)

// main function for test builds
func main() {
	flag.Parse()

	// Setup dependencies
	injector, err := config.SetupDependencies(false)
	if err != nil {
		log.Fatalf("Failed to setup dependencies: %v", err)
	}

	// Create main app instance
	appInstance := app.NewApp(injector)

	// Add test runner if in test mode
	var testRunner *testing.TestRunner
	if *testMode {
		testRunner = testing.NewTestRunner(appInstance)
		log.Println("🧪 Test mode enabled")

		if *testSpec != "" {
			// Auto-run test spec on startup
			go func() {
				time.Sleep(3 * time.Second) // Wait for UI to load
				log.Printf("Running test spec: %s", *testSpec)
				if err := testRunner.RunTestSpec(*testSpec); err != nil {
					log.Printf("❌ Test failed: %v", err)
				} else {
					log.Printf("✅ Test passed: %s", *testSpec)
				}
			}()
		}
	}

	// Create context that can be cancelled
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Collect all bindings
	bindings := []interface{}{
		appInstance,
	}

	// Add test runner bindings if in test mode
	if testRunner != nil {
		bindings = append(bindings, testRunner)
	}

	// Create application with options
	options := &options.App{
		Title:  "Photo Squirrel - Test Mode",
		Width:  1200,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Bind:            bindings,
		OnContextMenus:  handleContextMenu,
		WindowStartState: options.Normal,
		Startup:         func(ctx context.Context) { appInstance.Startup(ctx) },
		DomReady:        func(ctx context.Context) { appInstance.DomReady(ctx) },
		BeforeClose:     func(ctx context.Context) (prevent bool) { return appInstance.BeforeClose(ctx) },
		Shutdown:        func(ctx context.Context) { appInstance.Shutdown(ctx) },
	}

	// Run application
	err = wails.Run(options)
	if err != nil {
		log.Printf("Error running application: %v", err)
	}
}

func handleContextMenu(ctx context.Context, data *options.ContextMenuData) *options.Menu {
	return nil
}