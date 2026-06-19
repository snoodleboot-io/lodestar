# Lane INF — Infra & deploy

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `internal/storage/{sqlite,pgvector}.go`
- `deploy/* (Docker, compose, Helm)`
- `desktop/* (Wails)`
- `internal/obs/* (new)`

## Builds against (frozen — do not change)
- storage.Store, model.Runtime

## Ticket sequence
- LDS-2 sqlite-vec backend
- LDS-37 pgvector backend
- LDS-39 all-in-one Docker image
- LDS-40 docker-compose
- LDS-41 Helm chart
- LDS-42 Wails desktop shell
- LDS-44 observability (OTel)
- LDS-45 caching + dedup

## Do NOT touch (other lanes own these)
- the Store/Runtime interfaces (coordinate)
- retrieval and ingest logic

## Note
New backends implement storage.Store in a new file; Memory stays as the test default.
