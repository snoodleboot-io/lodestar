// Package deskcore is the desktop app's data layer (LDS-42), independent of the
// Wails shell so it can be exercised and tested headlessly. The Wails App is a thin
// delegator over a Core; the methods here return the exact JSON each screen renders.
package deskcore

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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
			"github:acme/platform-core", "github:acme/billing-service", "github:acme/design-system",
			"github:acme/ops-notes", "gitlab:acme-infra/runbooks", "gitlab:acme-infra/terraform-modules",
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

// Sky returns the whole corpus as an interactive star chart for the Ask screen
// (LDS-22/46): every doc is a star (size = inbound cross-references, brightness =
// freshness), joined by edges — real markdown cross-references (LDS-23) and
// embedding-similarity neighbours. Quarantined docs (LDS-8) are occluded stars.
func (c *Core) Sky() (string, error) {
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

	type doc struct {
		id, repo, repoName, provider, title, path, commit, fresh, content string
		emb                                                               []float32
	}
	repoSet := map[string]bool{}
	for _, r := range repos {
		repoSet[r.Slug] = true
	}

	var docs []doc
	idset := map[string]bool{}
	for _, r := range repos {
		paths, _ := ls.DocPaths(c.ctx, r.Slug, f)
		for _, p := range paths {
			chunks, _ := ls.Doc(c.ctx, r.Slug, p, f)
			if len(chunks) == 0 {
				continue
			}
			d := doc{id: r.Slug + "|" + p, repo: r.Slug, repoName: r.Name, provider: r.Provider,
				path: p, title: docTitle(chunks, p)}
			var latest time.Time
			var sum []float32
			for _, ch := range chunks {
				d.content += ch.Content + "\n"
				if ch.ModifiedAt.After(latest) {
					latest, d.commit = ch.ModifiedAt, ch.Commit
				}
				sum = addVec(sum, ch.Embedding)
			}
			d.emb = scaleVec(sum, 1/float32(len(chunks)))
			d.fresh = string(freshness.Classify(latest, now))
			docs = append(docs, d)
			idset[d.id] = true
		}
	}

	type edge struct {
		From string `json:"from"`
		To   string `json:"to"`
		Kind string `json:"kind"` // "link" | "sim"
	}
	var edges []edge
	pairSeen := map[string]bool{}
	pairKey := func(a, b string) string {
		if a < b {
			return a + "\x00" + b
		}
		return b + "\x00" + a
	}
	inbound := map[string]int{}

	// link edges — real markdown cross-references (directed source -> target)
	for _, d := range docs {
		for _, t := range portal.LinkTargets(d.content, d.repo, func(s string) bool { return repoSet[s] }) {
			tid := t[0] + "|" + t[1]
			if !idset[tid] || tid == d.id {
				continue
			}
			edges = append(edges, edge{From: d.id, To: tid, Kind: "link"})
			inbound[tid]++
			pairSeen[pairKey(d.id, tid)] = true
		}
	}
	// similarity edges — each doc's nearest embedding neighbour above a floor
	for i := range docs {
		best, bestSim := -1, 0.35
		for j := range docs {
			if i == j {
				continue
			}
			if s := cosine(docs[i].emb, docs[j].emb); s > bestSim {
				best, bestSim = j, s
			}
		}
		if best >= 0 {
			k := pairKey(docs[i].id, docs[best].id)
			if !pairSeen[k] {
				pairSeen[k] = true
				edges = append(edges, edge{From: docs[i].id, To: docs[best].id, Kind: "sim"})
			}
		}
	}

	type star struct {
		ID        string `json:"id"`
		Repo      string `json:"repo"`
		RepoName  string `json:"repoName"`
		Provider  string `json:"provider"`
		Title     string `json:"title"`
		Path      string `json:"path"`
		Commit    string `json:"commit"`
		Mag       int    `json:"mag"`
		Freshness string `json:"freshness,omitempty"`
		Occluded  bool   `json:"occluded"`
		Rule      string `json:"rule,omitempty"`
	}
	providers := map[string]bool{}
	stars := make([]star, 0, len(docs)+len(c.report.Quarantined))
	for _, d := range docs {
		providers[d.provider] = true
		stars = append(stars, star{ID: d.id, Repo: d.repo, RepoName: d.repoName, Provider: d.provider,
			Title: d.title, Path: d.path, Commit: d.commit, Mag: inbound[d.id] + 1, Freshness: d.fresh})
	}
	for _, q := range c.report.Quarantined {
		prov, name := parseSlug(q.Repo)
		providers[prov] = true
		stars = append(stars, star{ID: q.Repo + "|" + q.Path, Repo: q.Repo, RepoName: name, Provider: prov,
			Title: docTitle(nil, q.Path), Path: q.Path, Mag: 1, Occluded: true, Rule: q.Rule})
	}
	out := struct {
		Stars     []star `json:"stars"`
		Edges     []edge `json:"edges"`
		Providers int    `json:"providers"`
	}{Stars: stars, Edges: edges, Providers: len(providers)}
	return marshal(out)
}

func docTitle(chunks []core.Chunk, path string) string {
	if len(chunks) > 0 && len(chunks[0].HeadingPath) > 0 {
		return chunks[0].HeadingPath[len(chunks[0].HeadingPath)-1]
	}
	base := path
	if i := strings.LastIndexByte(base, '/'); i >= 0 {
		base = base[i+1:]
	}
	return strings.TrimSuffix(strings.TrimSuffix(base, ".mdx"), ".md")
}

func addVec(a, b []float32) []float32 {
	if a == nil {
		a = make([]float32, len(b))
	}
	for i := range b {
		if i < len(a) {
			a[i] += b[i]
		}
	}
	return a
}

func scaleVec(a []float32, s float32) []float32 {
	for i := range a {
		a[i] *= s
	}
	return a
}

func cosine(a, b []float32) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	var dot, na, nb float64
	for i := 0; i < n; i++ {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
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
