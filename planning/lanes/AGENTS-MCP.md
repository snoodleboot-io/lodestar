# Lane MCP — MCP

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `internal/mcp/* (new)`

## Builds against (frozen — do not change)
- query.Answer, storage.Store, the ACL filter

## Ticket sequence
- LDS-26 MCP server: search + fetch tools
- LDS-27 ACL enforcement (with SEC)
- LDS-28 usage/anti-pattern doc weighting
- LDS-29 audit logging + rate limiting

## Do NOT touch (other lanes own these)
- retrieval internals (RAG)
- the seam interfaces

## Note
Same retrieval + ACL stack as the web app — reuse query.Answer, do not fork it.
