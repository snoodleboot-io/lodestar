package acl

import "testing"

func TestAnonymousFailsClosed(t *testing.T) {
	f := Anonymous().Filter()
	if len(f.Repos) != 0 || len(f.Visibilities) != 1 {
		t.Fatalf("anonymous must be public-only, got repos=%v vis=%v", f.Repos, f.Visibilities)
	}
}

func TestPrincipalAllowsOnlyGrantedRepos(t *testing.T) {
	f := Principal{ID: "alice", AllowRepos: []string{"github:acme/platform-core"}}.Filter()
	if len(f.Repos) != 1 || f.Repos[0] != "github:acme/platform-core" {
		t.Fatalf("expected single granted repo, got %v", f.Repos)
	}
}
