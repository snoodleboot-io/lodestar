// Command lodestar is the single binary (ADR-001). In the skeleton it runs a
// fully-offline demo of the spine and a minimal HTTP server (healthz + /query).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/deskcore"
	"github.com/yourorg/lodestar/internal/eval"
	"github.com/yourorg/lodestar/internal/ingest"
	"github.com/yourorg/lodestar/internal/mcp"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/obs"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/query"
	"github.com/yourorg/lodestar/internal/ratelimit"
	"github.com/yourorg/lodestar/internal/storage"
	"github.com/yourorg/lodestar/internal/webui"
)

func main() {
	cmd := "demo"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "demo":
		runDemo()
	case "serve":
		runServe()
	case "eval":
		runEval()
	case "mcp":
		runMCP()
	case "mcp-serve":
		runMCPServe()
	case "version":
		fmt.Println("lodestar 0.0.1-skeleton")
	default:
		fmt.Println("usage: lodestar [demo|serve|eval|mcp|mcp-serve|version]")
		os.Exit(2)
	}
}

func buildIndex(ctx context.Context) (model.Runtime, storage.Store, ingest.Report) {
	var rt model.Runtime = model.NewStub()
	if url := os.Getenv("LODESTAR_RUNTIME_URL"); url != "" {
		rt = model.NewHTTP(url, envOr("LODESTAR_MODEL", "bge-m3"))
		fmt.Printf("model runtime: HTTP %s\n", url)
	} else {
		fmt.Println("model runtime: offline stub (set LODESTAR_RUNTIME_URL for a real one)")
	}
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	rep, err := ingest.Ingest(ctx, p, rt, st, repos)
	if err != nil {
		log.Fatalf("ingest: %v", err)
	}
	return rt, st, rep
}

func runDemo() {
	ctx := context.Background()
	rt, st, rep := buildIndex(ctx)
	n, _ := st.Count(ctx)
	fmt.Printf("Indexed %d repos, %d docs, %d chunks (%d quarantined).\n\n",
		rep.Repos, rep.Docs, rep.Chunks, len(rep.Quarantined))

	q := "How do we rotate service tokens and what does the billing client do?"
	fmt.Printf("Q: %s\n\n", q)
	ans, err := query.Answer(ctx, q, rt, st, storage.Filter{})
	if err != nil {
		log.Fatalf("query: %v", err)
	}
	fmt.Printf("A: %s\n\nSources:\n", ans.Text)
	for i, c := range ans.Citations {
		fmt.Printf("  [%d] %s\n", i+1, c.Cite())
	}
	_ = n

	fmt.Println("\nACL — anonymous principal (public only) -> expect no grounded answer:")
	anon, _ := query.Answer(ctx, q, rt, st, acl.Anonymous().Filter())
	fmt.Printf("  grounded=%v: %s\n", anon.Grounded, anon.Text)

	fmt.Println("\nACL — principal may read platform-core only -> billing source must drop:")
	alice := acl.Principal{ID: "alice", AllowRepos: []string{"github:acme/platform-core"}}
	scoped, _ := query.Answer(ctx, q, rt, st, alice.Filter())
	for i, c := range scoped.Citations {
		fmt.Printf("  [%d] %s\n", i+1, c.Cite())
	}
}

func runMCP() {
	ctx := context.Background()
	rt, st, _ := buildIndex(ctx)

	var audit []mcp.AuditEvent
	metrics := obs.NewMem()
	srv := &mcp.Server{
		RT: rt, Store: st,
		Resolve: func(id string) acl.Principal {
			if id == "alice" {
				return acl.Principal{ID: "alice", AllowRepos: []string{"github:acme/platform-core"}}
			}
			return acl.Anonymous()
		},
		Audit:   func(e mcp.AuditEvent) { audit = append(audit, e) },
		Limit:   ratelimit.New(3, 0), // burst 3 per identity, for the demo
		Metrics: metrics,
	}

	fmt.Println("=== MCP server (LDS-26..29, 44) ===")
	for _, t := range srv.Tools() {
		fmt.Printf("  tool %-12s %s\n", t.Name, t.Description)
	}

	fmt.Println("\n[1] alice (may read platform-core only) asks ABOUT billing -> ACL must drop billing (LDS-27):")
	call(ctx, srv, "alice", "search_docs", `{"query":"how does the billing client use tokens","k":4}`)

	fmt.Println("\n[2] anonymous caller -> public-only, no grounded answer (fail closed):")
	call(ctx, srv, "stranger", "ask_docs", `{"query":"how do we rotate tokens"}`)

	fmt.Println("\n[3] alice asks within her grant -> grounded answer with citations:")
	call(ctx, srv, "alice", "ask_docs", `{"query":"how do we rotate service tokens"}`)

	fmt.Println("\n[4] rate limiting (LDS-29): bob bursts 6 calls, limiter allows 3:")
	for i := 1; i <= 6; i++ {
		_, err := srv.Dispatch(ctx, "bob", "search_docs", json.RawMessage(`{"query":"tokens"}`))
		status := "ok"
		if err != nil {
			status = err.Error()
		}
		fmt.Printf("    call %d -> %s\n", i, status)
	}

	fmt.Println("\n[5] audit trail (LDS-29):")
	for _, e := range audit {
		fmt.Printf("    %-8s %-11s results=%d  q=%q\n", e.Identity, e.Tool, e.Results, e.Query)
	}

	fmt.Println("\n[6] metrics (LDS-44):")
	fmt.Printf("    mcp.search calls=%d  mean=%.4fs\n", metrics.Count("mcp.search"), metrics.MeanSeconds("mcp.search.latency"))
	fmt.Printf("    mcp.ask    calls=%d  mean=%.4fs\n", metrics.Count("mcp.ask"), metrics.MeanSeconds("mcp.ask.latency"))
}

