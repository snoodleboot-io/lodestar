package portal

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/query"
	"github.com/yourorg/lodestar/internal/storage"
)

// API is the federated docs portal backend (LDS-21). Every handler is ACL-scoped
// to the caller's Principal — the same chokepoint as Ask and MCP.
type API struct {
	RT        model.Runtime
	Store     storage.Store
	Principal func(*http.Request) acl.Principal
}

func (a *API) principal(r *http.Request) acl.Principal {
	if a.Principal != nil {
		return a.Principal(r)
	}
	return acl.Anonymous()
}

func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/repos", a.handleRepos)
	mux.HandleFunc("/api/doc", a.handleDoc)
	mux.HandleFunc("/api/search", a.handleSearch)
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (a *API) handleRepos(w http.ResponseWriter, r *http.Request) {
	lister, ok := a.Store.(storage.Lister)
	if !ok {
		http.Error(w, "store has no listing capability", http.StatusNotImplemented)
		return
	}
	repos, err := lister.Repos(r.Context(), a.principal(r).Filter())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"repos": repos})
}

func (a *API) handleDoc(w http.ResponseWriter, r *http.Request) {
	lister, ok := a.Store.(storage.Lister)
	if !ok {
		http.Error(w, "store has no listing capability", http.StatusNotImplemented)
		return
	}
	f := a.principal(r).Filter()
	slug, path := r.URL.Query().Get("repo"), r.URL.Query().Get("path")
	chunks, err := lister.Doc(r.Context(), slug, path, f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(chunks) == 0 {
		http.NotFound(w, r)
		return
	}
	// resolve cross-repo links against the set this caller can see (LDS-23).
	repos, _ := lister.Repos(r.Context(), f)
	known := map[string]bool{}
	for _, rp := range repos {
		known[rp.Slug] = true
	}
	type section struct {
		Heading []string `json:"heading"`
		Content string   `json:"content"`
	}
	out := make([]section, len(chunks))
	for i, c := range chunks {
		out[i] = section{Heading: c.HeadingPath, Content: ResolveLinks(c.Content, slug, func(s string) bool { return known[s] })}
	}
	writeJSON(w, map[string]any{"repo": slug, "path": path, "sections": out})
}

func (a *API) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		http.Error(w, "missing q", http.StatusBadRequest)
		return
	}
	qv, err := a.RT.Embed(r.Context(), []string{q})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	hits, _, err := query.Retrieve(r.Context(), q, qv[0], a.RT, a.Store, 8, a.principal(r).Filter())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	type res struct {
		Repo    string  `json:"repo"`
		Path    string  `json:"path"`
		Score   float64 `json:"score"`
		Snippet string  `json:"snippet"`
	}
	out := make([]res, 0, len(hits))
	for _, h := range hits {
		snip := h.Chunk.Content
		if len(snip) > 200 {
			snip = snip[:200]
		}
		out = append(out, res{Repo: h.Chunk.Repo.Slug(), Path: h.Chunk.Path, Score: h.Score, Snippet: snip})
	}
	writeJSON(w, map[string]any{"query": q, "results": out})
}

var _ = context.Background
