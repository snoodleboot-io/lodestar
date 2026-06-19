# Lane UI — Serving / UI

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `web/* (React, built from approved mockups)`
- `internal/api/* (portal + ask + index handlers)`

## Builds against (frozen — do not change)
- query.Answer, storage.Store (read), ingest.Report

## Ticket sequence
- LDS-20 mockup sign-off — GATE: no React before this
- LDS-21 portal API (tree + render)
- LDS-22 portal frontend
- LDS-23 cross-repo link resolution
- LDS-24 Ask UI
- LDS-25 index/sync screen
- LDS-43 PWA

## Do NOT touch (other lanes own these)
- retrieval internals (RAG)
- the seam interfaces

## Note
The HTML mockups in the planning hub are the spec. Build to them; do not reinterpret.
