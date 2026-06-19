package storage

import (
	"context"
	"sort"

	"github.com/yourorg/lodestar/internal/core"
)

// Memory is an in-process Store with brute-force cosine search.
type Memory struct{ chunks []core.Chunk }

func NewMemory() *Memory { return &Memory{} }

func (m *Memory) Upsert(_ context.Context, chunks []core.Chunk) error {
	byID := map[string]int{}
	for i, c := range m.chunks {
		byID[c.ID] = i
	}
	for _, c := range chunks {
		if i, ok := byID[c.ID]; ok {
			m.chunks[i] = c
		} else {
			m.chunks = append(m.chunks, c)
		}
	}
	return nil
}

func (m *Memory) Count(_ context.Context) (int, error) { return len(m.chunks), nil }

func (m *Memory) Search(_ context.Context, q []float32, k int, f Filter) ([]core.ScoredChunk, error) {
	var res []core.ScoredChunk
	for _, c := range m.chunks {
		if !f.allowVis(c.Visibility) || !f.allowRepo(c.Repo.Slug()) {
			continue
		}
		res = append(res, core.ScoredChunk{Chunk: c, Score: cosine(q, c.Embedding)})
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Score > res[j].Score })
	if k > 0 && len(res) > k {
		res = res[:k]
	}
	return res, nil
}

func cosine(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot
}
