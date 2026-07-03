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

## Desktop — ✅ DONE (builds)
- **LDS-42 — Wails shell** (`backend/api/cmd/desktop/main.go`, `//go:build wails`)
  - Unblocked and building via `make desktop` (or raw
    `CGO_ENABLED=1 go build -tags "desktop production wails webkit2_41" ./cmd/desktop`),
    producing a ~9 MB desktop binary. Build with raw `go build`, not the `wails`
    CLI — `wails build` needs a wails.json + project-root main, which this monorepo
    layout (main under cmd/desktop) doesn't have. The `desktop`/`production` tags
    are required for Wails to render — building with only `wails` compiles but no
    window opens. Launch from a normal (non-snap) terminal; a snap-confined shell
    (e.g. the VS Code snap) injects an incompatible glibc and the GTK app fails.
  - Native deps installed: `libgtk-3-dev`, `libwebkit2gtk-4.1-dev` (Ubuntu 24.04 ships
    webkit 4.1 → the `webkit2_41` build tag is required); module dep `wails/v2` added.
  - Frontend build system scaffolded under `cmd/desktop/frontend/` (Vite + React,
    star-chart tokens), emitting to the `//go:embed all:frontend/dist` target via
    `npm install && npm run build`. `dist/` and `node_modules/` are gitignored.
  - Five screens behind a tab nav, all wired to the Go core via bound `App` methods:
    Star Chart (landing), Ask (`query.Answer`), Portal (doc tree + rendered doc via
    `Catalog`/`Doc`, with LDS-23 cross-repo link resolution), Sources (repos per
    provider via `Catalog`), Index (corpus counts + secret-scan quarantine via
    `Status`). All ACL-scoped to the desktop Principal; the index is built at startup
    (offline stub, or `LODESTAR_RUNTIME_URL`). `Memory.DocPaths` backs the tree.
  - Star Chart (the signature view, LDS-46): an interactive SVG constellation map —
    repos are constellations, docs are stars, brightness encodes freshness (LDS-19),
    a secret-scan-quarantined doc is an occluded star (LDS-8). Click a star to open
    the doc; click an occluded one to see why it was held back. Backed by the `Chart`
    bound method; sample fixture timestamps now span the freshness bands so the
    encoding is visible.
  - Follow-ups: replace the sample grant with an OS-keychain credential source
    (LDS-5); render markdown in the Portal doc pane (currently monospace preformatted).
    Running the GUI needs a display (headless build verifies; window launch does not).
