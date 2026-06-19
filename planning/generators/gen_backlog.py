import json, csv, pathlib

OUT = pathlib.Path("/mnt/user-data/outputs")
OUT.mkdir(parents=True, exist_ok=True)

EPICS = [
    {"id":"E0","name":"Foundations & contracts","phase":0,"color":"#16211f",
     "summary":"The binary, the three seam interfaces, and CI. Nothing real flows yet — everything later plugs into a stable contract."},
    {"id":"E1","name":"Ingestion — GitHub first","phase":1,"color":"#0e5c5a",
     "summary":"Discover, sparse-clone markdown, secret-scan, and keep the index current. Built once for GitHub, generalised in E5."},
    {"id":"E2","name":"Processing & retrieval","phase":2,"color":"#137a6f",
     "summary":"Turn docs into a queryable index: chunking, embeddings over the seam, hybrid retrieval, reranking."},
    {"id":"E3","name":"Serving — portal + Ask","phase":3,"color":"#cf5a32",
     "summary":"Mockups sign off first (the gate), then the React portal and Ask UI get built against the real API."},
    {"id":"E4","name":"MCP server","phase":4,"color":"#9a5bcf",
     "summary":"Expose the same retrieval + ACL stack over MCP so coding agents query the corpus inline."},
    {"id":"E5","name":"Every provider","phase":5,"color":"#2f7d63",
     "summary":"GitLab, Bitbucket, Gitea, Azure DevOps behind the same interface; only discovery/auth differs per provider."},
    {"id":"E6","name":"Enterprise & hardening","phase":6,"color":"#5b6b68",
     "summary":"Durable storage, ACL-filtered retrieval, the deploy tiers, the desktop shell, and observability."},
    {"id":"EX","name":"Cross-cutting","phase":2,"color":"#9a7b22",
     "summary":"Evaluation and security run alongside every phase rather than waiting for one."},
]

