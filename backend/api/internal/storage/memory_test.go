package storage

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
)

func mk(repo, vis string) core.Chunk {
	return core.Chunk{
		ID:         repo + "#0",
		Repo:       core.Repo{Provider: core.GitHub, Owner: "acme", Name: repo, Visibility: core.Visibility(vis)},
		Content:    "content of " + repo,
		Visibility: core.Visibility(vis),
		Embedding:  []float32{1, 0, 0},
	}
}

func TestSearchAppliesRepoAllowlist(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	_ = m.Upsert(ctx, []core.Chunk{mk("platform-core", "internal"), mk("billing-service", "private")})

	// T4: restrict to platform-core only — directly via Search, no handler.
	res, _ := m.Search(ctx, []float32{1, 0, 0}, 10, Filter{Repos: []string{"github:acme/platform-core"}})
	if len(res) != 1 {
		t.Fatalf("want 1 result, got %d", len(res))
	}
	// T1: the forbidden repo must never appear.
	if res[0].Chunk.Repo.Name == "billing-service" {
		t.Fatal("leaked a chunk from a repo outside the allowlist")
	}
}

func TestSearchPublicOnlyFailsClosed(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	_ = m.Upsert(ctx, []core.Chunk{mk("a", "internal"), mk("b", "private")})
	res, _ := m.Search(ctx, []float32{1, 0, 0}, 10, Filter{Visibilities: []core.Visibility{core.Public}})
	if len(res) != 0 {
		t.Fatalf("anonymous principal should see no internal/private chunks, got %d", len(res))
	}
}
