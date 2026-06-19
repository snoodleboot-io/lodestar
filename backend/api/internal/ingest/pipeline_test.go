package ingest

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

func TestIngestPipelineQuarantinesSecretsAndIndexesRest(t *testing.T) {
	ctx := context.Background()
	p := provider.NewSample()
	rt := model.NewStub()
	st := storage.NewMemory()
	repos, _ := p.ListRepos(ctx, "acme")

	rep, err := Ingest(ctx, p, rt, st, repos)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Repos == 0 || rep.Docs == 0 || rep.Chunks == 0 {
		t.Fatalf("pipeline indexed nothing: %+v", rep)
	}
	// the planted AWS key doc must be quarantined, never embedded.
	if len(rep.Quarantined) == 0 {
		t.Fatal("expected the secret-bearing doc to be quarantined")
	}
	n, _ := st.Count(ctx)
	if n != rep.Chunks {
		t.Fatalf("store has %d chunks, report says %d", n, rep.Chunks)
	}
	for _, q := range rep.Quarantined {
		hits, _ := st.Search(ctx, []float32{1, 0, 0}, 50, storage.Filter{})
		for _, h := range hits {
			if h.Chunk.Repo.Slug() == q.Repo && h.Chunk.Path == q.Path {
				t.Fatalf("quarantined doc %s/%s leaked into the index", q.Repo, q.Path)
			}
		}
	}
}
