// Package mcp exposes the knowledge base as MCP-style tools (LDS-26) so coding
// agents query the corpus inline. It reuses query.Answer + the acl.Principal
// filter (LDS-27) — same retrieval, same permission chokepoint as the web app —
// and weights usage/anti-pattern docs for agent retrieval (LDS-28). Audit + rate
// limiting are LDS-29.
//
// Transport note: this is the tool layer (search/fetch + JSON-RPC dispatch),
// deliberately independent of the wire transport. The stdio/HTTP MCP transport
// binds to an official SDK and is the one networked follow-up (kept thin).
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/obs"
	"github.com/yourorg/lodestar/internal/query"
	"github.com/yourorg/lodestar/internal/ratelimit"
	"github.com/yourorg/lodestar/internal/storage"
)

// Server holds the deps and resolves the calling identity to a Principal.
type Server struct {
	RT      model.Runtime
	Store   storage.Store
	Resolve func(identity string) acl.Principal // identity -> allowed repos (LDS-27)
	Audit   func(event AuditEvent)              // LDS-29
	Limit   *ratelimit.Limiter                  // LDS-29
	Metrics obs.Metrics                         // LDS-44
}

type AuditEvent struct {
	Identity string
	Tool     string
	Query    string
	Results  int
}

func (s *Server) principal(identity string) acl.Principal {
	if s.Resolve != nil {
		return s.Resolve(identity)
	}
	return acl.Anonymous() // fail closed: unknown identity -> public only
}

func (s *Server) audit(e AuditEvent) {
	if s.Audit != nil {
		s.Audit(e)
	}
}

// Tools advertised over MCP.
func (s *Server) Tools() []Tool {
	return []Tool{
		{Name: "search_docs", Description: "Search the federated documentation; returns ranked passages with provenance."},
		{Name: "ask_docs", Description: "Ask a question; returns a grounded answer with citations or 'no grounded answer'."},
	}
}

type Tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// SearchResult is one hit returned to the agent — same provenance a human sees.
type SearchResult struct {
	Repo    string  `json:"repo"`
	Path    string  `json:"path"`
	Commit  string  `json:"commit"`
	DocType string  `json:"doc_type"`
	Score   float64 `json:"score"`
	Snippet string  `json:"snippet"`
}

// Search retrieves for the calling identity, ACL-filtered, with usage-doc weighting.
func (s *Server) Search(ctx context.Context, identity, q string, k int) ([]SearchResult, error) {
	start := time.Now()
	if s.Metrics != nil {
		s.Metrics.Inc("mcp.search")
		defer func() { s.Metrics.Observe("mcp.search.latency", time.Since(start).Seconds()) }()
	}
	p := s.principal(identity)
	qv, err := s.RT.Embed(ctx, []string{q})
	if err != nil {
		return nil, err
	}
	hits, err := s.Store.Search(ctx, qv[0], k*3, p.Filter())
	if err != nil {
		return nil, err
	}
	weightForAgents(hits) // LDS-28
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > k {
		hits = hits[:k]
	}
	out := make([]SearchResult, 0, len(hits))
	for _, h := range hits {
		out = append(out, SearchResult{
			Repo: h.Chunk.Repo.Slug(), Path: h.Chunk.Path, Commit: h.Chunk.Commit,
			DocType: string(h.Chunk.DocType), Score: h.Score, Snippet: snippet(h.Chunk.Content),
		})
	}
	s.audit(AuditEvent{Identity: identity, Tool: "search_docs", Query: q, Results: len(out)})
	return out, nil
}

// Ask returns a grounded answer for the identity, ACL-filtered.
func (s *Server) Ask(ctx context.Context, identity, q string) (core.Answer, error) {
	start := time.Now()
	if s.Metrics != nil {
		s.Metrics.Inc("mcp.ask")
		defer func() { s.Metrics.Observe("mcp.ask.latency", time.Since(start).Seconds()) }()
	}
	p := s.principal(identity)
	ans, err := query.Answer(ctx, q, s.RT, s.Store, p.Filter())
	if err != nil {
		return core.Answer{}, err
	}
	s.audit(AuditEvent{Identity: identity, Tool: "ask_docs", Query: q, Results: len(ans.Citations)})
	return ans, nil
}

// weightForAgents (LDS-28): boost consumption/anti-pattern docs — the highest-
// signal content for a coding agent — over generic prose.
func weightForAgents(hits []core.ScoredChunk) {
	for i := range hits {
		boost := 1.0
		switch hits[i].Chunk.DocType {
		case core.DocUsage, core.DocAPI:
			boost = 1.25
		case core.DocReadme:
			boost = 1.05
		}
		hits[i].Score *= boost
	}
}

func snippet(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 && strings.Count(s[:i], " ") < 6 {
		s = strings.TrimSpace(s[i+1:]) // drop breadcrumb line
	}
	if len(s) > 220 {
		return s[:220] + "…"
	}
	return s
}

// Dispatch is a minimal JSON-RPC-style entry so a transport can call tools by name.
func (s *Server) Dispatch(ctx context.Context, identity, tool string, args json.RawMessage) (any, error) {
	if s.Limit != nil && !s.Limit.Allow(identity) {
		return nil, fmt.Errorf("rate limit exceeded for %q", identity)
	}
	switch tool {
	case "search_docs":
		var a struct {
			Query string `json:"query"`
			K     int    `json:"k"`
		}
		_ = json.Unmarshal(args, &a)
		if a.K == 0 {
			a.K = 6
		}
		return s.Search(ctx, identity, a.Query, a.K)
	case "ask_docs":
		var a struct {
			Query string `json:"query"`
		}
		_ = json.Unmarshal(args, &a)
		return s.Ask(ctx, identity, a.Query)
	default:
		return nil, fmt.Errorf("unknown tool %q", tool)
	}
}
