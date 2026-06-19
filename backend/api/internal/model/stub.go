package model

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
)

// Stub is an offline, deterministic Runtime used by the walking skeleton and
// tests. Embeddings are L2-normalised bag-of-words vectors, so cosine similarity
// reflects real lexical overlap. REPLACE with a real HTTP runtime client.
type Stub struct{ D int }

func NewStub() *Stub { return &Stub{D: 128} }

func (s *Stub) Dim() int { return s.D }

func (s *Stub) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, t := range texts {
		v := make([]float32, s.D)
		for _, tok := range tokenize(t) {
			h := fnv.New32a()
			h.Write([]byte(tok))
			v[int(h.Sum32())%s.D]++
		}
		var n float64
		for _, x := range v {
			n += float64(x) * float64(x)
		}
		n = math.Sqrt(n)
		if n > 0 {
			for j := range v {
				v[j] = float32(float64(v[j]) / n)
			}
		}
		out[i] = v
	}
	return out, nil
}

func (s *Stub) Rerank(_ context.Context, query string, docs []string) ([]int, error) {
	return lexicalRerank(query, docs), nil
}

func (s *Stub) Generate(_ context.Context, prompt string) (string, error) {
	const marker = "CONTEXT:\n"
	i := strings.Index(prompt, marker)
	if i < 0 {
		return "No grounded answer.", nil
	}
	var picked []string
	for _, l := range strings.Split(prompt[i+len(marker):], "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			picked = append(picked, l)
			if len(picked) == 2 {
				break
			}
		}
	}
	if len(picked) == 0 {
		return "No grounded answer.", nil
	}
	return "Based on your documentation: " + strings.Join(picked, " "), nil
}

// lexicalRerank orders docs best-first by word overlap with the query. Shared by
// the Stub and used as the HTTP runtime's fallback until a real reranker is wired.
func lexicalRerank(query string, docs []string) []int {
	q := map[string]bool{}
	for _, t := range tokenize(query) {
		q[t] = true
	}
	type sc struct{ i, n int }
	scored := make([]sc, len(docs))
	for i, d := range docs {
		n := 0
		for _, t := range tokenize(d) {
			if q[t] {
				n++
			}
		}
		scored[i] = sc{i, n}
	}
	for a := 1; a < len(scored); a++ {
		for b := a; b > 0 && scored[b].n > scored[b-1].n; b-- {
			scored[b], scored[b-1] = scored[b-1], scored[b]
		}
	}
	idx := make([]int, len(scored))
	for i, s := range scored {
		idx[i] = s.i
	}
	return idx
}

func tokenize(s string) []string {
	var out []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			out = append(out, strings.ToLower(b.String()))
			b.Reset()
		}
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return out
}
