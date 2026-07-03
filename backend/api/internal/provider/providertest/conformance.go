// Package providertest holds the conformance suite every Provider must pass
// (LDS-30). Network-backed providers wire a fixture (httptest) and call this so
// adding a provider is "make the suite green".
package providertest

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/provider"
)

// RunConformance checks the Provider contract against a scope expected to list
// at least one repo (use a fixture server for network providers).
func RunConformance(t *testing.T, p provider.Provider, scope string) {
	t.Helper()
	ctx := context.Background()

	if p.Kind() == "" {
		t.Fatal("Kind() must be non-empty")
	}
	if err := p.Authenticate(ctx, provider.Credential{Kind: "none"}); err != nil {
		t.Fatalf("Authenticate with empty cred should not error: %v", err)
	}

	repos, err := p.ListRepos(ctx, scope)
	if err != nil {
		t.Fatalf("ListRepos(%q): %v", scope, err)
	}
	if len(repos) == 0 {
		t.Fatalf("ListRepos(%q) returned no repos", scope)
	}
	for _, r := range repos {
		// Provider must be set. (A provider may federate more than one source — the
		// Sample fixture spans github + gitlab — so we don't force Provider==Kind.)
		if r.Provider == "" {
			t.Errorf("repo %s: empty Provider", r.Name)
		}
		if r.Name == "" {
			t.Error("repo has empty Name")
		}
		if r.Visibility == "" {
			t.Errorf("repo %s: empty Visibility", r.Name)
		}
	}

	// FetchDocs must either return well-formed docs or a clean error (stub allowed).
	if docs, err := p.FetchDocs(ctx, repos[0]); err == nil {
		for _, d := range docs {
			if d.Path == "" || d.Content == "" {
				t.Errorf("FetchDocs returned a doc with empty Path/Content")
			}
		}
	}
}
