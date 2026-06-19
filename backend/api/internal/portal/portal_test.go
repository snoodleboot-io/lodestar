package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/chunk"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

func buildAPI(t *testing.T) *API {
	t.Helper()
	ctx := context.Background()
	rt := model.NewStub()
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	for _, r := range repos {
		docs, _ := p.FetchDocs(ctx, r)
		for _, d := range docs {
			cs := chunk.Chunk(d)
			tx := make([]string, len(cs))
			for i, c := range cs {
				tx[i] = c.Content
			}
			vs, _ := rt.Embed(ctx, tx)
			for i := range cs {
				cs[i].Embedding = vs[i]
			}
			_ = st.Upsert(ctx, cs)
		}
	}
	return &API{RT: rt, Store: st, Principal: func(*http.Request) acl.Principal {
		return acl.Principal{ID: "dev", AllowRepos: []string{"github:acme/platform-core", "github:acme/billing-service"}}
	}}
}

func TestPortalReposAndSearch(t *testing.T) {
	srv := httptest.NewServer(buildAPI(t).Routes())
	defer srv.Close()

	resp, _ := http.Get(srv.URL + "/api/repos")
	var rr struct {
		Repos []storage.RepoInfo `json:"repos"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&rr)
	if len(rr.Repos) < 2 {
		t.Fatalf("expected >=2 repos, got %d", len(rr.Repos))
	}

	resp2, _ := http.Get(srv.URL + "/api/search?q=rotate+service+tokens")
	var sr struct {
		Results []map[string]any `json:"results"`
	}
	_ = json.NewDecoder(resp2.Body).Decode(&sr)
	if len(sr.Results) == 0 {
		t.Fatal("search returned no results")
	}
}

func TestResolveLinksRewritesCrossRepo(t *testing.T) {
	known := func(s string) bool { return s == "github:acme/billing-service" }
	in := "See [usage](github:acme/billing-service/docs/USAGE.md) and [ext](https://example.com)."
	out := ResolveLinks(in, "github:acme/platform-core", known)
	if out == in {
		t.Fatal("cross-repo link was not rewritten")
	}
	if !contains(out, "/portal?repo=github:acme/billing-service&path=docs/USAGE.md") {
		t.Fatalf("unexpected rewrite: %s", out)
	}
	if !contains(out, "https://example.com") {
		t.Fatal("external link should be left untouched")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
