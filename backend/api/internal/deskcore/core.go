// Package deskcore is the desktop app's data layer (LDS-42), independent of the
// Wails shell so it can be exercised and tested headlessly. The Wails App is a thin
// delegator over a Core; the methods here return the exact JSON each screen renders.
package deskcore

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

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

// portalStore is the listing surface the portal/chart screens need. Memory provides
// it; it is type-asserted so the build-tagged backends needn't implement DocPaths.
type portalStore interface {
	Repos(ctx context.Context, f storage.Filter) ([]storage.RepoInfo, error)
	Doc(ctx context.Context, slug, path string, f storage.Filter) ([]core.Chunk, error)
	DocPaths(ctx context.Context, slug string, f storage.Filter) ([]string, error)
}

// Core holds the index and the desktop session identity.
type Core struct {
	ctx       context.Context
	rt        model.Runtime
	store     storage.Store
	report    ingest.Report
	principal acl.Principal
}

// New builds the in-memory index so the desktop app answers offline. Set
// LODESTAR_RUNTIME_URL to use a real model runtime instead of the stub. LDS-5
// follow-up: resolve real grants from an OS-keychain credential source.
func New(ctx context.Context) *Core {
	var rt model.Runtime = model.NewStub()
	if url := os.Getenv("LODESTAR_RUNTIME_URL"); url != "" {
		rt = model.NewHTTP(url, envOr("LODESTAR_MODEL", "bge-m3"))
	}
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	rep, _ := ingest.Ingest(ctx, p, rt, st, repos)
	return &Core{
		ctx: ctx, rt: rt, store: st, report: rep,
		principal: acl.Principal{ID: "desktop", AllowRepos: []string{
			"github:acme/platform-core", "github:acme/billing-service",
		}},
	}
}

// AskResult is the JSON payload the Ask screen renders.
type AskResult struct {
	Answer    string   `json:"answer"`
	Grounded  bool     `json:"grounded"`
	Citations []string `json:"citations"`
}

// Ask bridges the UI to the same grounded-query path the server uses.
func (c *Core) Ask(question string) (string, error) {
	ans, err := query.Answer(c.ctx, question, c.rt, c.store, c.principal.Filter())
	if err != nil {
		return "", err
	}
	out := AskResult{Answer: ans.Text, Grounded: ans.Grounded}
	for _, cit := range ans.Citations {
		out.Citations = append(out.Citations, cit.Cite())
	}
	return marshal(out)
}

// Catalog returns every charted repo the principal may see, each with its doc
// paths — backs the Sources list and the Portal tree (LDS-22/47).
func (c *Core) Catalog() (string, error) {
	ls, ok := c.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	f := c.principal.Filter()
	repos, err := ls.Repos(c.ctx, f)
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
		paths, err := ls.DocPaths(c.ctx, r.Slug, f)
		if err != nil {
			return "", err
		}
		out.Repos = append(out.Repos, repoOut{RepoInfo: r, Paths: paths})
	}
	return marshal(out)
}

// Doc returns one rendered doc as ordered sections, cross-repo links resolved
// against the set this principal can see (LDS-22/23).
func (c *Core) Doc(repo, path string) (string, error) {
	ls, ok := c.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	f := c.principal.Filter()
	chunks, err := ls.Doc(c.ctx, repo, path, f)
	if err != nil {
		return "", err
	}
	repos, _ := ls.Repos(c.ctx, f)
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
		Commit   string    `json:"commit"`
		Updated  int64     `json:"updated"` // unix seconds of the newest chunk
		Sections []section `json:"sections"`
	}{Repo: repo, Path: path}
	var latest time.Time
	for _, ch := range chunks {
		if ch.ModifiedAt.After(latest) {
			latest, out.Commit = ch.ModifiedAt, ch.Commit
		}
		out.Sections = append(out.Sections, section{
			Heading: ch.HeadingPath,
			Content: portal.ResolveLinks(ch.Content, repo, func(s string) bool { return known[s] }),
		})
	}
	if !latest.IsZero() {
		out.Updated = latest.Unix()
	}
	return marshal(out)
}

