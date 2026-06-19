package mcp

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/acl"
	"github.com/yourorg/lodestar/internal/chunk"
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/storage"
)

func buildServer(t *testing.T) *Server {
	t.Helper()
	ctx := context.Background()
	rt := model.NewStub()
	st := storage.NewMemory()
	p := provider.NewSample()
	repos, _ := p.ListRepos(ctx, "acme")
	for _, r := range repos {
		docs, _ := p.FetchDocs(ctx, r)
		for _, d := range docs {
			cs := chunk.Chunk(d)
			tx := make([]string, len(cs))
			for i, c := range cs {
				tx[i] = c.Content
			}
			vs, _ := rt.Embed(ctx, tx)
			for i := range cs {
				cs[i].Embedding = vs[i]
			}
			_ = st.Upsert(ctx, cs)
		}
	}
	return &Server{
		RT: rt, Store: st,
		Resolve: func(id string) acl.Principal {
			if id == "alice" {
				return acl.Principal{ID: "alice", AllowRepos: []string{"github:acme/platform-core"}}
			}
			return acl.Anonymous()
		},
	}
}

func TestMCPSearchEnforcesACL(t *testing.T) {
	s := buildServer(t)
	ctx := context.Background()

	// alice may read platform-core only -> billing must never appear (T1 over MCP).
	res, err := s.Search(ctx, "alice", "how does the billing client use tokens", 6)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 {
		t.Fatal("expected platform-core results for alice")
	}
	for _, r := range res {
		if r.Repo == "github:acme/billing-service" {
			t.Fatal("ACL leak: MCP returned a repo alice cannot read")
		}
	}
}

func TestMCPAnonymousFailsClosed(t *testing.T) {
	s := buildServer(t)
	// unknown identity -> Anonymous -> public only; sample docs are internal/private.
	ans, err := s.Ask(context.Background(), "stranger", "how do we rotate tokens")
	if err != nil {
		t.Fatal(err)
	}
	if ans.Grounded {
		t.Fatal("anonymous MCP caller should get no grounded answer from non-public docs")
	}
}

func TestUsageDocsWeightedForAgents(t *testing.T) {
	hits := []core.ScoredChunk{
		{Score: 1.0, Chunk: core.Chunk{DocType: core.DocOther}},
		{Score: 1.0, Chunk: core.Chunk{DocType: core.DocUsage}},
	}
	weightForAgents(hits)
	if hits[1].Score <= hits[0].Score {
		t.Fatalf("usage doc should be boosted above generic: %.2f vs %.2f", hits[1].Score, hits[0].Score)
	}
}

func TestAuditFires(t *testing.T) {
	s := buildServer(t)
	var got AuditEvent
	s.Audit = func(e AuditEvent) { got = e }
	_, _ = s.Search(context.Background(), "alice", "tokens", 3)
	if got.Identity != "alice" || got.Tool != "search_docs" {
		t.Fatalf("audit not recorded: %+v", got)
	}
}
