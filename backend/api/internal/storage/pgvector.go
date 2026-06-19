//go:build pgvector

// STATUS: INTERMEDIATE (LDS-37). Real, import-complete code; NOT build-verified in
// the dev sandbox (needs the pgx module + a Postgres with the vector extension).
// To complete & verify:
//   1) go get github.com/jackc/pgx/v5
//   2) Postgres with `CREATE EXTENSION vector;`
//   3) go build -tags pgvector ./...  ; set LODESTAR_PG_DSN
// Implements storage.Store; honours the ACL repo allowlist + visibility filter
// (ADR-0014). This is the cloud/enterprise backend.

package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yourorg/lodestar/internal/core"
)

type PgVector struct {
	pool *pgxpool.Pool
	dim  int
}

func OpenPgVector(ctx context.Context, dsn string, dim int) (*PgVector, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	ddl := fmt.Sprintf(`
		CREATE EXTENSION IF NOT EXISTS vector;
		CREATE TABLE IF NOT EXISTS chunks(
			id TEXT PRIMARY KEY, repo TEXT, path TEXT, commit_hash TEXT,
			content TEXT, doc_type TEXT, visibility TEXT,
			modified_at BIGINT, embedding vector(%d));
		CREATE INDEX IF NOT EXISTS chunks_repo_idx ON chunks(repo);`, dim)
	if _, err := pool.Exec(ctx, ddl); err != nil {
		return nil, err
	}
	return &PgVector{pool: pool, dim: dim}, nil
}

func (p *PgVector) Upsert(ctx context.Context, chunks []core.Chunk) error {
	batch := &pgx.Batch{}
	for _, c := range chunks {
		batch.Queue(`INSERT INTO chunks(id,repo,path,commit_hash,content,doc_type,visibility,modified_at,embedding)
		         VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
		         ON CONFLICT (id) DO UPDATE SET content=EXCLUDED.content, embedding=EXCLUDED.embedding`,
			c.ID, c.Repo.Slug(), c.Path, c.Commit, c.Content, string(c.DocType),
			string(c.Visibility), c.ModifiedAt.Unix(), vec(c.Embedding))
	}
	res := p.pool.SendBatch(ctx, batch)
	defer res.Close()
	for range chunks {
		if _, err := res.Exec(); err != nil {
			return err
		}
	}
	return nil
}

func (p *PgVector) Count(ctx context.Context) (int, error) {
	var n int
	return n, p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM chunks`).Scan(&n)
}

func (p *PgVector) Search(ctx context.Context, embedding []float32, k int, f Filter) ([]core.ScoredChunk, error) {
	q := `SELECT id, repo, path, commit_hash, content, doc_type, visibility,
	             1 - (embedding <=> $1) AS score
	      FROM chunks WHERE 1=1`
	args := []any{vec(embedding)}
	n := 1
	if len(f.Repos) > 0 {
		ph := make([]string, len(f.Repos))
		for i, r := range f.Repos {
			n++
			ph[i] = fmt.Sprintf("$%d", n)
			args = append(args, r)
		}
		q += " AND repo IN (" + strings.Join(ph, ",") + ")"
	}
	if len(f.Visibilities) > 0 {
		ph := make([]string, len(f.Visibilities))
		for i, v := range f.Visibilities {
			n++
			ph[i] = fmt.Sprintf("$%d", n)
			args = append(args, string(v))
		}
		q += " AND visibility IN (" + strings.Join(ph, ",") + ")"
	}
	n++
	q += fmt.Sprintf(" ORDER BY embedding <=> $1 LIMIT $%d", n)
	args = append(args, k)

	rows, err := p.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ScoredChunk
	for rows.Next() {
		var id, repo, path, commit, content, docType, vis string
		var score float64
		if err := rows.Scan(&id, &repo, &path, &commit, &content, &docType, &vis, &score); err != nil {
			return nil, err
		}
		owner, name := splitSlugPG(repo)
		out = append(out, core.ScoredChunk{
			Score: score,
			Chunk: core.Chunk{
				ID: id, Path: path, Commit: commit, Content: content,
				DocType: core.DocType(docType), Visibility: core.Visibility(vis),
				Repo: core.Repo{Provider: core.GitHub, Owner: owner, Name: name, Visibility: core.Visibility(vis)},
			},
		})
	}
	return out, rows.Err()
}

// vec renders a []float32 in pgvector's text input format: "[1,2,3]".
func vec(v []float32) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = fmt.Sprintf("%g", x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func splitSlugPG(slug string) (string, string) {
	if i := strings.IndexByte(slug, ':'); i >= 0 {
		slug = slug[i+1:]
	}
	if i := strings.IndexByte(slug, '/'); i >= 0 {
		return slug[:i], slug[i+1:]
	}
	return "", slug
}
