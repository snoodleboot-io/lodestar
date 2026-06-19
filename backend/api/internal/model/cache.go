package model

import (
	"context"
	"sync"
)

// Caching wraps a Runtime and memoises embeddings by text (LDS-45). Embeddings are
// pure functions of (model, text), so re-embedding identical chunks across syncs
// or repeated queries is wasted work — and, against a paid endpoint, wasted money.
type Caching struct {
	rt  Runtime
	mu  sync.Mutex
	emb map[string][]float32
}

func NewCaching(rt Runtime) *Caching {
	return &Caching{rt: rt, emb: map[string][]float32{}}
}

func (c *Caching) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	var miss []string
	var missIdx []int
	c.mu.Lock()
	for i, t := range texts {
		if v, ok := c.emb[t]; ok {
			out[i] = v
		} else {
			miss = append(miss, t)
			missIdx = append(missIdx, i)
		}
	}
	c.mu.Unlock()
	if len(miss) > 0 {
		fresh, err := c.rt.Embed(ctx, miss)
		if err != nil {
			return nil, err
		}
		c.mu.Lock()
		for j, idx := range missIdx {
			out[idx] = fresh[j]
			c.emb[miss[j]] = fresh[j]
		}
		c.mu.Unlock()
	}
	return out, nil
}

func (c *Caching) Rerank(ctx context.Context, q string, docs []string) ([]int, error) {
	return c.rt.Rerank(ctx, q, docs)
}
func (c *Caching) Generate(ctx context.Context, prompt string) (string, error) {
	return c.rt.Generate(ctx, prompt)
}
func (c *Caching) Dim() int { return c.rt.Dim() }
