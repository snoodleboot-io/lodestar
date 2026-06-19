package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
)

func TestGitHubListReposMapsVisibilityAndSkipsArchived(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/orgs/acme/repos" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`[
			{"name":"platform-core","private":false,"default_branch":"main","archived":false,"owner":{"login":"Acme"}},
			{"name":"billing-service","private":true,"default_branch":"main","archived":false,"owner":{"login":"Acme"}},
			{"name":"legacy","private":false,"default_branch":"master","archived":true,"owner":{"login":"Acme"}}
		]`))
	}))
	defer srv.Close()

	g := NewGitHub()
	g.BaseURL = srv.URL
	_ = g.Authenticate(context.Background(), Credential{Kind: "pat", Secret: "x"})

	repos, err := g.ListRepos(context.Background(), "acme")
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Fatalf("want 2 repos (archived skipped), got %d", len(repos))
	}
	if repos[0].Visibility != core.Public || repos[1].Visibility != core.Private {
		t.Fatalf("visibility mapping wrong: %v / %v", repos[0].Visibility, repos[1].Visibility)
	}
	if repos[0].Owner != "acme" {
		t.Fatalf("owner should be normalised lowercase, got %q", repos[0].Owner)
	}
}
