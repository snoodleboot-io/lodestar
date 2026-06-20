# Local TODO — toolchain/service-gated work

Status as of branch `feat/LDS-finish-toolchain-items` (2026-06-19).
The default `go build ./...` / `make ci` stays green throughout (tagged code is
behind build tags). Items below are marked DONE (built/validated in-repo),
RUNTIME-NEEDED (code green; needs a live service to exercise), or BLOCKED.

## Storage backends (build-tagged Go)
- **LDS-2 — sqlite-vec** (`internal/storage/sqlitevec.go`, `//go:build sqlitevec`) — ✅ DONE (compiles)
  - dep added: `github.com/mattn/go-sqlite3`; builds with `CGO_ENABLED=1 go build -tags sqlitevec ./...`.
  - RUNTIME-NEEDED: install the sqlite-vec loadable extension to exercise `vec0`,
    and switch the Dockerfile runtime base off distroless/static to a glibc base.
- **LDS-37 — pgvector** (`internal/storage/pgvector.go`, `//go:build pgvector`) — ✅ DONE (compiles + runtime-validated)
  - dep added: `github.com/jackc/pgx/v5`; builds with `go build -tags pgvector ./...`.
  - Validated against `pgvector/pgvector:pg16` in Docker via the new
    `internal/storage/pgvector_test.go` (gated on `LODESTAR_PG_DSN`): ACL allowlist
    + public-only fail-closed both pass.

## Content extraction (build-tagged Go)
- **LDS-6 — go-git multi-provider clone** (`//go:build gitclone`) — ✅ DONE
  - dep added: `go-git/go-git/v5` + `go-git/go-billy/v5`; builds + vets + tests with `-tags gitclone`.
  - Generalised: the GitHub-only clone became the shared `cloneMarkdownDocs`
    (`internal/provider/clone_git.go`); GitLab / Bitbucket / Gitea / Azure DevOps
    now implement `FetchDocs` (`internal/provider/provider_fetch_git.go`) instead of
    returning `errCloneNotImpl`. Default build keeps the stubs
    (`provider_fetch_stub.go`).
  - RUNTIME-NEEDED: a real repo + read-only token per provider to verify auth/URL
    schemes (documented inline; not runtime-verified in the sandbox).

## MCP wire transport — ✅ DONE
- `internal/mcp/transport.go`: newline-delimited JSON-RPC 2.0 stdio transport bound
  to the existing `Server.Dispatch` (no new dependency — stdlib only). Handles
  `initialize` / `tools/list` / `tools/call` / `ping` + notifications; tool errors
  surface as MCP `isError` content. `internal/mcp/transport_test.go` covers the
  envelope/routing; `lodestar mcp-serve` runs it over stdin/stdout. An official MCP
  SDK can drop in at the same `ServeStdio`/`Dispatch` boundary.

## Infra (config)
- **LDS-40 — docker-compose** (`docker-compose.yml`) — ✅ DONE (config + build + serve)
  - `docker compose config` valid; `docker compose build lodestar` builds in a
    clean container (Dockerfile updated: base `golang:1.25`, module proxy enabled
    now that real tag-only deps exist); the image serves `/healthz` + grounded
    `/query`.
  - RUNTIME-NEEDED for a full `up`: `docker compose exec ollama ollama pull bge-m3`
    (multi-GB model pull) before the backend can use the live runtime URL.
- **LDS-41 — Helm chart** (`deploy/helm/lodestar`) — ✅ DONE
  - `helm lint` passes (0 failed; only an icon INFO); `helm template` renders the
    Service + Deployment.

## Decision spike
- **LDS-13 — embedding bake-off** (`internal/eval/`) — ✅ DONE (harness; real-model pick pending)
  - Added nDCG@k to the eval harness (`Report.MeanNDCG`, `ComparisonRow.MeanNDCG`).
  - `internal/eval/compare_test.go` runs `eval.Compare` over **real HTTP embedding
    endpoints** (the gap the offline stub couldn't fill) and proves the harness
    ranks the stronger model higher on nDCG.
  - PENDING (needs real endpoints): point candidates at BGE-M3 / Qwen3-Embedding /
    voyage-code-3 and pick on recall@k / nDCG.

## Desktop — ⛔ BLOCKED
- **LDS-42 — Wails shell** (`backend/api/cmd/desktop/main.go`, `//go:build wails`)
  - Hard blockers in this environment:
    1. `libwebkit2gtk-4.0/4.1-dev` is **not installed** and needs `sudo apt`
       (no root) — Wails v2 cannot cgo-link without it. (gtk+-3.0 is present.)
    2. `frontend/ui/` has **no build system** (loose `.jsx` only; no `package.json`
       / `vite.config` / `wails.json`) and the embed dir
       `backend/api/cmd/desktop/frontend/dist` does not exist, so
       `//go:embed all:frontend/dist` cannot compile.
  - The wails-tagged code is correctly excluded from the green default build.
  - To unblock: install the webkit dev lib (root), scaffold a Vite+wails frontend
    build emitting to the embed dir, add the `wails/v2` dep, then `wails build`.
