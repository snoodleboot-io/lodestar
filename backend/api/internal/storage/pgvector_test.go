//go:build pgvector

package storage

import (
	"context"
	"os"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
)

// pgvector integration test (LDS-37). Gated on LODESTAR_PG_DSN so it only runs
// against a real Postgres+vector instance:
//
//	docker run -d --rm -e POSTGRES_PASSWORD=lodestar -p 5432:5432 pgvector/pgvector:pg16
//	LODESTAR_PG_DSN='postgres://postgres:lodestar@localhost:5432/postgres?sslmode=disable' \
//	  go test -tags pgvector ./internal/storage/ -run TestPgVector
//
// It mirrors the memory-store ACL tests so the backends prove the same contract.
func pgChunk(repo, vis string) core.Chunk {
	return core.Chunk{
		ID:         repo + "#0",
		Repo:       core.Repo{Provider: core.GitHub, Owner: "acme", Name: repo, Visibility: core.Visibility(vis)},
		Content:    "content of " + repo,
		Visibility: core.Visibility(vis),
		Embedding:  []float32{1, 0, 0},
	}
}

func openTestPg(t *testing.T) *PgVector {
	t.Helper()
	dsn := os.Getenv("LODESTAR_PG_DSN")
	if dsn == "" {
		t.Skip("set LODESTAR_PG_DSN to run the pgvector integration test")
	}
	ctx := context.Background()
	pg, err := OpenPgVector(ctx, dsn, 3)
	if err != nil {
		t.Fatalf("OpenPgVector: %v", err)
	}
	// Clean slate so reruns are deterministic.
	if _, err := pg.pool.Exec(ctx, `TRUNCATE chunks`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return pg
}

func TestPgVectorRepoAllowlist(t *testing.T) {
	ctx := context.Background()
	pg := openTestPg(t)
	if err := pg.Upsert(ctx, []core.Chunk{pgChunk("platform-core", "internal"), pgChunk("billing-service", "private")}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if n, _ := pg.Count(ctx); n != 2 {
		t.Fatalf("Count=%d, want 2", n)
	}
	res, err := pg.Search(ctx, []float32{1, 0, 0}, 10, Filter{Repos: []string{"github:acme/platform-core"}})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("want 1 result, got %d", len(res))
	}
	if res[0].Chunk.Repo.Name == "billing-service" {
		t.Fatal("leaked a chunk from a repo outside the allowlist")
	}
}

func TestPgVectorPublicOnlyFailsClosed(t *testing.T) {
	ctx := context.Background()
	pg := openTestPg(t)
	if err := pg.Upsert(ctx, []core.Chunk{pgChunk("a", "internal"), pgChunk("b", "private")}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	res, err := pg.Search(ctx, []float32{1, 0, 0}, 10, Filter{Visibilities: []core.Visibility{core.Public}})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("anonymous principal should see no internal/private chunks, got %d", len(res))
	}
}
