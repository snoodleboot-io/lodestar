# Local TODO — work that can't be compiled/run in the build sandbox

Everything here is **written and committed**; it only needs a real machine with a
toolchain, network, or services. Each item lists the exact step to make it green.
The default `go build ./...` / `make ci` stays green without any of these (the
code is behind build tags or is config).

## Storage backends (build-tagged Go)
- **LDS-2 — sqlite-vec** (`internal/storage/sqlitevec.go`, `//go:build sqlitevec`)
  - `go get github.com/mattn/go-sqlite3`
  - install the sqlite-vec loadable extension
  - `CGO_ENABLED=1 go build -tags sqlitevec ./...`
  - switch the Dockerfile runtime base off distroless/static to a glibc base
- **LDS-37 — pgvector** (`internal/storage/pgvector.go`, `//go:build pgvector`)
  - `go get github.com/jackc/pgx/v5`
  - Postgres with `CREATE EXTENSION vector;`
  - `go build -tags pgvector ./...`; set `LODESTAR_PG_DSN`

## Content extraction (build-tagged Go)
- **LDS-6 — go-git sparse checkout** (`internal/provider/github_fetch_git.go`, `//go:build gitclone`)
  - `go get github.com/go-git/go-git/v5 github.com/go-git/go-billy/v5`
  - `go build -tags gitclone ./...`
  - supply a real repo + read-only token (LDS-5 / credstore)
  - follow-up: generalise the clone path to GitLab/Bitbucket/Gitea/Azure
    (their `FetchDocs` currently return `errCloneNotImpl`)

## Desktop (build-tagged Go)
- **LDS-42 — Wails shell** (`backend/api/cmd/desktop/main.go`, `//go:build wails`)
  - `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
  - `go get github.com/wailsapp/wails/v2`
  - build the UI from `frontend/ui/` into the embed dir
    `backend/api/cmd/desktop/frontend/dist` (see the `//go:embed all:frontend/dist`
    in `main.go`), then `wails build`

## Infra (config — needs a runtime to validate)
- **LDS-40 — docker-compose** (`docker-compose.yml`): `docker compose up --build`
- **LDS-41 — Helm chart** (`deploy/helm/lodestar`): `helm lint` then `helm install`

## Decision spike (needs real models)
- **LDS-13 — embedding bake-off** (`internal/eval/compare.go`): harness is done.
  Stand up real embedding endpoints (BGE-M3 / Qwen3-Embedding / voyage-code-3),
  build an index per model, run `eval.Compare`, pick on recall@k / nDCG.

## Architecture follow-up (not a ticket)
- **MCP wire transport**: the tool layer + `Dispatch` are done and tested; bind
  the stdio/HTTP JSON-RPC transport to an official MCP SDK (one module dep).
