package storage

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
)

func chunkAt(id, repo, path, vis string) core.Chunk {
	return core.Chunk{
		ID:         id,
		Repo:       core.Repo{Provider: core.GitHub, Owner: "acme", Name: repo, Visibility: core.Visibility(vis)},
		Path:       path,
		Content:    "x",
		Visibility: core.Visibility(vis),
		Embedding:  []float32{1, 0, 0},
	}
}

// DocPaths backs the portal tree: distinct paths for one repo, sorted, ACL-filtered.
func TestDocPathsDistinctSortedAndFiltered(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	_ = m.Upsert(ctx, []core.Chunk{
		chunkAt("pc#1", "platform-core", "docs/b.md", "internal"),
		chunkAt("pc#2", "platform-core", "docs/a.md", "internal"),
		chunkAt("pc#3", "platform-core", "docs/a.md", "internal"), // 2nd chunk, same path -> collapse
		chunkAt("bs#1", "billing-service", "docs/USAGE.md", "private"),
	})

	got, err := m.DocPaths(ctx, "github:acme/platform-core", Filter{})
	if err != nil {
		t.Fatalf("DocPaths: %v", err)
	}
	want := []string{"docs/a.md", "docs/b.md"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("DocPaths = %v, want %v (distinct + sorted)", got, want)
	}

	// A public-only principal must see none of platform-core's internal paths.
	pub, _ := m.DocPaths(ctx, "github:acme/platform-core", Filter{Visibilities: []core.Visibility{core.Public}})
	if len(pub) != 0 {
		t.Fatalf("public-only principal should see 0 paths, got %v", pub)
	}
}
