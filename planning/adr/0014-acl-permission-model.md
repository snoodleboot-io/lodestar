# ADR-0014 — Access control: permission-filtered retrieval

Status: Accepted (design spike, LDS-14) · No production code in this ticket;
implementation is LDS-38 (retrieval) and LDS-27 (MCP).

## Context

The knowledge base inherits the sensitivity of its sources. If a principal can
query it and get back a chunk from a repo they may not read, Lodestar becomes a
data-exfiltration tool. The control must hold identically on the web app **and**
the MCP server — gating only at the UI leaks through the API/MCP path.

## Decision

**Authorise by repository, enforce in the store, fail closed.**

1. **Unit of access is the repo.** Every chunk already carries `Repo` and
   `Visibility`. Access is "which repos may this principal read."
2. **Principal** = an authenticated identity (web session user, or an MCP
   token/agent). A principal resolves to an *allowed-repo set* plus a visibility
   tier. We mirror the provider's own permissions rather than re-implementing
   them: a sync job records, per principal, the repo slugs they can read on
   GitHub/GitLab/etc., refreshed on a schedule, on membership webhooks where
   available, and behind a short TTL cache.
3. **Visibility tiers** are the coarse fallback when a fine grant is absent:
   `public` always allowed; `internal` allowed for any authenticated org member;
   `private` requires an explicit repo grant in the allowed-repo set.
4. **Single chokepoint.** The filter is applied inside `storage.Store.Search`,
   not in handlers. `storage.Filter` already carries the hooks (`Visibilities`,
   `Repos`); the contract becomes: **Search MUST restrict results to
   `Filter.Repos` when it is non-empty, and to `Filter.Visibilities`**. Handlers
   and the MCP server build the `Filter` from the resolved principal and cannot
   bypass it, because `Search` requires a `Filter`.
5. **Fail closed.** An unknown/unauthenticated principal resolves to public-only
   (configurable to "nothing"). Errors resolving access deny, never allow.
6. **Citations inherit the filter.** Because answers are assembled only from
   retrieved chunks, a grounded answer can never cite a source outside the
   principal's allowed set.

## Identity propagation

- **Web:** session → user → principal resolver → allowed-repo set.
- **MCP:** connecting token/identity → the *same* resolver. An MCP client with no
  identity gets public-only. (LDS-27 wires this; LDS-29 audit-logs every call
  with the principal.)

## Consequences

- Needs a principal→repo access table and a sync path (schedule + webhook).
- Revocation has a staleness window equal to the TTL/sync interval; mitigated by
  short TTL and membership webhooks where the provider supports them.
- Coarse (visibility tier) vs fine (explicit grant) is an explicit, documented
  trade-off, not an accident.
- Known gap for LDS-38: `storage.Memory.Search` currently applies
  `Filter.Visibilities` but **not** `Filter.Repos` — implementation must wire the
  repo allowlist and add it to every backend (memory, sqlite-vec, pgvector).

## Alternatives set aside

- **Post-filter in the handler** — rejected: the API/MCP path bypasses it.
- **Index-per-tenant isolation** — heavyweight; revisit only for hard multi-tenant SaaS.
- **Encrypt-per-repo** — solves a different problem (at-rest), not read filtering.

## Test plan (acceptance for LDS-38 / LDS-27)

- **T1 — no cross-repo leak:** a principal allowed repo A only, querying text that
  matches a chunk in repo B, gets zero B results. Run over both the web query
  path and the MCP path.
- **T2 — fail closed:** an unknown/unauthenticated principal retrieves only
  `public` chunks (or nothing, per config).
- **T3 — revocation:** after a principal loses access to repo A and the access
  table refreshes, subsequent queries exclude A.
- **T4 — enforced in the store:** a unit test calls `Store.Search` directly with a
  restrictive `Filter` (no handler involved) and gets only allowed chunks — proves
  the chokepoint, not just the UI.
- **T5 — citations respect the filter:** every citation on a grounded answer
  belongs to the principal's allowed set.
