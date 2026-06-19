package query

import (
	"context"
	"sort"

	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

const rrfC = 60.0

// Retrieve runs dense + (optional) keyword retrieval, fuses with reciprocal-rank
// fusion (LDS-15), reranks via the runtime, then applies MMR for diversity
// (LDS-16). Returns the fused hits and the best *dense cosine* score, which the
// caller uses for the grounding decision (RRF scores aren't calibrated for that).
func Retrieve(ctx context.Context, q string, qv []float32, rt model.Runtime, st storage.Store, k int, f storage.Filter) ([]core.ScoredChunk, float64, error) {
	dense, err := st.Search(ctx, qv, k*3, f)
	if err != nil {
		return nil, 0, err
	}
	denseTop := 0.0
	if len(dense) > 0 {
		denseTop = dense[0].Score
	}

	fused := dense
	if ks, ok := st.(storage.KeywordSearcher); ok {
		if kw, kerr := ks.Keyword(ctx, q, k*3, f); kerr == nil && len(kw) > 0 {
			fused = rrf(dense, kw)
		}
	}

	if len(fused) > 1 {
		docs := make([]string, len(fused))
		for i, h := range fused {
			docs[i] = h.Chunk.Content
		}
		if order, rerr := rt.Rerank(ctx, q, docs); rerr == nil && len(order) == len(fused) {
			reordered := make([]core.ScoredChunk, len(fused))
			for i, idx := range order {
				reordered[i] = fused[idx]
			}
			fused = reordered
		}
	}

	return mmr(qv, fused, k, 0.7), denseTop, nil
}

// rrf merges ranked lists by reciprocal rank.
func rrf(lists ...[]core.ScoredChunk) []core.ScoredChunk {
	score := map[string]float64{}
	keep := map[string]core.ScoredChunk{}
	for _, list := range lists {
		for rank, sc := range list {
			score[sc.Chunk.ID] += 1.0 / (rrfC + float64(rank+1))
			keep[sc.Chunk.ID] = sc
		}
	}
	out := make([]core.ScoredChunk, 0, len(score))
	for id, s := range score {
		c := keep[id]
		c.Score = s
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

// mmr greedily selects for relevance while penalising redundancy (LDS-16).
func mmr(q []float32, cands []core.ScoredChunk, k int, lambda float64) []core.ScoredChunk {
	if k <= 0 || len(cands) <= 1 || len(cands[0].Chunk.Embedding) == 0 {
		if k > 0 && len(cands) > k {
			return cands[:k]
		}
		return cands
	}
	used := make(map[string]bool, len(cands))
	var sel []core.ScoredChunk
	for len(sel) < k && len(sel) < len(cands) {
		best, bestScore := -1, -1e18
		for i, c := range cands {
			if used[c.Chunk.ID] {
				continue
			}
			rel := dot(q, c.Chunk.Embedding)
			div := 0.0
			for _, s := range sel {
				if d := dot(c.Chunk.Embedding, s.Chunk.Embedding); d > div {
					div = d
				}
			}
			if sc := lambda*rel - (1-lambda)*div; sc > bestScore {
				bestScore, best = sc, i
			}
		}
		if best < 0 {
			break
		}
		used[cands[best].Chunk.ID] = true
		sel = append(sel, cands[best])
	}
	return sel
}

func dot(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}
	var s float64
	for i := range a {
		s += float64(a[i]) * float64(b[i])
	}
	return s
}