# id, type, title, epic, phase, points, sprint, status, deps[], labels[], desc, ac[]
T = [
 (1,"Chore","Repo, Go module & CI scaffold","E0",0,2,"M1","Done",[],["infra"],
  "Stand up the Go module, linting, tests and a build pipeline so every later ticket lands on green CI.",
  ["make build / test / lint all pass locally","CI runs them on every push and blocks merge on failure","Binary serves a /healthz endpoint"]),
 (2,"Task","Storage interface + sqlite-vec backend","E0",0,5,"M1","Intermediate",[1],["backend","storage"],
  "Define one Repository interface (UpsertChunks, Search with dense + metadata filter, Get, List) and implement it on sqlite-vec.",
  ["Interface compiles with an in-memory stub","sqlite-vec impl stores and vector-searches chunks","Schema migrations run on startup"]),
 (3,"Task","Model-runtime interface + HTTP client","E0",0,3,"M1","Done",[1],["backend","rag"],
  "Define Embed / Rerank / Generate behind an interface and talk to any OpenAI-compatible endpoint over HTTP. The seam from ADR-004.",
  ["Embeds against a local server (TEI/Ollama) and a cloud API by changing one base-URL config","No model code compiled into the binary","Times out and surfaces a clear error when the runtime is down"]),
 (4,"Task","Provider interface + GitHub client","E0",0,5,"M1","Done",[1],["backend","ingestion"],
  "Define the Provider interface (Authenticate, ListRepos, CloneURL, Subscribe) and wire the GitHub implementation skeleton.",
  ["Interface is provider-agnostic — no GitHub types leak out","GitHub client lists orgs/repos for a token","Unimplemented methods fail loudly, not silently"]),

 (5,"Story","Connect GitHub via read-only PAT","E1",1,3,"M1","Done",[4],["ingestion","security"],
  "Let an operator connect GitHub with a scoped read-only token and see the orgs and repos it can reach. Token stored encrypted, never logged.",
  ["Connecting lists visible orgs/repos within seconds","Token is encrypted at rest (keychain locally / secret in cloud)","Token never appears in logs or error output"]),
 (6,"Story","Blobless sparse checkout of markdown","E1",1,5,"M1","Intermediate",[4],["ingestion","git"],
  "Pull only documentation from a repo using a blobless, sparse git checkout via go-git, capturing per-file commit and last-modified.",
  ["Clone fetches *.md/*.mdx only — non-doc blobs are never downloaded","Each file carries its commit hash and last-modified time","A large repo clones without pulling its full history of blobs"]),
 (7,"Task","Markdown chunker + frontmatter parser","E1",1,5,"M1","Done",[],["rag","ingestion"],
  "Split markdown on heading boundaries with the heading breadcrumb prepended; never split inside code fences; parse YAML/TOML frontmatter into structured fields rather than embedding it.",
  ["Each chunk carries heading_path; code blocks stay intact","Frontmatter populates doc_type / tags / last_modified and is NOT emitted as a retrievable chunk","Golden chunking test covers a doc with frontmatter, headings and code"]),
 (8,"Story","Secret scan + quarantine on ingest","E1",1,3,"M1","Done",[6],["security","ingestion"],
  "Scan every file before it is chunked (gitleaks/trufflehog engine); files with detected secrets are quarantined, not indexed. (ADR-012)",
  ["A file with a planted key is quarantined and never embedded","Quarantine list is queryable with the reason","Clean files pass through untouched"]),
 (9,"Story","Ingestion pipeline wiring","E1",1,3,"M1","Done",[2,3,6,7,8],["ingestion"],
  "Wire discover → clone → scan → chunk → embed → store into one runnable pipeline for a selected GitHub repo.",
  ["Selecting a repo and running ingest lands chunks in sqlite-vec with embeddings + provenance","Pipeline reports per-repo progress and errors","Re-running on a clean repo is idempotent"]),
 (17,"Story","Incremental sync (diff last-indexed..HEAD)","E1",2,5,"M2","Done",[9],["ingestion"],
  "On re-scan, diff the last indexed commit against HEAD and only re-process changed files.",
  ["A no-op re-scan touches >90% fewer files","Deleted docs are removed from the index","Changed docs are re-chunked and re-embedded"]),
 (18,"Story","GitHub webhook-triggered refresh","E1",2,3,"M2","Done",[17],["ingestion"],
  "Refresh a repo's docs on push via webhook, falling back to a schedule.",
  ["A push to a tracked repo updates the index within the configured window","Webhook endpoint is authenticated","Missed webhooks are caught by the scheduled sweep"]),
 (19,"Story","Freshness signal on chunks & answers","E1",2,2,"M2","Done",[17],["rag","ingestion"],
  "Derive a freshness signal (doc last-modified vs repo HEAD age) and surface it on retrieval results.",
  ["Each chunk exposes an age/staleness value","Answers flag when a cited source lags its repo","Stale sources are down-weighted in ranking"]),

 (10,"Story","Dense retrieval endpoint","E2",2,3,"M1","Done",[2,3,9],["rag","api"],
  "Expose POST /query that returns the top-k chunks for a question, each with full provenance.",
  ["Query returns ranked chunks with repo/path/commit","k and filters are parameters","Empty corpus returns an empty result, not an error"]),
 (11,"Story","Grounded answer with citations","E2",2,5,"M1","Done",[10],["rag","api"],
  "Retrieve → (rerank) → generate an answer that always cites the exact source. Return 'no grounded answer' when retrieval is weak rather than guessing.",
  ["Every answer carries at least one resolvable citation (repo · path · commit)","Weak-retrieval queries return a no-answer state, not a hallucination","Citations link back to the source"]),
 (13,"Spike","Embedding model bake-off on our docs","E2",2,3,"M2","Intermediate",[12],["rag"],
  "Run BGE-M3, a code-tuned option (Qwen3-Embedding / voyage-code-3) and a lightweight option through the eval harness on a sample of real docs; pick the default. (Resolves ADR-005.)",
  ["Documented decision with the eval numbers","ADR-005 updated with the chosen default","Re-runnable as new models ship"]),
 (15,"Story","Hybrid retrieval (dense + BM25 fusion)","E2",2,5,"M2","Done",[10],["rag"],
  "Add a keyword/BM25 index and fuse it with dense results. (ADR-006)",
  ["Exact terms, versions and error strings retrieve reliably","Fusion weighting is configurable","Eval scores improve vs dense-only on the golden set"]),
 (16,"Story","Reranking pass","E2",2,3,"M2","Done",[15],["rag"],
  "Rerank the fused top candidates down to the final context set.",
  ["Reranker runs over the model-runtime seam","Final context size is bounded","Eval nDCG@10 improves vs no-rerank"]),

 (12,"Task","Eval harness v0","EX",2,5,"M1","Done",[10],["rag","quality"],
  "Build the golden-question harness: question → expected source set, computing recall@k and nDCG, runnable in CI. This is the arbiter of every retrieval change.",
  ["make eval prints metrics on a seed set of 15–20 questions","Wired into CI; regressions are visible on PRs","Adding a question is a one-line change"]),
 (14,"Spike","ACL / permission model design","EX",2,5,"M2","Done",[],["security","architecture"],
  "Design how source visibility maps to query-time filtering and how identity propagates across the web app and MCP. Output is a written design + test plan, no code. (De-risks ADR-008.)",
  ["Written design covering web + MCP identity flow","Captured as its own ADR with alternatives","A test plan that proves a user cannot retrieve a forbidden chunk"]),

 (20,"Task","Ask mockup sign-off (flagship, star-chart style)","E3",3,2,None,"Done",[],["design","gate"],
  "Review each HTML mockup (Sources, Portal, Ask, Index) for appearance AND interaction and record sign-off. No React UI starts before its mockup is signed off.",
  ["Each of the four mockups is reviewed and signed off","Sign-off is recorded and linked from its build ticket","Open questions on layout are resolved here, not mid-build"]),
 (21,"Story","Portal API: doc tree + render","E3",3,3,None,"Done",[9],["api","portal"],
  "Serve the grouped source tree and rendered markdown (Mermaid, syntax highlight, frontmatter hidden) for the portal.",
  ["Tree groups provider → org → repo → path","Render handles Mermaid, code highlighting and images","Frontmatter is hidden from the rendered output"]),
 (22,"Story","Portal frontend from approved (star-chart) mockup","E3",3,8,None,"Done",[46,48,21],["frontend","portal"],
  "Build the React portal exactly to the signed-off mockup.",
  ["Matches the approved Portal mockup","Browses the full federated corpus","Search returns keyword and semantic hits in one box"]),
 (23,"Story","Cross-repo link resolution","E3",3,5,None,"Done",[22],["portal"],
  "Rewrite inter-doc links so a reference from repo A to repo B resolves inside the portal. Design note: in the star-chart language these render as constellation lines between stars — coordinate the visual with LDS-46.",
  ["A known set of cross-repo links resolve correctly (>95%)","Unresolvable links degrade gracefully, not to 404","Resolution is covered by tests"]),
 (24,"Story","Ask UI — port approved star-chart mockup to React","E3",3,8,None,"Done",[11,46],["frontend","rag"],
  "Build the React Ask interface to the signed-off mockup: question box, streamed answer, inline citations, freshness warning, sources panel.",
  ["Matches the approved Ask mockup","Citations are clickable and resolve to the portal","Freshness warnings render when a source lags"]),
 (25,"Story","Index & sync status screen (star-chart style)","E3",3,3,None,"Done",[46,49],["frontend","ops"],
  "Build the operator view of index health, per-repo freshness and the secret-scan quarantine.",
  ["Shows per-repo indexed commit, doc count and freshness","Quarantine list is visible with reasons","A repo can be re-synced from the screen"]),

 (26,"Story","MCP server: search + fetch tools","E4",4,5,None,"Done",[11],["mcp"],
  "Expose search and fetch tools over the existing retrieval stack via MCP so coding agents query inline. (ADR-011)",
  ["A connected agent retrieves and cites internal docs in a coding session","Tools return the same provenance as the web app","Server is discoverable by standard MCP clients"]),
 (27,"Story","MCP ACL enforcement","E4",4,5,None,"Done",[14,26],["mcp","security"],
  "Apply the permission model to MCP retrieval so the connecting identity only sees what it may.",
  ["MCP retrieval honors the connecting identity's permissions","Verified by the ACL test plan","Unauthorized fetch returns nothing, not a partial leak"]),
 (28,"Story","Usage / anti-pattern doc weighting","E4",4,3,None,"Done",[7,26],["mcp","rag"],
  "Weight consumption-oriented and anti-pattern sections highest for agent retrieval — the highest-signal content for a coding agent.",
  ["Usage/anti-pattern chunks rank above generic prose for how-to-use queries","Weighting is configurable","Eval set includes agent-style how-to-use questions"]),
 (29,"Task","MCP audit logging + rate limiting","E4",4,3,None,"Done",[26],["mcp","ops"],
  "Add per-call audit logging and rate limiting to the MCP surface.",
  ["Every MCP call is audit-logged with identity","Rate limits are enforced per identity","Limits and logs are configurable"]),

 (30,"Task","Provider conformance test suite","E5",5,3,None,"Done",[4],["ingestion","testing"],
  "Build one conformance suite every provider implementation must pass, so new providers are additive.",
  ["GitHub passes the suite","Suite covers discovery, auth and clone behaviour","Adding a provider means making the suite green"]),
 (31,"Story","GitLab provider","E5",5,5,None,"Done",[30],["ingestion"],
  "Implement discovery + auth for GitLab (groups, projects).",
  ["Passes the conformance suite","Handles GitLab groups/subgroups","Content path is the shared git extraction, unchanged"]),
 (32,"Story","Bitbucket provider","E5",5,5,None,"Done",[30],["ingestion"],
  "Implement discovery + auth for Bitbucket (workspaces, repos).",
  ["Passes the conformance suite","Handles Bitbucket workspaces","Uses the shared content path"]),
 (33,"Story","Gitea provider","E5",5,3,None,"Done",[30],["ingestion"],
  "Implement discovery + auth for Gitea, including self-hosted instances.",
  ["Passes the conformance suite","Works against a self-hosted Gitea URL","Uses the shared content path"]),
 (34,"Story","Azure DevOps provider","E5",5,8,None,"Done",[30],["ingestion"],
  "Implement discovery + auth for Azure DevOps (organisations, projects, repos) — its own auth world, budget accordingly.",
  ["Passes the conformance suite","Handles AzDO org/project/repo hierarchy","Uses the shared content path"]),
 (35,"Story","GitHub App auth (short-lived tokens)","E5",5,5,None,"Done",[5],["security","ingestion"],
  "Upgrade GitHub auth from PAT to a GitHub App with installation-scoped, short-lived tokens.",
  ["Connects via GitHub App installation","Uses short-lived, scoped tokens","PAT path still works as a fallback"]),
 (36,"Story","OAuth device-flow connect","E5",5,3,None,"Done",[5],["security","ingestion"],
  "Add OAuth device flow for a friendlier connect experience where providers support it.",
  ["Operator connects without pasting a raw token","Refresh is handled transparently","Falls back to token entry where unsupported"]),

 (37,"Story","pgvector storage backend","E6",6,5,None,"Intermediate",[2],["storage","backend"],
  "Implement the storage interface on Postgres + pgvector for the cloud/enterprise path.",
  ["Same interface, swappable by config","Vectors, metadata and full-text live in one Postgres","Hybrid retrieval works identically to sqlite-vec"]),
 (38,"Story","ACL-filtered retrieval (implementation)","E6",6,8,None,"Done",[14],["security","rag"],
  "Implement permission-filtered retrieval from the ADR-014 design across web and MCP.",
  ["A user cannot retrieve a chunk from a repo they lack access to","Enforced identically on web and MCP","Covered by the ACL test plan"]),
 (39,"Task","All-in-one Docker image","E6",6,2,None,"Done",[],["infra","deploy"],
  "Package the binary + embedded frontend + sqlite-vec into one image for a docker-run trial.",
  ["docker run brings the app up on one port","Image is small (no model bundled)","Data persists via a mounted volume"]),
 (40,"Task","docker-compose (backend + pgvector + runtime)","E6",6,3,None,"Intermediate",[37,39],["infra","deploy"],
  "Compose the production-shaped local stack.",
  ["compose up brings up backend, Postgres/pgvector and a model runtime","Config is environment-driven","Documented one-page setup"]),
 (41,"Task","Helm chart","E6",6,5,None,"Intermediate",[40],["infra","deploy"],
  "Provide a Helm chart for the enterprise k8s path.",
  ["Chart deploys the full stack","Secrets are sourced from the cluster's secret store","Values cover storage and model-runtime choices"]),
 (42,"Story","Wails desktop shell","E6",6,8,None,"Intermediate",[9],["desktop"],
  "Wrap the existing Go binary with Wails for a native install with local keychain/SSH credential access. (ADR-009)",
  ["Desktop build runs the same binary with no separate server","Reads credentials from the OS keychain","Builds for macOS, Windows and Linux"]),
 (43,"Story","PWA: installable + offline reading","E6",6,3,None,"Done",[22],["frontend"],
  "Make the web portal installable and able to read cached docs offline.",
  ["Portal installs as a PWA","Previously viewed docs read offline","Respects reduced-motion and keyboard focus"]),
 (44,"Task","Observability: query / retrieval / cost","E6",6,5,None,"Done",[11],["ops"],
  "Add OpenTelemetry traces for queries and retrieval plus token/cost metrics.",
  ["Each query emits a retrieval trace","Token and cost per query are recorded","Dashboards expose p95 latency and spend"]),
 (45,"Task","Embedding / answer caching + dedup","E6",6,3,None,"Done",[9],["perf"],
  "Cache embeddings and dedup identical content to cut cost and latency.",
  ["Unchanged content is not re-embedded","Identical chunks are stored once","Cache hit-rate is observable"]),

 (46,"Task","Star-chart design system (tokens + components)","E3",3,5,None,"Done",[20],["design","frontend"],
  "Extract the approved star-chart language from the Ask flagship into a reusable system: palette, type pairing (Fraunces / Space Mono / Hanken Grotesk), motion rules, and the core primitives (starfield, star/constellation glyphs, sighting lines, glass panels). The thing that makes every other screen cheap and consistent.",
  ["Shared CSS/tokens file exists and is used by every mockup","Star, constellation, panel, button and readout primitives are documented","No screen reinvents the palette or type"]),
 (47,"Story","Sources screen — redraw in star-chart style","E3",3,3,None,"Done",[46],["design","frontend"],
  "Reimagine the Sources screen as charting new constellations: providers as observatories, repos as constellations that brighten as they are charted.",
  ["Matches the design system","Connect + select + chart-status flow is legible","Old boring mockup retired"]),
 (48,"Story","Portal screen — redraw in star-chart style","E3",3,3,None,"Done",[46],["design","frontend"],
  "Reimagine the Portal as flying into a constellation to read a star up close: doc on a reading plate over the void, provenance readout, cross-repo links as sightings.",
  ["Matches the design system","Doc reading + provenance + cross-repo link treatment are clear","Feeds the LDS-22 build spec"]),
 (49,"Story","Index screen — redraw in star-chart style","E3",3,3,None,"Done",[46],["design","frontend"],
  "Reimagine Index/sync as sky-health: freshness as star brightness, drift as dimming, secret-scan quarantine as occluded stars.",
  ["Matches the design system","Freshness, drift and quarantine read at a glance","Feeds the LDS-25 build spec"]),
]

