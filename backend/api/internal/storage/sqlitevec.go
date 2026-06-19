//go:build sqlitevec

// STATUS: INTERMEDIATE (LDS-2). Real, import-complete code; NOT build-verified in
// the dev sandbox (needs CGO, the sqlite-vec loadable extension, and module fetch).
// To complete & verify:
//   1) install the sqlite-vec extension; go get github.com/mattn/go-sqlite3
//   2) CGO_ENABLED=1 go build -tags 'sqlitevec' ./...
//   3) Dockerfile: switch the runtime base off distroless/static to a glibc base.
// Implements storage.Store on a sqlite-vec vec0 virtual table; honours the ACL
// repo allowlist + visibility filter exactly like Memory (ADR-0014).

package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"

	"github.com/yourorg/lodestar/internal/core"
)

type SQLiteVec struct {
	db  *sql.DB
	dim int
}

func OpenSQLiteVec(path string, dim int) (*SQLiteVec, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	// the host build must load the sqlite-vec extension (vec0).
	schema := []string{
		`CREATE TABLE IF NOT EXISTS chunks(
			id TEXT PRIMARY KEY, repo TEXT, path TEXT, commit_hash TEXT,
			heading_path TEXT, content TEXT, doc_type TEXT, tags TEXT,
			visibility TEXT, modified_at INTEGER)`,
		fmt.Sprintf(`CREATE VIRTUAL TABLE IF NOT EXISTS chunk_vec USING vec0(
			id TEXT PRIMARY KEY, embedding FLOAT[%d])`, dim),
	}
	for _, s := range schema {
		if _, err := db.Exec(s); err != nil {
			return nil, err
		}
	}
	return &SQLiteVec{db: db, dim: dim}, nil
}

func (s *SQLiteVec) Upsert(ctx context.Context, chunks []core.Chunk) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, c := range chunks {
		hp, _ := json.Marshal(c.HeadingPath)
		tg, _ := json.Marshal(c.Tags)
		if _, err := tx.ExecContext(ctx,
			`INSERT OR REPLACE INTO chunks VALUES(?,?,?,?,?,?,?,?,?,?)`,
			c.ID, c.Repo.Slug(), c.Path, c.Commit, string(hp), c.Content,
			string(c.DocType), string(tg), string(c.Visibility), c.ModifiedAt.Unix()); err != nil {
			tx.Rollback()
			return err
		}
		emb, _ := json.Marshal(c.Embedding)
		if _, err := tx.ExecContext(ctx,
			`INSERT OR REPLACE INTO chunk_vec(id, embedding) VALUES(?, ?)`,
			c.ID, string(emb)); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteVec) Count(ctx context.Context) (int, error) {
	var n int
	return n, s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM chunks`).Scan(&n)
}

func (s *SQLiteVec) Search(ctx context.Context, embedding []float32, k int, f Filter) ([]core.ScoredChunk, error) {
	emb, _ := json.Marshal(embedding)
	// k-NN via sqlite-vec, then apply the ACL/visibility filter in SQL.
	q := `SELECT c.id, c.repo, c.path, c.commit_hash, c.content, c.doc_type, c.visibility,
	             v.distance
	      FROM chunk_vec v JOIN chunks c ON c.id = v.id
	      WHERE v.embedding MATCH ? AND k = ?`
	args := []any{string(emb), k * 4}
	if len(f.Repos) > 0 {
		q += " AND c.repo IN (" + placeholders(len(f.Repos)) + ")"
		for _, r := range f.Repos {
			args = append(args, r)
		}
	}
	if len(f.Visibilities) > 0 {
		q += " AND c.visibility IN (" + placeholders(len(f.Visibilities)) + ")"
		for _, v := range f.Visibilities {
			args = append(args, string(v))
		}
	}
	q += " ORDER BY v.distance LIMIT ?"
	args = append(args, k)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ScoredChunk
	for rows.Next() {
		var id, repo, path, commit, content, docType, vis string
		var dist float64
		if err := rows.Scan(&id, &repo, &path, &commit, &content, &docType, &vis, &dist); err != nil {
			return nil, err
		}
		owner, name := splitSlug(repo)
		out = append(out, core.ScoredChunk{
			Score: 1 - dist, // cosine distance -> similarity
			Chunk: core.Chunk{
				ID: id, Path: path, Commit: commit, Content: content,
				DocType: core.DocType(docType), Visibility: core.Visibility(vis),
				Repo: core.Repo{Provider: core.GitHub, Owner: owner, Name: name, Visibility: core.Visibility(vis)},
			},
		})
	}
	return out, rows.Err()
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func splitSlug(slug string) (owner, name string) {
	// "github:acme/platform-core"
	if i := strings.IndexByte(slug, ':'); i >= 0 {
		slug = slug[i+1:]
	}
	if i := strings.IndexByte(slug, '/'); i >= 0 {
		return slug[:i], slug[i+1:]
	}
	return "", slug
}