// Health powers the Index "sky health" screen (LDS-25): KPIs, per-constellation
// freshness, and the occluded (quarantined) docs.
func (c *Core) Health() (string, error) {
	ls, ok := c.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	now := time.Now()
	f := c.principal.Filter()
	repos, err := ls.Repos(c.ctx, f)
	if err != nil {
		return "", err
	}

	type health struct {
		Name      string `json:"name"`
		Commit    string `json:"commit"`
		Freshness string `json:"freshness"`
		AgeDays   int    `json:"ageDays"`
		Docs      int    `json:"docs"`
	}
	type quarantine struct {
		Repo string `json:"repo"`
		Path string `json:"path"`
		Rule string `json:"rule"`
	}
	out := struct {
		Stars          int          `json:"stars"`
		Constellations int          `json:"constellations"`
		Providers      int          `json:"providers"`
		FreshPct       int          `json:"freshPct"`
		Health         []health     `json:"health"`
		Quarantined    []quarantine `json:"quarantined"`
	}{}

	providers := map[string]bool{}
	totalDocs, freshDocs := 0, 0
	for _, r := range repos {
		providers[r.Provider] = true
		paths, _ := ls.DocPaths(c.ctx, r.Slug, f)
		var latest time.Time
		commit := ""
		for _, p := range paths {
			chunks, _ := ls.Doc(c.ctx, r.Slug, p, f)
			var mod time.Time
			for _, ch := range chunks {
				if ch.ModifiedAt.After(mod) {
					mod, commit = ch.ModifiedAt, ch.Commit
				}
			}
			if mod.After(latest) {
				latest = mod
			}
			totalDocs++
			if freshness.Classify(mod, now) == freshness.Fresh {
				freshDocs++
			}
		}
		out.Health = append(out.Health, health{
			Name:      r.Name,
			Commit:    commit,
			Freshness: string(freshness.Classify(latest, now)),
			AgeDays:   int(now.Sub(latest).Hours() / 24),
			Docs:      len(paths),
		})
	}
	out.Stars = totalDocs
	out.Constellations = len(repos)
	out.Providers = len(providers)
	if totalDocs > 0 {
		out.FreshPct = freshDocs * 100 / totalDocs
	}
	for _, q := range c.report.Quarantined {
		out.Quarantined = append(out.Quarantined, quarantine{Repo: q.Repo, Path: q.Path, Rule: q.Rule})
	}
	return marshal(out)
}

// Status returns the index/sync summary for the Index screen (LDS-25): corpus
// counts and the docs quarantined by the secret scan (LDS-8).
func (c *Core) Status() (string, error) {
	chunks, _ := c.store.Count(c.ctx)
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
	}{Repos: c.report.Repos, Docs: c.report.Docs, Chunks: chunks}
	for _, q := range c.report.Quarantined {
		out.Quarantined = append(out.Quarantined, quarantine{Repo: q.Repo, Path: q.Path, Rule: q.Rule})
	}
	return marshal(out)
}

// Chart powers the star-chart view (LDS-22/46): each repo is a constellation, each
// doc a star. Brightness encodes freshness (LDS-19); a quarantined doc (LDS-8) is an
// occluded star — on the chart but never indexed.
func (c *Core) Chart() (string, error) {
	ls, ok := c.store.(portalStore)
	if !ok {
		return "", fmt.Errorf("store has no listing capability")
	}
	now := time.Now()
	f := c.principal.Filter()
	repos, err := ls.Repos(c.ctx, f)
	if err != nil {
		return "", err
	}

	type star struct {
		Path        string `json:"path"`
		Freshness   string `json:"freshness,omitempty"`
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
	get := func(slug, prov, name, vis string) *constellation {
		c := byslug[slug]
		if c == nil {
			c = &constellation{Slug: slug, Name: name, Provider: prov, Visibility: vis}
			byslug[slug] = c
			order = append(order, slug)
		}
		return c
	}

	providers := map[string]bool{}
	for _, r := range repos {
		con := get(r.Slug, r.Provider, r.Name, string(r.Visibility))
		providers[r.Provider] = true
		paths, _ := ls.DocPaths(c.ctx, r.Slug, f)
		for _, p := range paths {
			chunks, _ := ls.Doc(c.ctx, r.Slug, p, f)
			var mod time.Time
			for _, ch := range chunks {
				if ch.ModifiedAt.After(mod) {
					mod = ch.ModifiedAt
				}
			}
			con.Stars = append(con.Stars, star{Path: p, Freshness: string(freshness.Classify(mod, now))})
		}
	}
	for _, q := range c.report.Quarantined {
		prov, name := parseSlug(q.Repo)
		con := get(q.Repo, prov, name, "")
		providers[prov] = true
		con.Stars = append(con.Stars, star{Path: q.Path, Quarantined: true, Rule: q.Rule})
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

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func marshal(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}
