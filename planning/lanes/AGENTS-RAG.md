# Lane RAG — Retrieval & eval

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `internal/chunk/*`
- `internal/model/* (real runtime client)`
- `internal/query/*`
- `internal/eval/* (new)`

## Builds against (frozen — do not change)
- model.Runtime, storage.Store

## Ticket sequence
- LDS-7 chunker — DONE in skeleton; extend frontmatter to a real YAML parser
- LDS-3 real Runtime: HTTP client to TEI/Ollama/cloud, behind model.Runtime
- LDS-10/11 retrieve→answer — drafted; harden the grounded floor
- LDS-12 eval harness (golden Q→source, recall@k/nDCG, in CI)
- LDS-13 embedding bake-off on real docs (resolves ADR-005)
- LDS-15 hybrid (dense+BM25)
- LDS-16 reranking

## Do NOT touch (other lanes own these)
- provider implementations (PROV)
- storage backends (INF)
- the seam interfaces

## Note
The Stub runtime is your reference: keep it as the offline/test default even after the real client lands.
