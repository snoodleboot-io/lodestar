# Lodestar (working codename)

One index for documentation scattered across every repository you can clone.
Federates docs from GitHub, GitLab, Bitbucket, Gitea and Azure DevOps into one
corpus, served three ways: a docs portal, a question-answering knowledge base,
and an MCP endpoint coding agents query inline.

## Status: walking skeleton (Milestone 1)

The **spine runs end to end, offline**: discover → fetch → secret-scan → chunk →
embed → store → retrieve → grounded answer with citations. Everything that needs
an external service or network is a **clearly-marked stub** behind a seam
interface, so the parallel lanes swap real implementations in without touching
callers.

```
make demo      # runs the full pipeline on sample docs, answers a question with citations
make serve     # GET /healthz, POST /query {"q":"..."}
make ci        # build + vet + fmt-check + test
```

Container (LDS-39): `docker build -t lodestar:dev .` then `docker run -p 8080:8080 lodestar:dev`. The skeleton is pure-Go so the image is a static binary on a distroless base; see the note in `Dockerfile` for the CGO switch once sqlite-vec lands. Access-control design is in `planning/adr/0014-acl-permission-model.md`.

## Optional backends (written, build-verify on a real machine)

These are real implementations gated behind build tags so the **default build stays
pure-Go and offline**. Each file's header lists the exact modules/toolchain needed
and the build command. They compile once their dependencies are fetched:

- `-tags gitclone` — real GitHub sparse checkout via go-git (LDS-6)
- `-tags sqlitevec` — sqlite-vec store; needs CGO + the loadable extension (LDS-2)
- `-tags pgvector`  — Postgres/pgvector store; needs pgx + a database (LDS-37)

Example: `go get github.com/jackc/pgx/v5 && go build -tags pgvector ./...`

Example `make demo` output:

```
Indexed 3 repos, 3 docs, 3 chunks (1 quarantined).
Q: How do we rotate service tokens and what does the billing client do?
A: Based on your documentation: [1] ... [2] ...
Sources:
  [1] github:acme/billing-service · docs/USAGE.md · e2c7bb1
  [2] github:acme/platform-core · docs/architecture/tokens.md · 3a91f0c
```

## What's real vs stubbed

| Area | State | Ticket to make it real |
|------|-------|------------------------|
| Markdown chunker + frontmatter | **real, tested** | — (LDS-7 done in skeleton) |
| Secret scan + quarantine | **real, tested** | broaden to gitleaks (LDS-8) |
| Ingest pipeline wiring | **real** | — (LDS-9) |
| Retrieve → answer + citations | **real** | hybrid + rerank (LDS-15/16) |
| ACL filter | **enforced in store (LDS-14/38 done)** | principal→repo resolver (sync job) |
| Eval harness | **done (LDS-12)** — `make eval` | grow the golden set |
| Credentials | **AES-GCM at rest + conformance suite (LDS-5/30 done)** | OS keychain wiring (LDS-42) |
| Storage | in-memory **done** · sqlite-vec (LDS-2) + pgvector (LDS-37) **written, build-tagged, unverified** | build on a real machine (see below) |
| Model runtime | stub **+ real OpenAI-compatible HTTP client (LDS-3 done)** | point `LODESTAR_RUNTIME_URL` at TEI/Ollama |
| GitHub provider | **ListRepos + Validate real (LDS-4/5)**; sparse clone **written behind `-tags gitclone`** (LDS-6) | go-git module + network to build clone |

## Layout (multi-language monorepo; the three seams are frozen contracts)

The repo is a monorepo (see `.prompticorn/.prompticorn.yaml`): the Go backend lives
under `backend/api/`, the frontend under `frontend/ui/`. Repo-wide concerns
(`deploy/`, `planning/`, `docs/`, CI, container files) stay at the root.

```
backend/api/                     Go module (module path: github.com/yourorg/lodestar)
  cmd/lodestar/                  entrypoint: demo, serve, version
  internal/core/                 shared data model (Chunk, Repo, Answer) — coordinate before editing
  internal/provider/             SEAM: source providers (provider.go) + github/sample
  internal/storage/              SEAM: vector store (storage.go) + memory backend
  internal/model/                SEAM: embed/rerank/generate (model.go) + stub
  internal/chunk/                markdown chunker (real)
  internal/scan/                 secret scanning (real)
  internal/ingest/               pipeline wiring
  internal/query/                retrieve → answer
frontend/ui/                     web UI / PWA (ask, portal, index screens)
deploy/                          Docker, compose, Helm
planning/lanes/                  per-lane agent briefs (parallel build, not user-facing)
```

The Go module path stays `github.com/yourorg/lodestar` regardless of the
`backend/api/` location — rename to your org before pushing. `make` targets and the
Dockerfile already point into `backend/api/`, so `make ci`, `make demo`, and
`make serve` run unchanged from the repo root.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
