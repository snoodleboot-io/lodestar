package ingest_test

import (
	"context"
	"testing"
	"time"

	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/freshness"
	"github.com/yourorg/lodestar/internal/ingest"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

// lister is the listing surface the desktop Chart() method type-asserts.
type lister interface {
	Repos(context.Context, storage.Filter) ([]storage.RepoInfo, error)
	Doc(context.Context, string, string, storage.Filter) ([]core.Chunk, error)
	DocPaths(context.Context, string, storage.Filter) ([]string, error)
}

// TestStarChartDataIsDerived proves the constellation view is data-driven, not a
// fixed picture: the number of constellations, the stars in each, their brightness
// (freshness), the occluded (quarantined) stars, and what's visible at all are all
// computed from the index + ACL — exactly what App.Chart returns to the UI.
func TestStarChartDataIsDerived(t *testing.T) {
	ctx := context.Background()
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	rep, err := ingest.Ingest(ctx, p, model.NewStub(), st, repos)
	if err != nil {
		t.Fatal(err)
	}
	var ls lister = st // *Memory satisfies the listing surface
	now := time.Now()

	// Constellations = indexed repos (the secret-bearing docs are quarantined out).
	full := storage.Filter{}
	rs, _ := ls.Repos(ctx, full)
	if len(rs) < 2 {
		t.Fatalf("constellations = %d, want >= 2", len(rs))
	}

	// Stars + brightness: classify every doc; the corpus must span the bands so the
	// brightness encoding is exercised.
	bands := map[freshness.State]int{}
	for _, r := range rs {
		paths, _ := ls.DocPaths(ctx, r.Slug, full)
		for _, path := range paths {
			chunks, _ := ls.Doc(ctx, r.Slug, path, full)
			var mod time.Time
			for _, c := range chunks {
				if c.ModifiedAt.After(mod) {
					mod = c.ModifiedAt
				}
			}
			state := freshness.Classify(mod, now)
			bands[state]++
			t.Logf("star  %-18s %-30s brightness=%s", r.Name, path, state)
		}
	}
	if bands[freshness.Fresh] == 0 || bands[freshness.Stale] == 0 {
		t.Errorf("corpus should span brightness bands, got %v", bands)
	}

	// Occluded stars = the secret scan's quarantine list; ops-notes must be in it.
	occludedOps := false
	for _, q := range rep.Quarantined {
		if q.Repo == "github:acme/ops-notes" {
			occludedOps = true
		}
		t.Logf("occluded  %s/%s  rule=%s", q.Repo, q.Path, q.Rule)
	}
	if !occludedOps {
		t.Fatalf("occluded stars = %+v, want one for ops-notes", rep.Quarantined)
	}

	// The chart changes with ACL: a public-only principal sees no constellations,
	// because every sample repo is internal/private (fail closed).
	pub, _ := ls.Repos(ctx, storage.Filter{Visibilities: []core.Visibility{core.Public}})
	if len(pub) != 0 {
		t.Errorf("public-only principal should see 0 constellations, got %d", len(pub))
	}
	t.Logf("ACL: full principal sees %d constellations, public-only sees %d", len(rs), len(pub))
}
