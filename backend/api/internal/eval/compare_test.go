package eval_test

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yourorg/lodestar/internal/eval"
	"github.com/yourorg/lodestar/internal/ingest"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

// This is the LDS-13 bake-off executed against real (OpenAI-compatible) HTTP
// embedding endpoints — the piece eval.Compare needs that the offline stub can't
// provide. Two stub "models" of differing quality stand in for BGE-M3 /
// Qwen3-Embedding / voyage-code-3; swap their URLs for real endpoints to run the
// production bake-off. The harness must rank the stronger model higher on
// recall@k and nDCG.

// embedFunc turns a text into a fixed-dim vector.
type embedFunc func(text string) []float32

// embeddingServer serves an OpenAI-compatible /embeddings endpoint backed by fn.
func embeddingServer(fn embedFunc) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		var out struct {
			Data []struct {
				Embedding []float32 `json:"embedding"`
			} `json:"data"`
		}
		for _, in := range req.Input {
			out.Data = append(out.Data, struct {
				Embedding []float32 `json:"embedding"`
			}{Embedding: fn(in)})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}))
}

func tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
}

func bucket(s string, dim int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return int(h.Sum32()) % dim
}

func normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	n := float32(math.Sqrt(sum))
	for i := range v {
		v[i] /= n
	}
	return v
}

// strongEmbed: bag-of-words token hashing — real sub-document lexical signal.
func strongEmbed(text string) []float32 {
	const dim = 256
	v := make([]float32, dim)
	for _, tok := range tokenize(text) {
		v[bucket(tok, dim)]++
	}
	return normalize(v)
}

// weakEmbed: hashes the whole string into a single bucket, so only identical
// texts align. A query never matches a chunk verbatim -> poor retrieval. Stands
// in for an ill-suited embedding model.
func weakEmbed(text string) []float32 {
	const dim = 64
	v := make([]float32, dim)
	v[bucket(strings.ToLower(strings.TrimSpace(text)), dim)] = 1
	return normalize(v)
}

func buildCandidate(t *testing.T, name string, fn embedFunc) eval.Candidate {
	t.Helper()
	ctx := context.Background()
	srv := embeddingServer(fn)
	t.Cleanup(srv.Close)

	rt := model.NewHTTP(srv.URL, name)
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, err := p.ListRepos(ctx, "acme")
	if err != nil {
		t.Fatalf("ListRepos: %v", err)
	}
	if _, err := ingest.Ingest(ctx, p, rt, st, repos); err != nil {
		t.Fatalf("ingest for %s: %v", name, err)
	}
	return eval.Candidate{Name: name, RT: rt, Store: st}
}

func TestBakeOffRanksStrongerModelHigher(t *testing.T) {
	ctx := context.Background()
	cands := []eval.Candidate{
		buildCandidate(t, "bow-256-strong", strongEmbed),
		buildCandidate(t, "whole-string-weak", weakEmbed),
	}

	rows, err := eval.Compare(ctx, cands, 3, eval.Golden())
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 rows, got %d", len(rows))
	}
	byName := map[string]eval.ComparisonRow{}
	for _, r := range rows {
		byName[r.Name] = r
		t.Logf("%-18s recall=%.3f nDCG=%.3f hit=%.3f", r.Name, r.MeanRecall, r.MeanNDCG, r.HitRate)
	}

	strong, weak := byName["bow-256-strong"], byName["whole-string-weak"]
	// With a tiny corpus, recall@3 saturates (both reach 1.0) — which is exactly
	// why the harness scores nDCG too: ranking quality is the discriminator that
	// recall alone misses. The stronger model must win on nDCG and not lose on recall.
	if !(strong.MeanNDCG > weak.MeanNDCG) {
		t.Errorf("strong nDCG %.3f should beat weak %.3f", strong.MeanNDCG, weak.MeanNDCG)
	}
	if strong.MeanRecall < weak.MeanRecall {
		t.Errorf("strong recall %.3f should not trail weak %.3f", strong.MeanRecall, weak.MeanRecall)
	}
	// Sanity: the strong model should actually rank the right repos first.
	if strong.MeanNDCG < 0.999 {
		t.Errorf("strong model nDCG %.3f — expected near-perfect ranking on the golden set", strong.MeanNDCG)
	}
}
