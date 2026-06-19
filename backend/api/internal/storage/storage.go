// Package storage is the storage seam (ADR-003 / LDS-2). The memory backend here
// proves the interface; lanes add pgvector (LDS-37) and sqlite-vec behind it. (Frozen contract.)
package storage

import (
	"context"

	"github.com/yourorg/lodestar/internal/core"
)

// Filter applies at query time. Visibilities is the ACL hook (LDS-8 / LDS-38).
type Filter struct {
	Visibilities []core.Visibility
	Repos        []string
}

func (f Filter) allowRepo(slug string) bool {
	if len(f.Repos) == 0 {
		return true
	}
	for _, r := range f.Repos {
		if r == slug {
			return true
		}
	}
	return false
}

func (f Filter) allowVis(v core.Visibility) bool {
	if len(f.Visibilities) == 0 {
		return true
	}
	for _, a := range f.Visibilities {
		if a == v {
			return true
		}
	}
	return false
}

type Store interface {
	Upsert(ctx context.Context, chunks []core.Chunk) error
	Search(ctx context.Context, embedding []float32, k int, f Filter) ([]core.ScoredChunk, error)
	Count(ctx context.Context) (int, error)
}
