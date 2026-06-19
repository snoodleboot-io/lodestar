# Lane ING — Ingestion

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `internal/provider/github.go (FetchDocs, ListRepos for real)`
- `internal/ingest/*`

## Builds against (frozen — do not change)
- provider.Provider, model.Runtime, storage.Store

## Ticket sequence
- LDS-5 connect GitHub via read-only PAT
- LDS-6 blobless sparse checkout of markdown (go-git)
- LDS-9 pipeline wiring (already drafted — keep the shape)
- LDS-17 incremental sync (diff last-indexed..HEAD)
- LDS-18 webhook refresh
- LDS-19 freshness signal

## Do NOT touch (other lanes own these)
- the seam interfaces
- internal/chunk, internal/query (RAG lane)
- internal/storage backends (INF lane)

## Note
LDS-9 is the keystone — RAG, UI and INF wait behind it. Land FetchDocs (LDS-6) first; the pipeline is already wired against the interface.
