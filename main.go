// Command client is the TAP Beta Client: a Wails desktop app that keeps a beta tester's
// Twisted's Addon Platform install synced to the latest build served by the beta portal,
// updates itself, and optionally shares the Mythic Ledger run log. The UI reproduces the
// in-game UIFoundry "obsidian" theme.
package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "Twisted's Addon Platform Beta Client",
		Width:  760, // single column: hero + three standing rows, no sidebar
		Height: 560, // starting guess only; the frontend fits the window to its content on render
		// MinHeight has to stay below the shortest state (a calm hero with no changelog), or the
		// OS would clamp the fit and the frontend would read that back as a manual resize.
		MinWidth:  680,
		MinHeight: 320,
		Frameless: true, // we draw our own Obsidian header (drag + close)
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 8, G: 8, B: 10, A: 1}, // obsidian --bg #08080A
		OnStartup:        app.startup,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
		},
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
