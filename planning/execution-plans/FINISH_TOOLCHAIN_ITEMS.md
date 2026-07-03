# Execution Plan — Finish Toolchain / Service-Gated Items

**Branch:** `feat/LDS-finish-toolchain-items`
**Session:** `session_20260619_050c48b4`
**Owner mode:** orchestrator
**Date:** 2026-06-19

## Goal

Take every item in [`planning/lodestar-LOCAL-TODO.md`](../lodestar-LOCAL-TODO.md) from
"written but not build-verified" to "green where this environment allows," and clearly
record what remains externally blocked.

## Environment facts (probed)

- `go build ./...` + `go test ./...` — green. LDS-9/10/11 already implemented in-memory
  (wave-status `R` chips are stale).
- Network: **available** (`go get` works). gcc: **present** (CGO ok). docker: **present**.
  node: **present** (v21). helm: **missing**. wails: **missing**.

## Waves

### Wave 1 — Go deps + tagged compiles (serial; all touch go.mod)
1. **LDS-2 sqlite-vec** — `go get github.com/mattn/go-sqlite3`; `CGO_ENABLED=1 go build -tags sqlitevec ./...`.
   Runtime: needs the sqlite-vec loadable extension (deferred; document).
2. **LDS-37 pgvector** — `go get github.com/jackc/pgx/v5`; `go build -tags pgvector ./...`.
3. **LDS-6 go-git multi-provider** — generalize the clone path. Extract the generic
   git-over-HTTPS markdown walk into a shared `cloneMarkdownDocs(ctx, url, cred)` (gitclone tag),
   and implement `FetchDocs` for GitLab / Bitbucket / Gitea / Azure DevOps (today `errCloneNotImpl`).
   `go get go-git`; `go build -tags gitclone ./...`.
4. **MCP wire transport** — bind stdio/HTTP JSON-RPC to an MCP SDK over the existing
   `Dispatch`. One module dep; behind a tag/cmd so default build stays clean.

### Wave 2 — Local-docker runtime validation (after Wave 1)
5. **LDS-37 runtime** — `docker run` Postgres+pgvector, `CREATE EXTENSION vector`,
   `LODESTAR_PG_DSN=…`, run the pgvector integration path.
6. **LDS-40 docker-compose** — `docker compose up --build`; smoke the stack.

### Wave 3 — Install-gated (parallel; isolated dirs)
7. **LDS-41 Helm** — install helm, `helm lint deploy/helm/lodestar`, template render.
8. **LDS-42 Wails** — install wails CLI + native deps; build UI into embed dir; `wails build -tags wails`.
   (High risk: needs webkit2gtk; may remain blocked — document outcome.)
9. **LDS-13 embedding bake-off** — stand up stub embedding endpoints, build an index per model,
   run `eval.Compare`, record recall@k / nDCG. (Real models deferred; harness proven with stubs.)

## Invariant

Default `go build ./...` and `go test ./...` MUST stay green at every step (tagged code is
behind build tags; new deps must not leak into the default build graph).

## Per-ticket flow (project convention)

feature-planning → incremental-implementation → test-coverage-categories →
post-implementation-checklist; enforcement/review before integration.

## Status log (final — 2026-06-19)

- [x] LDS-2  sqlite-vec compiles (`CGO_ENABLED=1 -tags sqlitevec`); extension load = runtime-needed
- [x] LDS-37 pgvector compiles **and runtime-validated** vs dockerized pgvector
- [x] LDS-6  multi-provider clone generalised (shared `cloneMarkdownDocs`) + builds/vets/tests `-tags gitclone`
- [x] MCP    stdio JSON-RPC transport wired (+ tests, `mcp-serve` cmd); no new dep
- [x] LDS-40 docker-compose: config + clean-container build + image serves `/healthz`,`/query`
- [x] LDS-41 helm lint passes; template renders
- [x] LDS-13 bake-off over real HTTP endpoints + nDCG@k added to harness
- [ ] LDS-42 wails — **BLOCKED**: webkit2gtk dev lib (needs root) + no frontend build system

Default `go build ./...` + `go test ./...` green; all tagged builds compile.
External deps added (tag-only, all `// indirect`): go-sqlite3, pgx/v5, go-git/v5.
