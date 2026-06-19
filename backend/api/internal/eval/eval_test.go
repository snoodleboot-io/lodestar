package eval

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/chunk"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

func TestGoldenSetRetrievesExpectedRepos(t *testing.T) {
	ctx := context.Background()
	rt := model.NewStub()
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	for _, r := range repos {
		docs, _ := p.FetchDocs(ctx, r)
		for _, d := range docs {
			cs := chunk.Chunk(d)
			texts := make([]string, len(cs))
			for i, c := range cs {
				texts[i] = c.Content
			}
			vs, _ := rt.Embed(ctx, texts)
			for i := range cs {
				cs[i].Embedding = vs[i]
			}
			_ = st.Upsert(ctx, cs)
		}
	}
	rep, err := Run(ctx, rt, st, 3, Golden())
	if err != nil {
		t.Fatal(err)
	}
	// sanity floor: the stub is only lexical, but the golden set is worded to hit.
	if rep.HitRate < 1.0 {
		t.Fatalf("hit rate should be 1.0 on the golden set, got %.2f", rep.HitRate)
	}
	if rep.MeanRecall < 0.66 {
		t.Fatalf("mean recall too low: %.2f", rep.MeanRecall)
	}
}