// runMCPServe runs the real MCP stdio transport (LDS-26): newline-delimited
// JSON-RPC 2.0 on stdin/stdout, ACL-scoped to the launching identity. All setup
// logging goes to stderr so stdout carries only the protocol stream.
func runMCPServe() {
	ctx := context.Background()
	identity := envOr("LODESTAR_MCP_IDENTITY", "anonymous")

	var rt model.Runtime = model.NewStub()
	if url := os.Getenv("LODESTAR_RUNTIME_URL"); url != "" {
		rt = model.NewHTTP(url, envOr("LODESTAR_MODEL", "bge-m3"))
	}
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	if _, err := ingest.Ingest(ctx, p, rt, st, repos); err != nil {
		log.Fatalf("ingest: %v", err)
	}

	srv := &mcp.Server{
		RT: rt, Store: st,
		Resolve: func(id string) acl.Principal {
			if id == "alice" {
				return acl.Principal{ID: "alice", AllowRepos: []string{"github:acme/platform-core"}}
			}
			return acl.Anonymous()
		},
		Limit: ratelimit.New(60, 0),
	}
	fmt.Fprintf(os.Stderr, "lodestar mcp-serve: stdio JSON-RPC ready (identity=%q)\n", identity)
	if err := srv.ServeStdio(ctx, identity, os.Stdin, os.Stdout); err != nil {
		log.Fatalf("mcp-serve: %v", err)
	}
}

func call(ctx context.Context, srv *mcp.Server, identity, tool, args string) {
	res, err := srv.Dispatch(ctx, identity, tool, json.RawMessage(args))
	if err != nil {
		fmt.Printf("    error: %v\n", err)
		return
	}
	switch v := res.(type) {
	case []mcp.SearchResult:
		if len(v) == 0 {
			fmt.Println("    (no results)")
		}
		for _, r := range v {
			fmt.Printf("    %-26s %-7s score=%.3f  %s\n", r.Repo, r.DocType, r.Score, r.Path)
		}
	case core.Answer:
		fmt.Printf("    grounded=%v\n    %s\n", v.Grounded, v.Text)
		for i, c := range v.Citations {
			fmt.Printf("      [%d] %s\n", i+1, c.Cite())
		}
	}
}

func runEval() {
	ctx := context.Background()
	rt, st, _ := buildIndex(ctx)
	rep, err := eval.Run(ctx, rt, st, 3, eval.Golden())
	if err != nil {
		log.Fatalf("eval: %v", err)
	}
	fmt.Printf("\nEval @k=%d  ·  mean recall %.2f  ·  mean nDCG %.2f  ·  hit-rate %.2f\n", rep.K, rep.MeanRecall, rep.MeanNDCG, rep.HitRate)
	for _, c := range rep.Cases {
		mark := "✗"
		if c.Hit {
			mark = "✓"
		}
		fmt.Printf("  %s recall %.2f  %q\n", mark, c.Recall, c.Case.Q)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func runServe() {
	ctx := context.Background()
	// Reuse the desktop data layer so the web and desktop UIs share one code path
	// (LDS-55) — the same Ask/Catalog/Doc/Status/Health/Sky methods, ACL-scoped.
	c := deskcore.New(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })

	writeJSON := func(w http.ResponseWriter, s string, err error) {
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, s)
	}
	get := func(path string, fn func() (string, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			s, err := fn()
			writeJSON(w, s, err)
		})
	}
	get("/api/catalog", c.Catalog)
	get("/api/status", c.Status)
	get("/api/health", c.Health)
	get("/api/sky", c.Sky)
	mux.HandleFunc("/api/doc", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		s, err := c.Doc(q.Get("repo"), q.Get("path"))
		writeJSON(w, s, err)
	})
	ask := func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Q     string `json:"q"`
			Query string `json:"query"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		q := body.Q
		if q == "" {
			q = body.Query
		}
		s, err := c.Ask(q)
		writeJSON(w, s, err)
	}
	mux.HandleFunc("/api/ask", ask)
	mux.HandleFunc("/query", ask) // back-compat alias

	// Serve the embedded SPA when built with -tags webui; API-only otherwise.
	surface := "API only (build with -tags webui to embed the UI)"
	if h := webui.Handler(); h != nil {
		mux.Handle("/", h)
		surface = "UI + API"
	}

	addr := ":8080"
	fmt.Printf("listening on %s  —  %s\n", addr, surface)
	log.Fatal(http.ListenAndServe(addr, mux))
}
