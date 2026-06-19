# Lane SEC — Security / ACL

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `internal/scan/*`
- `internal/acl/* (new)`

## Builds against (frozen — do not change)
- storage.Filter (the ACL hook), provider.Credential

## Ticket sequence
- LDS-8 broaden secret scan (gitleaks engine)
- LDS-14 ACL/permission model design (own ADR, test plan, no code)
- LDS-38 ACL-filtered retrieval implementation
- LDS-27 ACL enforcement on MCP (with MCP lane)

## Do NOT touch (other lanes own these)
- retrieval ranking (RAG)
- provider discovery (PROV)

## Note
storage.Filter.Visibilities is already the hook. LDS-14 is a design spike — finish it before LDS-38/27 code.
