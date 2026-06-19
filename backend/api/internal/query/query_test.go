package query

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/ingest"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

func index(t *testing.T) (model.Runtime, storage.Store) {
	t.Helper()
	ctx := context.Background()
	rt := model.NewStub()
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	if _, err := ingest.Ingest(ctx, p, rt, st, repos); err != nil {
		t.Fatal(err)
	}
	return rt, st
}

func TestAnswerGroundedHasCitations(t *testing.T) {
	rt, st := index(t)
	ans, err := Answer(context.Background(), "how do we rotate service tokens", rt, st, storage.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if !ans.Grounded {
		t.Fatal("expected a grounded answer")
	}
	if len(ans.Citations) == 0 {
		t.Fatal("grounded answer must carry citations")
	}
	if ans.Text == "" {
		t.Fatal("grounded answer must have text")
	}
}

func TestAnswerNotGroundedWhenNothingRetrievable(t *testing.T) {
	// empty index -> no hits -> not grounded (the deterministic stub always
	// produces *some* cosine, so "no match" is modelled as nothing to retrieve).
	rt := model.NewStub()
	st := storage.NewMemory()
	ans, err := Answer(context.Background(), "how do we rotate service tokens", rt, st, storage.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if ans.Grounded {
		t.Fatal("empty index must not produce a grounded answer")
	}
	if len(ans.Citations) != 0 {
		t.Fatal("ungrounded answer must not cite")
	}
}

func TestAnswerRespectsACLFilter(t *testing.T) {
	rt, st := index(t)
	// scoped to platform-core only -> billing must not appear in citations.
	ans, _ := Answer(context.Background(), "tokens", rt, st, storage.Filter{Repos: []string{"github:acme/platform-core"}})
	for _, c := range ans.Citations {
		if c.Repo.Slug() == "github:acme/billing-service" {
			t.Fatal("ACL leak: cited a repo outside the filter")
		}
	}
	_ = core.Answer{}
}
