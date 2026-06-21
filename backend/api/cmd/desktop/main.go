//go:build wails

// Wails desktop shell (LDS-42). Reuses the identical Go core as the server build;
// only the shell + (follow-up) the OS-keychain credential source differ.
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
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/freshness"
	"github.com/yourorg/lodestar/internal/ingest"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/portal"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/query"
	"github.com/yourorg/lodestar/internal/storage"
)

//go:embed all:frontend/dist
var assets embed.FS

// portalStore is the listing capability the portal screens need. Memory provides
// it; it is type-asserted so the build-tagged backends needn't implement DocPaths.
type portalStore interface {
	Repos(ctx context.Context, f storage.Filter) ([]storage.RepoInfo, error)
	Doc(ctx context.Context, slug, path string, f storage.Filter) ([]core.Chunk, error)
	DocPaths(ctx context.Context, slug string, f storage.Filter) ([]string, error)
}

type App struct {
	ctx    context.Context
	rt     model.Runtime
	store  storage.Store
	report ingest.Report
}

// desktopPrincipal is the local identity for a desktop session. LDS-5 follow-up:
// resolve real grants from an OS-keychain credential source.
func desktopPrincipal() acl.Principal {
	return acl.Principal{ID: "desktop", AllowRepos: []string{
		"github:acme/platform-core", "github:acme/billing-service",
	}}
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
	rep, _ := ingest.Ingest(ctx, p, rt, st, repos)
	a.rt, a.store, a.report = rt, st, rep
}

// AskResult is the JSON payload the embedded web UI renders.
type AskResult struct {
	Answer    string   `json:"answer"`
	Grounded  bool     `json:"grounded"`
	Citations []string `json:"citations"`
}

// Ask bridges the embedded web UI to the same grounded-query path the server
// uses, ACL-scoped to the desktop principal.
func (a *App) Ask(question string) (string, error) {
	ans, err := query.Answer(a.ctx, question, a.rt, a.store, desktopPrincipal().Filter())
	if err != nil {
		return "", err
	}
	out := AskResult{Answer: ans.Text, Grounded: ans.Grounded}
	for _, c := range ans.Citations {
		out.Citations = append(out.Citations, c.Cite())
	}
	return marshal(out)
}

// Catalog returns every charted repo the desktop principal may see, each with its
// doc paths — backs both the Sources list and the Portal tree (LDS-22/47).
func (a *App) Catalog() (string, error) {
	ls, ok := a.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	f := desktopPrincipal().Filter()
	repos, err := ls.Repos(a.ctx, f)
	if err != nil {
		return "", err
	}
	type repoOut struct {
		storage.RepoInfo
		Paths []string `json:"paths"`
	}
	out := struct {
		Repos []repoOut `json:"repos"`
	}{}
	for _, r := range repos {
		paths, err := ls.DocPaths(a.ctx, r.Slug, f)
		if err != nil {
			return "", err
		}
		out.Repos = append(out.Repos, repoOut{RepoInfo: r, Paths: paths})
	}
	return marshal(out)
}

// Doc returns one rendered doc as ordered sections, with cross-repo links resolved
// against the set this principal can see (LDS-22/23).
func (a *App) Doc(repo, path string) (string, error) {
	ls, ok := a.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	f := desktopPrincipal().Filter()
	chunks, err := ls.Doc(a.ctx, repo, path, f)
	if err != nil {
		return "", err
	}
	repos, _ := ls.Repos(a.ctx, f)
	known := map[string]bool{}
	for _, r := range repos {
		known[r.Slug] = true
	}
	type section struct {
		Heading []string `json:"heading"`
		Content string   `json:"content"`
	}
	out := struct {
		Repo     string    `json:"repo"`
		Path     string    `json:"path"`
		Sections []section `json:"sections"`
	}{Repo: repo, Path: path}
	for _, c := range chunks {
		out.Sections = append(out.Sections, section{
			Heading: c.HeadingPath,
			Content: portal.ResolveLinks(c.Content, repo, func(s string) bool { return known[s] }),
		})
	}
	return marshal(out)
}