tickets = []
for (tid, ttype, title, epic, phase, pts, sprint, status, deps, labels, desc, ac) in T:
    tickets.append({
        "id": f"LDS-{tid}", "num": tid, "type": ttype, "title": title,
        "epic": epic, "phase": phase, "points": pts, "sprint": sprint,
        "status": status, "deps": [f"LDS-{d}" for d in deps],
        "labels": labels, "desc": desc, "ac": ac,
    })
tickets.sort(key=lambda x: x["num"])

# ---- CSV (Jira / Linear importable) ----
csv_path = OUT / "lodestar-backlog.csv"
with open(csv_path, "w", newline="") as f:
    w = csv.writer(f)
    w.writerow(["Issue ID","Issue Type","Summary","Epic","Phase","Story Points",
                "Status","Sprint","Dependencies","Labels","Description","Acceptance Criteria"])
    ename = {e["id"]: e["name"] for e in EPICS}
    for t in tickets:
        w.writerow([
            t["id"], t["type"], t["title"], f'{t["epic"]} {ename[t["epic"]]}',
            f'Phase {t["phase"]}', t["points"], t["status"], t["sprint"] or "",
            ", ".join(t["deps"]), ", ".join(t["labels"]),
            t["desc"], "  •  ".join(t["ac"]),
        ])

