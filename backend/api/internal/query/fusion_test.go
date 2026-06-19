package query

import (
	"testing"

	"github.com/yourorg/lodestar/internal/core"
)

func sc(id string, score float64, emb ...float32) core.ScoredChunk {
	return core.ScoredChunk{Score: score, Chunk: core.Chunk{ID: id, Embedding: emb}}
}

// LDS-16: RRF rewards items ranked highly in BOTH lists over an item topping only one.
func TestRRFRewardsAgreement(t *testing.T) {
	dense := []core.ScoredChunk{sc("a", 9), sc("b", 8), sc("c", 7)}
	kw := []core.ScoredChunk{sc("b", 9), sc("a", 8), sc("d", 7)}
	out := rrf(dense, kw)
	if len(out) != 4 {
		t.Fatalf("expected union of 4, got %d", len(out))
	}
	top2 := map[string]bool{out[0].Chunk.ID: true, out[1].Chunk.ID: true}
	if !top2["a"] || !top2["b"] {
		t.Fatalf("agreed items should rank top-2, got %s,%s", out[0].Chunk.ID, out[1].Chunk.ID)
	}
}

// LDS-16: the lambda knob trades relevance against diversity. Both runs pick the
// most-relevant x1 first; the second pick flips with lambda, proving the
// diversity penalty is real and tunable.
func TestMMRLambdaControlsDiversity(t *testing.T) {
	q := []float32{1, 0}
	cands := []core.ScoredChunk{
		sc("x1", 1.0, 1, 0),
		sc("x2", 0.99, 0.99, 0),
		sc("y", 0.0, 0, 1),
	}
	diverse := mmr(q, cands, 2, 0.2)
	if diverse[0].Chunk.ID != "x1" || diverse[1].Chunk.ID != "y" {
		t.Fatalf("low lambda should diversify (x1,y), got %s,%s", diverse[0].Chunk.ID, diverse[1].Chunk.ID)
	}
	relevant := mmr(q, cands, 2, 0.9)
	if relevant[1].Chunk.ID != "x2" {
		t.Fatalf("high lambda should keep the relevant near-dup x2, got %s", relevant[1].Chunk.ID)
	}
}
