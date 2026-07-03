//go:build wails

// Wails desktop shell (LDS-42). A thin shell over deskcore.Core (the testable data
// layer); only the window + bindings live here.
//
// Build (Ubuntu 24.04 ships webkit2gtk 4.1, so add the webkit2_41 tag) — use
// `make desktop` from the repo root, or by hand:
//   1) sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev build-essential pkg-config
//   2) go get github.com/wailsapp/wails/v2
//   3) (cd cmd/desktop/frontend && npm install && npm run build)   # emits frontend/dist
//   4) CGO_ENABLED=1 go build -tags "desktop production wails webkit2_41" ./cmd/desktop
//
// We build with raw `go build`, not the `wails` CLI: `wails build` needs a
// wails.json and a project-root main package, which this monorepo (main under
// cmd/desktop) doesn't have. The `desktop`/`production` tags are what make Wails
// render — a build with only `wails` compiles but the window never opens.
//
// NOTE: launch the binary from a normal (non-snap-confined) shell. Running it from
// a snap's integrated terminal (e.g. the VS Code snap) injects an incompatible
// glibc and the GTK app dies with a GLIBC_PRIVATE symbol-lookup error.

package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/yourorg/lodestar/internal/deskcore"
)

//go:embed all:frontend/dist
var assets embed.FS

// App binds the deskcore data layer to the web UI. Every exported method is
// reachable from JS at window.go.main.App.<Method>.
type App struct{ core *deskcore.Core }

func (a *App) startup(ctx context.Context)           { a.core = deskcore.New(ctx) }
func (a *App) Ask(q string) (string, error)          { return a.core.Ask(q) }
func (a *App) Catalog() (string, error)              { return a.core.Catalog() }
func (a *App) Doc(repo, path string) (string, error) { return a.core.Doc(repo, path) }
func (a *App) Status() (string, error)               { return a.core.Status() }
func (a *App) Health() (string, error)               { return a.core.Health() }
func (a *App) Sky() (string, error)                  { return a.core.Sky() }

func main() {
	app := &App{}
	if err := wails.Run(&options.App{
		Title:       "Lodestar",
		Width:       1100,
		Height:      760,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   app.startup,
		Bind:        []any{app},
	}); err != nil {
		log.Fatalf("wails: %v", err)
	}
}
