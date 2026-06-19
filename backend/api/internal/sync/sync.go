// Package sync does incremental re-indexing (LDS-17): diff the docs currently
// indexed against what the provider now has, then re-embed only what changed and
// delete what's gone — instead of re-ingesting the whole repo every time.
package sync

import (
	"context"

	"github.com/yourorg/lodestar/internal/chunk"
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/scan"
)

// Index is the slice of the store incremental sync needs.
type Index interface {
	Upsert(ctx context.Context, chunks []core.Chunk) error
	DocCommits(slug string) map[string]string
	DeleteDoc(slug, path string) int
}

type Result struct {
	Changed     int
	Removed     int
	Quarantined int
}

// Diff compares indexed (path->commit) against freshly fetched docs.
// changed = new or commit-differs; removed = indexed paths no longer fetched.
func Diff(indexed map[string]string, fetched []core.Document) (changed []core.Document, removed []string) {
	seen := map[string]bool{}
	for _, d := range fetched {
		seen[d.Path] = true
		if cur, ok := indexed[d.Path]; !ok || cur != d.Commit {
			changed = append(changed, d)
		}
	}
	for path := range indexed {
		if !seen[path] {
			removed = append(removed, path)
		}
	}
	return changed, removed
}

// Run applies an incremental sync for one repo against its freshly fetched docs.
func Run(ctx context.Context, idx Index, rt model.Runtime, slug string, fetched []core.Document) (Result, error) {
	var res Result
	changed, removed := Diff(idx.DocCommits(slug), fetched)

	for _, path := range removed {
		idx.DeleteDoc(slug, path)
		res.Removed++
	}
	for _, doc := range changed {
		if findings := scan.Scan(doc.Content); len(findings) > 0 {
			idx.DeleteDoc(slug, doc.Path) // a doc that gained a secret is pulled
			res.Quarantined++
			continue
		}
		idx.DeleteDoc(slug, doc.Path) // replace prior chunks for this path
		chunks := chunk.Chunk(doc)
		if len(chunks) == 0 {
			continue
		}
		texts := make([]string, len(chunks))
		for i, c := range chunks {
			texts[i] = c.Content
		}
		vecs, err := rt.Embed(ctx, texts)
		if err != nil {
			return res, err
		}
		for i := range chunks {
			chunks[i].Embedding = vecs[i]
		}
		if err := idx.Upsert(ctx, chunks); err != nil {
			return res, err
		}
		res.Changed++
	}
	return res, nil
}
