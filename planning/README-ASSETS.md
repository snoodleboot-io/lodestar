# Lodestar — complete asset bundle

Federated documentation across git hosts → RAG knowledge base + docs portal + MCP server.

**Status:** 49 tickets — **42 Done, 7 Intermediate** (0 open). The Go core builds clean
and passes 41 tests offline; the 7 Intermediates are written behind build tags / are
infra config and need a local toolchain to finish (see `lodestar-LOCAL-TODO.md`).

## Localize it (run on your machine)

```
# from the repo root
make ci      # build + vet + fmt + test  (pure Go, offline)
make demo    # ingest sample docs -> retrieve -> grounded answer + ACL demo
make mcp     # run the MCP server end-to-end (ACL, audit, rate-limit, metrics)
make eval    # golden-set recall@k / hit-rate
make serve   # HTTP: GET /healthz, POST /query {"q":"..."}
```

Rename the module from `github.com/yourorg/lodestar` before pushing.
To finish the 7 Intermediates (sqlite-vec, pgvector, go-git clone, Wails, compose,
Helm, model bake-off), follow **`lodestar-LOCAL-TODO.md`** — one command each.

## What's in here

Everything internal lives under `planning/`; `docs/` is reserved for user-facing
documentation only. The runnable app is at the repo root (`cmd/`, `internal/`,
`web/`, `deploy/`).

### planning/ (this folder — internal only)
- `lodestar-plan.jsx` — design hub (embeds the star-chart screens)
- `lodestar-backlog.jsx` / `.csv` — 49-ticket board + tracker import (Jira/Linear)
- `lodestar-orchestration.jsx` — live dispatch board; done-state seeded from status
- `lodestar-backlog-orchestration.csv` — tickets with Lane / Wave / Critical columns
- `lodestar-wave-status.jsx` — at-a-glance wave × status board
- `lodestar-LOCAL-TODO.md` — the 7 Intermediates and the one command each needs
- `lanes/` — the per-lane agent briefs (AGENTS-*.md) for the parallel build
- `adr/` — architecture decision records (e.g. `0014-acl-permission-model.md`)
- `design/` — `lodestar-design-system.css` (star-chart tokens + primitives) and
  `mockups/` (the four approved screens as standalone HTML: ask, sources, portal, index)
- `generators/` — `gen_backlog.py`, `gen_orchestration.py`, `gen_mockups.py`: single
  source for the planning + mockup assets. Edit data, re-run; board + CSV + mockups stay in sync.

### the app (repo root)
- The Go walking skeleton: `make ci` green. Includes `docker-compose.yml`,
  `deploy/helm/`, `.github/workflows/ci.yml`, and `web/` (PWA + the canonical screens).

### docs/
- User-facing documentation only — nothing developer- or agent-facing belongs here.
