package storage

import (
	"context"
	"math"
	"sort"
	"strings"

	"github.com/yourorg/lodestar/internal/core"
)

// KeywordSearcher is an optional Store capability (LDS-15). Stores that implement
// it enable hybrid dense+lexical retrieval; those that don't fall back to dense.
type KeywordSearcher interface {
	Keyword(ctx context.Context, query string, k int, f Filter) ([]core.ScoredChunk, error)
}

func ktok(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	}) {
		if len(w) > 1 {
			out = append(out, w)
		}
	}
	return out
}

// Keyword scores allowed chunks with BM25 over the query terms.
func (m *Memory) Keyword(_ context.Context, query string, k int, f Filter) ([]core.ScoredChunk, error) {
	const k1, b = 1.5, 0.75
	qterms := ktok(query)
	if len(qterms) == 0 {
		return nil, nil
	}
	type doc struct {
		c   core.Chunk
		tf  map[string]int
		len int
	}
	var docs []doc
	df := map[string]int{}
	totalLen := 0
	for _, c := range m.chunks {
		if !f.allowVis(c.Visibility) || !f.allowRepo(c.Repo.Slug()) {
			continue
		}
		tf := map[string]int{}
		toks := ktok(c.Content)
		for _, t := range toks {
			tf[t]++
		}
		for t := range tf {
			df[t]++
		}
		docs = append(docs, doc{c: c, tf: tf, len: len(toks)})
		totalLen += len(toks)
	}
	if len(docs) == 0 {
		return nil, nil
	}
	avgdl := float64(totalLen) / float64(len(docs))
	N := float64(len(docs))

	var res []core.ScoredChunk
	for _, d := range docs {
		var score float64
		for _, t := range qterms {
			tf := float64(d.tf[t])
			if tf == 0 {
				continue
			}
			idf := math.Log(1 + (N-float64(df[t])+0.5)/(float64(df[t])+0.5))
			score += idf * (tf * (k1 + 1)) / (tf + k1*(1-b+b*float64(d.len)/avgdl))
		}
		if score > 0 {
			res = append(res, core.ScoredChunk{Chunk: d.c, Score: score})
		}
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Score > res[j].Score })
	if k > 0 && len(res) > k {
		res = res[:k]
	}
	return res, nil
}
