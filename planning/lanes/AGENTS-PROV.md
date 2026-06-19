# Lane PROV — Providers & auth

Per-lane brief. Read the root `AGENTS.md` first.

## Owns (edit these)
- `internal/provider/{gitlab,bitbucket,gitea,azure}.go`
- `internal/provider/conformance_test.go (new)`

## Builds against (frozen — do not change)
- provider.Provider

## Ticket sequence
- LDS-30 conformance suite every provider must pass
- LDS-31 GitLab
- LDS-32 Bitbucket
- LDS-33 Gitea
- LDS-34 Azure DevOps
- LDS-35 GitHub App auth
- LDS-36 OAuth device flow

## Do NOT touch (other lanes own these)
- internal/ingest, internal/query
- the seam interfaces

## Note
Content extraction is the shared git path; only discovery+auth differ per provider. Make the conformance suite green.
