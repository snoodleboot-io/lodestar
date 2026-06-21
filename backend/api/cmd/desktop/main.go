//go:build wails

// Wails desktop shell (LDS-42). Reuses the identical Go core as the server build;
// only the shell + (follow-up) the OS-keychain credential source differ.
//
// Build (Ubuntu 24.04 ships webkit2gtk 4.1, so add the webkit2_41 tag):
//   1) sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev build-essential pkg-config
//   2) go install github.com/wailsapp/wails/v2/cmd/wails@latest ; go get github.com/wailsapp/wails/v2
//   3) (cd cmd/desktop/frontend && npm install && npm run build)   # emits frontend/dist
//   4) wails build -tags webkit2_41                                # preferred — adds desktop/production
//      or raw: CGO_ENABLED=1 go build -tags "desktop production wails webkit2_41" ./cmd/desktop
//
// NOTE: Wails needs its own `desktop`/`production` tags to render — a build with
// only `wails` compiles but the window never opens. Also, the GTK/WebKit app must
// be launched from a normal (non-snap-confined) shell; running it from a snap's
// integrated terminal injects an incompatible glibc and fails with a symbol error.

package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/ingest"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/query"
	"github.com/yourorg/lodestar/internal/storage"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
	ctx   context.Context
	rt    model.Runtime
	store storage.Store
}

// startup builds the in-memory index so the desktop app answers offline. Set
// LODESTAR_RUNTIME_URL to use a real model runtime instead of the stub.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	var rt model.Runtime = model.NewStub()
	if url := os.Getenv("LODESTAR_RUNTIME_URL"); url != "" {
		rt = model.NewHTTP(url, envOr("LODESTAR_MODEL", "bge-m3"))
	}
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	_, _ = ingest.Ingest(ctx, p, rt, st, repos)
	a.rt, a.store = rt, st
}

// AskResult is the JSON payload the embedded web UI renders.
type AskResult struct {
	Answer    string   `json:"answer"`
	Grounded  bool     `json:"grounded"`
	Citations []string `json:"citations"`
}

// Ask bridges the embedded web UI to the same grounded-query path the server
// uses. A desktop session resolves to a local principal (LDS-5: an OS-keychain
// credential source is the follow-up; the sample grant is used here).
func (a *App) Ask(question string) (string, error) {
	principal := acl.Principal{ID: "desktop", AllowRepos: []string{
		"github:acme/platform-core", "github:acme/billing-service",
	}}
	ans, err := query.Answer(a.ctx, question, a.rt, a.store, principal.Filter())
	if err != nil {
		return "", err
	}
	out := AskResult{Answer: ans.Text, Grounded: ans.Grounded}
	for _, c := range ans.Citations {
		out.Citations = append(out.Citations, c.Cite())
	}
	b, err := json.Marshal(out)
	return string(b), err
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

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