// Status returns the index/sync summary for the Index screen (LDS-25): corpus
// counts and the docs quarantined by the secret scan (LDS-8).
func (a *App) Status() (string, error) {
	chunks, _ := a.store.Count(a.ctx)
	type quarantine struct {
		Repo string `json:"repo"`
		Path string `json:"path"`
		Rule string `json:"rule"`
	}
	out := struct {
		Repos       int          `json:"repos"`
		Docs        int          `json:"docs"`
		Chunks      int          `json:"chunks"`
		Quarantined []quarantine `json:"quarantined"`
	}{Repos: a.report.Repos, Docs: a.report.Docs, Chunks: chunks}
	for _, q := range a.report.Quarantined {
		out.Quarantined = append(out.Quarantined, quarantine{Repo: q.Repo, Path: q.Path, Rule: q.Rule})
	}
	return marshal(out)
}

// Chart powers the star-chart view (LDS-22/46): each repo is a constellation, each
// doc a star. Brightness encodes freshness (LDS-19); a doc the secret scan held
// back (LDS-8) is an occluded star — present on the chart but never indexed.
func (a *App) Chart() (string, error) {
	ls, ok := a.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	now := time.Now()
	f := desktopPrincipal().Filter()
	repos, err := ls.Repos(a.ctx, f)
	if err != nil {
		return "", err
	}

	type star struct {
		Path        string `json:"path"`
		Freshness   string `json:"freshness,omitempty"` // fresh|aging|stale ("" when occluded)
		Quarantined bool   `json:"quarantined"`
		Rule        string `json:"rule,omitempty"`
	}
	type constellation struct {
		Slug       string `json:"slug"`
		Name       string `json:"name"`
		Provider   string `json:"provider"`
		Visibility string `json:"visibility"`
		Stars      []star `json:"stars"`
	}

	var order []string
	byslug := map[string]*constellation{}
	get := func(slug, provider, name, vis string) *constellation {
		c := byslug[slug]
		if c == nil {
			c = &constellation{Slug: slug, Name: name, Provider: provider, Visibility: vis}
			byslug[slug] = c
			order = append(order, slug)
		}
		return c
	}

	providers := map[string]bool{}
	for _, r := range repos {
		c := get(r.Slug, r.Provider, r.Name, string(r.Visibility))
		providers[r.Provider] = true
		paths, _ := ls.DocPaths(a.ctx, r.Slug, f)
		for _, p := range paths {
			chunks, _ := ls.Doc(a.ctx, r.Slug, p, f)
			var mod time.Time
			for _, ch := range chunks {
				if ch.ModifiedAt.After(mod) {
					mod = ch.ModifiedAt
				}
			}
			c.Stars = append(c.Stars, star{Path: p, Freshness: string(freshness.Classify(mod, now))})
		}
	}
	// Occluded stars: docs the secret scan quarantined never reach the index, so
	// surface them from the ingest report against their (otherwise empty) repo.
	for _, q := range a.report.Quarantined {
		prov, name := parseSlug(q.Repo)
		c := get(q.Repo, prov, name, "")
		providers[prov] = true
		c.Stars = append(c.Stars, star{Path: q.Path, Quarantined: true, Rule: q.Rule})
	}

	stars := 0
	cons := make([]constellation, 0, len(order))
	for _, s := range order {
		cons = append(cons, *byslug[s])
		stars += len(byslug[s].Stars)
	}
	out := struct {
		Constellations []constellation `json:"constellations"`
		Providers      int             `json:"providers"`
		Stars          int             `json:"stars"`
	}{Constellations: cons, Providers: len(providers), Stars: stars}
	return marshal(out)
}

// parseSlug splits a repo slug ("github:acme/ops-notes") into provider and name.
func parseSlug(slug string) (provider, name string) {
	provider = "github"
	s := slug
	if i := strings.IndexByte(s, ':'); i >= 0 {
		provider, s = s[:i], s[i+1:]
	}
	if i := strings.IndexByte(s, '/'); i >= 0 {
		return provider, s[i+1:]
	}
	return provider, s
}

func marshal(v any) (string, error) {
	b, err := json.Marshal(v)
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
