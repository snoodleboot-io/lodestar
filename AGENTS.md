# AGENTS.md — Lodestar

Briefing for an AI agent working in this repo. Humans: see README.md.

## Build, test, run
- `make ci` — build, vet, gofmt-check, test. Must be green before any PR.
- `make demo` — end-to-end offline run. `make serve` — HTTP server.
- Offline by design: `GOPROXY=off`, **standard library only**. Do not add a
  module dependency without flagging it — it changes the offline build contract.

## Conventions
- Go 1.22. `gofmt` clean, `go vet` clean, table-driven tests.
- Every package doc comment names the ticket(s) it implements (LDS-NN).
- Secrets are never logged. Provenance (repo·path·commit) travels with every chunk.

## Repo layout
Multi-language monorepo (`.prompticorn/.prompticorn.yaml`). The Go module lives at
`backend/api/` (module path unchanged: `github.com/yourorg/lodestar`); the frontend
at `frontend/ui/`. Run Go commands from `backend/api/`, or use the root `make`
targets which already `cd` there. Package paths below are relative to `backend/api/`.

## The three seams are frozen contracts — coordinate before changing
- `internal/core/types.go` — shared data model. A change here touches every lane.
- `internal/provider/provider.go` — `Provider` (source seam, ADR-002).
- `internal/storage/storage.go` — `Store` + `Filter` (storage seam, ADR-003).
- `internal/model/model.go` — `Runtime` (model-runtime seam, ADR-004).
Build against these interfaces; swap implementations freely behind them.

## Planning lives in Linear
All planning — ADR projects, design documents, backlog, milestones — lives in the
Linear team `lodestar` (key `LDS`); the repo carries code only. Each ADR is a
Linear project with a partnered design document. Build against the frozen seams
and file work as Linear issues under the matching ADR project.

## What is intentionally stubbed
The model runtime, the storage backend, and the GitHub provider are stubs. They
exist so the spine runs offline. Replacing a stub means implementing the seam
interface in a new file — not editing the interface.
