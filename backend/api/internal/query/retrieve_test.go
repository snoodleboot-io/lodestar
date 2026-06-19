package query

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

func TestKeywordFindsRareTermDenseMisses(t *testing.T) {
	ctx := context.Background()
	st := storage.NewMemory()
	// two chunks; the rare token "brokerctl" lives only in c1.
	mk := func(id, content string) core.Chunk {
		return core.Chunk{ID: id, Repo: core.Repo{Provider: core.GitHub, Owner: "acme", Name: "platform-core"},
			Content: content, Embedding: []float32{0, 0, 0}}
	}
	_ = st.Upsert(ctx, []core.Chunk{
		mk("c1", "Run brokerctl rotate to force an early token rotation."),
		mk("c2", "General notes about deployment and scaling."),
	})
	kw, err := st.Keyword(ctx, "brokerctl rotate", 5, storage.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(kw) == 0 || kw[0].Chunk.ID != "c1" {
		t.Fatalf("BM25 should rank c1 first for the rare term, got %+v", kw)
	}
}

type countingRT struct {
	*model.Stub
	calls int
}

func (c *countingRT) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	c.calls += len(texts)
	return c.Stub.Embed(ctx, texts)
}

func TestCachingRuntimeMemoisesEmbeddings(t *testing.T) {
	ctx := context.Background()
	base := &countingRT{Stub: model.NewStub()}
	c := model.NewCaching(base)
	_, _ = c.Embed(ctx, []string{"hello"})
	_, _ = c.Embed(ctx, []string{"hello"})
	if base.calls != 1 {
		t.Fatalf("identical text should embed once, underlying called %d times", base.calls)
	}
}
