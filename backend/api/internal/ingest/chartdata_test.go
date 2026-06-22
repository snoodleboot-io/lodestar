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

	// Constellations = indexed repos. ops-notes was quarantined out, so 2 remain.
	full := storage.Filter{}
	rs, _ := ls.Repos(ctx, full)
	if len(rs) != 2 {
		t.Fatalf("constellations = %d, want 2 (ops-notes quarantined out)", len(rs))
	}

	// Stars + brightness: each repo's docs, classified by freshness.
	got := map[string]freshness.State{}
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
			got[r.Name] = state
			t.Logf("star  %-16s %-28s brightness=%s", r.Name, path, state)
		}
	}
	if got["platform-core"] != freshness.Fresh {
		t.Errorf("platform-core star = %s, want fresh (bright)", got["platform-core"])
	}
	if got["billing-service"] != freshness.Stale {
		t.Errorf("billing-service star = %s, want stale (dim)", got["billing-service"])
	}

	// Occluded stars = the secret scan's quarantine list.
	if len(rep.Quarantined) != 1 || rep.Quarantined[0].Repo != "github:acme/ops-notes" {
		t.Fatalf("occluded stars = %+v, want one for ops-notes", rep.Quarantined)
	}
	t.Logf("occluded  %s/%s  rule=%s", rep.Quarantined[0].Repo, rep.Quarantined[0].Path, rep.Quarantined[0].Rule)

	// The chart changes with ACL: a public-only principal sees no constellations,
	// because every sample repo is internal/private (fail closed).
	pub, _ := ls.Repos(ctx, storage.Filter{Visibilities: []core.Visibility{core.Public}})
	if len(pub) != 0 {
		t.Errorf("public-only principal should see 0 constellations, got %d", len(pub))
	}
	t.Logf("ACL: full principal sees %d constellations, public-only sees %d", len(rs), len(pub))
}
