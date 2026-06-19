//go:build wails

// STATUS: INTERMEDIATE (LDS-42). Real, import-complete Wails entrypoint; NOT
// build-verified in the dev sandbox (needs the Wails v2 module, a C toolchain,
// Node for the frontend build, and `wails build`).
// To complete & verify:
//   1) go install github.com/wailsapp/wails/v2/cmd/wails@latest
//   2) go get github.com/wailsapp/wails/v2
//   3) wails build   (bundles the same Go core + embedded web UI into a desktop app)
// The desktop app reuses the identical Go core; only the shell + the OS-keychain
// credential source (LDS-5) differ from the server build.

package main

import (
	"context"
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct{ ctx context.Context }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// Ask bridges the embedded web UI to the same query path the server uses.
func (a *App) Ask(question string) (string, error) {
	// wire to internal/query.Answer with a desktop-resolved Principal.
	return "", nil
}

func main() {
	app := &App{}
	_ = wails.Run(&options.App{
		Title:       "Lodestar",
		Width:       1100,
		Height:      760,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   app.startup,
		Bind:        []any{app},
	})
}
