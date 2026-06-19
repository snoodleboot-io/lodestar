// Package ingest wires the spine: discover -> fetch -> scan -> chunk -> embed ->
// store (ADR / LDS-9). It depends only on the seam interfaces, so swapping any
// implementation (real provider, sqlite-vec, HTTP runtime) needs no change here.
package ingest

import (
	"context"

	"github.com/yourorg/lodestar/internal/chunk"
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/scan"
	"github.com/yourorg/lodestar/internal/storage"
)

type Report struct {
	Repos       int
	Docs        int
	Chunks      int
	Quarantined []Quarantine
}

type Quarantine struct {
	Repo string
	Path string
	Rule string
}

func Ingest(ctx context.Context, p provider.Provider, rt model.Runtime, st storage.Store, repos []core.Repo) (Report, error) {
	var rep Report
	for _, repo := range repos {
		rep.Repos++
		docs, err := p.FetchDocs(ctx, repo)
		if err != nil {
			return rep, err
		}
		for _, doc := range docs {
			rep.Docs++
			if findings := scan.Scan(doc.Content); len(findings) > 0 {
				rep.Quarantined = append(rep.Quarantined, Quarantine{repo.Slug(), doc.Path, findings[0].Rule})
				continue // never index a doc with a secret
			}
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
				return rep, err
			}
			for i := range chunks {
				chunks[i].Embedding = vecs[i]
			}
			if err := st.Upsert(ctx, chunks); err != nil {
				return rep, err
			}
			rep.Chunks += len(chunks)
		}
	}
	return rep, nil
}