# ---- React board ----
TEMPLATE = r'''
import React, { useState, useMemo } from "react";
import { Search, ChevronRight, ArrowLeft } from "lucide-react";

const EPICS = __EPICS_JSON__;
const TICKETS = __TICKETS_JSON__;

const TYPE_C = { Story:"#0e5c5a", Task:"#5b6b68", Spike:"#9a7b22", Chore:"#16211f" };
const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;600;700&family=IBM+Plex+Sans:wght@400;500;600&family=IBM+Plex+Mono:wght@400;500&display=swap');
:root{--ink:#16211f;--paper:#eaeeed;--surface:#fff;--surface2:#f4f7f6;--petrol:#0e5c5a;--petrol-deep:#0a403f;--petrol-tint:#dcebe8;--ember:#cf5a32;--slate:#5b6b68;--line:#d2dbd8;--fd:'Space Grotesk',system-ui,sans-serif;--fb:'IBM Plex Sans',system-ui,sans-serif;--fm:'IBM Plex Mono',monospace;}
*{box-sizing:border-box}
.b-root{background:var(--paper);color:var(--ink);font-family:var(--fb);min-height:100%;font-size:15px;line-height:1.55}
.b-wrap{max-width:1080px;margin:0 auto;padding:34px 28px 90px}
.b-eye{font-family:var(--fm);font-size:11px;letter-spacing:2px;text-transform:uppercase;color:var(--ember)}
.b-h1{font-family:var(--fd);font-weight:700;font-size:32px;margin:8px 0 0;letter-spacing:-.4px}
.b-lead{color:#33403d;max-width:64ch;margin:10px 0 0}
.b-stats{display:flex;gap:26px;flex-wrap:wrap;margin:22px 0 4px}
.b-stats .n{font-family:var(--fd);font-weight:700;font-size:26px;color:var(--petrol-deep);line-height:1}
.b-stats .l{font-family:var(--fm);font-size:10px;letter-spacing:1px;text-transform:uppercase;color:var(--slate);margin-top:5px}
.b-m1{background:var(--ink);color:#cfdad7;border-radius:13px;padding:16px 20px;margin-top:20px}
.b-m1 b{color:#fff;font-family:var(--fd)}
.b-controls{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin:26px 0 8px}
.b-search{display:flex;align-items:center;gap:8px;background:var(--surface);border:1px solid var(--line);border-radius:9px;padding:8px 12px;flex:1;min-width:200px}
.b-search input{border:0;outline:0;font-family:inherit;font-size:14px;width:100%;background:transparent;color:var(--ink)}
.b-seg{display:flex;gap:3px;background:var(--surface);border:1px solid var(--line);border-radius:9px;padding:3px}
.b-seg button{border:0;background:transparent;font-family:var(--fb);font-size:13px;color:var(--slate);padding:6px 12px;border-radius:7px;cursor:pointer}
.b-seg button.on{background:var(--petrol);color:#fff;font-weight:600}
.b-chips{display:flex;gap:6px;flex-wrap:wrap;margin:6px 0 0}
.b-chip{border:1px solid var(--line);background:var(--surface);font-family:var(--fm);font-size:11px;color:var(--slate);padding:5px 10px;border-radius:20px;cursor:pointer}
.b-chip.on{background:var(--ink);color:#fff;border-color:var(--ink)}
.b-epic{margin-top:26px}
.b-epichead{display:flex;align-items:center;gap:11px;margin-bottom:10px}
.b-epicdot{width:11px;height:11px;border-radius:3px}
.b-epicname{font-family:var(--fd);font-weight:600;font-size:16px}
.b-epicmeta{font-family:var(--fm);font-size:11px;color:var(--slate);margin-left:auto}
.b-epicsum{color:var(--slate);font-size:13px;margin:-4px 0 12px 22px;max-width:70ch}
.b-row{display:flex;align-items:center;gap:13px;width:100%;text-align:left;cursor:pointer;background:var(--surface);border:1px solid var(--line);border-radius:10px;padding:13px 15px;margin-bottom:8px;transition:border-color .14s}
.b-row:hover{border-color:var(--petrol)}
.b-id{font-family:var(--fm);font-size:12px;color:var(--petrol-deep);background:var(--petrol-tint);padding:3px 8px;border-radius:6px;flex:0 0 auto}
.b-ty{font-family:var(--fm);font-size:9.5px;letter-spacing:.6px;text-transform:uppercase;color:#fff;padding:3px 7px;border-radius:5px;flex:0 0 auto}
.b-ttl{font-weight:500;flex:1 1 auto;min-width:0}
.b-pts{font-family:var(--fm);font-size:12px;color:var(--slate);flex:0 0 auto}
.b-spr{font-family:var(--fm);font-size:9.5px;letter-spacing:.5px;text-transform:uppercase;background:#f6e2d8;color:var(--ember);padding:3px 7px;border-radius:5px;flex:0 0 auto}
.b-chev{color:var(--slate);flex:0 0 auto}
.b-detail{background:var(--surface);border:1px solid var(--line);border-radius:13px;padding:26px 30px}
.b-back{border:0;background:transparent;color:var(--petrol-deep);font-family:var(--fm);font-size:12px;cursor:pointer;display:flex;align-items:center;gap:6px;padding:0;margin-bottom:16px}
.b-back:hover{text-decoration:underline}
.b-dmeta{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin-bottom:10px}
.b-dh{font-family:var(--fd);font-weight:600;font-size:22px;letter-spacing:-.2px}
.b-field{margin-top:20px}
.b-k{font-family:var(--fm);font-size:11px;letter-spacing:1.4px;text-transform:uppercase;color:var(--ember);font-weight:500;margin-bottom:8px}
.b-ac{list-style:none;padding:0;margin:0}
.b-ac li{position:relative;padding-left:26px;margin:9px 0;color:#2c3936}
.b-ac li:before{content:"";position:absolute;left:0;top:2px;width:15px;height:15px;border:1.6px solid var(--petrol);border-radius:4px}
.b-deps{display:flex;gap:7px;flex-wrap:wrap}
.b-dep{font-family:var(--fm);font-size:12px;color:var(--petrol-deep);background:var(--petrol-tint);border:0;padding:5px 9px;border-radius:6px;cursor:pointer}
.b-dep:hover{background:#cbe1dc}
.b-tag{display:inline-block;font-family:var(--fm);font-size:11px;color:var(--slate);background:var(--surface2);border:1px solid var(--line);border-radius:5px;padding:3px 8px;margin:0 5px 5px 0}
.b-empty{color:var(--slate);font-size:14px;padding:30px 0}
.b-row:focus-visible,.b-chip:focus-visible,.b-seg button:focus-visible,.b-back:focus-visible,.b-dep:focus-visible{outline:2px solid var(--ember);outline-offset:2px}
@media(max-width:640px){.b-wrap{padding:22px 16px 70px}.b-epicmeta{display:none}.b-spr{display:none}}
`;

function byId(id){ return TICKETS.find(t=>t.id===id); }
const TOTAL_PTS = TICKETS.reduce((s,t)=>s+t.points,0);
const M1 = TICKETS.filter(t=>t.sprint==="M1");
const M1_PTS = M1.reduce((s,t)=>s+t.points,0);

function Row({t,onOpen}){
  return (
    <button className="b-row" onClick={()=>onOpen(t.id)}>
      <span className="b-id">{t.id}</span>
      <span className="b-ty" style={{background:TYPE_C[t.type]}}>{t.type}</span>
      <span className="b-ttl">{t.title}</span>
      {t.sprint && <span className="b-spr">{t.sprint}</span>}
      <span className="b-pts">{t.points} pt</span>
      <ChevronRight className="b-chev" size={17}/>
    </button>
  );
}

function Detail({t,onOpen,onBack}){
  const ep = EPICS.find(e=>e.id===t.epic);
  return (
    <div className="b-detail">
      <button className="b-back" onClick={onBack}><ArrowLeft size={14}/> All tickets</button>
      <div className="b-dmeta">
        <span className="b-id">{t.id}</span>
        <span className="b-ty" style={{background:TYPE_C[t.type]}}>{t.type}</span>
        <span className="b-tag" style={{margin:0}}>{t.points} points</span>
        <span className="b-tag" style={{margin:0}}>{t.status}</span>
        {t.sprint && <span className="b-spr">{t.sprint}</span>}
      </div>
      <div className="b-dh">{t.title}</div>
      <div style={{display:"flex",alignItems:"center",gap:8,marginTop:8}}>
        <span className="b-epicdot" style={{background:ep.color}}/>
        <span style={{fontFamily:"var(--fm)",fontSize:12,color:"var(--slate)"}}>{ep.id} · {ep.name} · Phase {t.phase}</span>
      </div>
      <div className="b-field"><div className="b-k">Description</div><p style={{margin:0,color:"#2c3936",maxWidth:"66ch"}}>{t.desc}</p></div>
      <div className="b-field"><div className="b-k">Acceptance criteria</div>
        <ul className="b-ac">{t.ac.map((a,i)=><li key={i}>{a}</li>)}</ul></div>
      <div className="b-field"><div className="b-k">Depends on</div>
        {t.deps.length ? <div className="b-deps">{t.deps.map(d=>{const dt=byId(d);return <button key={d} className="b-dep" onClick={()=>onOpen(d)} title={dt?dt.title:""}>{d}</button>;})}</div>
          : <span style={{color:"var(--slate)",fontSize:14}}>Nothing — can start immediately.</span>}</div>
      <div className="b-field"><div className="b-k">Labels</div><div>{t.labels.map(l=><span key={l} className="b-tag">{l}</span>)}</div></div>
    </div>
  );
}

export default function App(){
  const [open,setOpen]=useState(null);
  const [view,setView]=useState("epic");   // epic | m1 | m2
  const [q,setQ]=useState("");
  const [type,setType]=useState("All");

  const list = useMemo(()=>{
    let r = TICKETS;
    if(view==="m1") r=r.filter(t=>t.sprint==="M1");
    if(view==="m2") r=r.filter(t=>t.sprint==="M2");
    if(type!=="All") r=r.filter(t=>t.type===type);
    if(q.trim()){const s=q.toLowerCase();r=r.filter(t=>(t.title+" "+t.id+" "+t.labels.join(" ")+" "+t.desc).toLowerCase().includes(s));}
    return r;
  },[view,type,q]);

  const groups = useMemo(()=>EPICS.map(e=>({epic:e,items:list.filter(t=>t.epic===e.id)})).filter(g=>g.items.length),[list]);

  if(open){ const t=byId(open); return (
    <div className="b-root"><style>{STYLE}</style><div className="b-wrap">
      <Detail t={t} onOpen={setOpen} onBack={()=>setOpen(null)}/>
    </div></div>
  );}

  return (
    <div className="b-root"><style>{STYLE}</style><div className="b-wrap">
      <div className="b-eye">Lodestar · delivery backlog</div>
      <h1 className="b-h1">Ready to action</h1>
      <p className="b-lead">{TICKETS.length} tickets across seven phases, decomposed from the development plan. Open one for its description, acceptance criteria and dependencies. Import the CSV straight into Jira or Linear.</p>
      <div className="b-stats">
        <div><div className="n">{TICKETS.length}</div><div className="l">tickets</div></div>
        <div><div className="n">{TOTAL_PTS}</div><div className="l">story points</div></div>
        <div><div className="n">{EPICS.length}</div><div className="l">epics</div></div>
        <div><div className="n">{M1.length}</div><div className="l">in milestone 1</div></div>
      </div>
      <div className="b-m1"><b>Milestone 1 — the walking skeleton ({M1_PTS} pts).</b> &nbsp;GitHub only → sparse-clone markdown → chunk → embed → store → answer one question with a citation, measured by the eval harness. Build this first; it retires the single biggest risk (is retrieval good on our docs) before anything else is added.</div>

      <div className="b-controls">
        <div className="b-search"><Search size={15} color="#5b6b68"/><input placeholder="Search tickets…" value={q} onChange={e=>setQ(e.target.value)}/></div>
        <div className="b-seg">
          <button className={view==="epic"?"on":""} onClick={()=>setView("epic")}>All</button>
          <button className={view==="m1"?"on":""} onClick={()=>setView("m1")}>Milestone 1</button>
          <button className={view==="m2"?"on":""} onClick={()=>setView("m2")}>Milestone 2</button>
        </div>
      </div>
      <div className="b-chips">
        {["All","Story","Task","Spike","Chore"].map(x=>
          <button key={x} className={"b-chip"+(type===x?" on":"")} onClick={()=>setType(x)}>{x}</button>)}
      </div>

      {groups.length===0 && <div className="b-empty">No tickets match.</div>}
      {groups.map(g=>(
        <div className="b-epic" key={g.epic.id}>
          <div className="b-epichead">
            <span className="b-epicdot" style={{background:g.epic.color}}/>
            <span className="b-epicname">{g.epic.id} · {g.epic.name}</span>
            <span className="b-epicmeta">{g.items.length} tickets · {g.items.reduce((s,t)=>s+t.points,0)} pts · Phase {g.epic.phase}</span>
          </div>
          <div className="b-epicsum">{g.epic.summary}</div>
          {g.items.map(t=><Row key={t.id} t={t} onOpen={setOpen}/>)}
        </div>
      ))}
    </div></div>
  );
}
'''

jsx = (TEMPLATE
       .replace("__EPICS_JSON__", json.dumps(EPICS))
       .replace("__TICKETS_JSON__", json.dumps(tickets)))
(OUT / "lodestar-backlog.jsx").write_text(jsx)

print("tickets:", len(tickets), "points:", sum(t["points"] for t in tickets))
print("M1:", sum(1 for t in tickets if t["sprint"]=="M1"), "M2:", sum(1 for t in tickets if t["sprint"]=="M2"))
print("wrote:", csv_path.name, "and lodestar-backlog.jsx")
