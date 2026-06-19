import React, { useState, useEffect, useRef } from "react";
import {
  Compass, GitBranch, Layers, FileText, ScrollText, Route,
  Boxes, MessagesSquare, ServerCog, ShieldCheck, Database,
  Workflow, MonitorCheck, ChevronRight, CircleDot, ExternalLink
} from "lucide-react";

/* =========================================================================
   LODESTAR — Product planning hub (working codename)
   One index for documentation scattered across every repo you can clone.
   ========================================================================= */

const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@400;500;600;700&family=IBM+Plex+Sans:wght@400;500;600&family=IBM+Plex+Mono:wght@400;500&display=swap');

:root{
  --ink:#16211f; --paper:#eaeeed; --surface:#ffffff; --surface-2:#f4f7f6;
  --petrol:#0e5c5a; --petrol-deep:#0a403f; --petrol-tint:#dcebe8;
  --ember:#cf5a32; --ember-tint:#f6e2d8;
  --slate:#5b6b68; --line:#d2dbd8; --line-soft:#e2e8e6;
  --ok:#2f7d63; --propose:#9a7b22;
  --fd:'Space Grotesk',ui-sans-serif,system-ui,sans-serif;
  --fb:'IBM Plex Sans',ui-sans-serif,system-ui,sans-serif;
  --fm:'IBM Plex Mono',ui-monospace,SFMono-Regular,monospace;
}
*{box-sizing:border-box}
.ls-root{background:var(--paper);color:var(--ink);font-family:var(--fb);min-height:100%;
  font-size:15px;line-height:1.6;-webkit-font-smoothing:antialiased}
.ls-shell{display:flex;max-width:1400px;margin:0 auto;min-height:100vh}

/* ---- spine / nav ---- */
.ls-nav{width:248px;flex:0 0 248px;background:var(--ink);color:#cfdad7;
  padding:26px 16px 26px 22px;position:sticky;top:0;height:100vh;overflow-y:auto}
.ls-brand{display:flex;align-items:center;gap:10px;margin-bottom:4px}
.ls-brand-mark{width:30px;height:30px;border-radius:7px;background:var(--ember);
  display:grid;place-items:center;color:#fff;flex:0 0 30px}
.ls-brand-name{font-family:var(--fd);font-weight:700;font-size:19px;color:#fff;letter-spacing:.2px}
.ls-brand-sub{font-family:var(--fm);font-size:10.5px;color:#7e918d;letter-spacing:1.5px;
  text-transform:uppercase;margin:2px 0 26px 40px}
.ls-navsec{font-family:var(--fm);font-size:10px;letter-spacing:1.4px;text-transform:uppercase;
  color:#6f827e;margin:18px 0 8px 6px}
.ls-navitem{display:flex;align-items:center;gap:11px;width:100%;text-align:left;border:0;
  background:transparent;color:#bcc9c6;font-family:var(--fb);font-size:14px;cursor:pointer;
  padding:9px 11px;border-radius:8px;margin-bottom:2px;transition:background .15s,color .15s}
.ls-navitem:hover{background:#1f2e2b;color:#fff}
.ls-navitem.on{background:var(--petrol);color:#fff}
.ls-navitem .ix{font-family:var(--fm);font-size:11px;color:#7e918d;margin-left:auto}
.ls-navitem.on .ix{color:#bfe0db}
.ls-navfoot{margin-top:26px;padding-top:18px;border-top:1px solid #26332f;
  font-size:11.5px;color:#6f827e;line-height:1.7}

/* ---- main ---- */
.ls-main{flex:1 1 auto;min-width:0;padding:40px 52px 90px}
.ls-eyebrow{font-family:var(--fm);font-size:11px;letter-spacing:2px;text-transform:uppercase;
  color:var(--ember);font-weight:500}
.ls-h1{font-family:var(--fd);font-weight:700;font-size:38px;line-height:1.08;margin:10px 0 0;
  letter-spacing:-.5px}
.ls-h2{font-family:var(--fd);font-weight:600;font-size:23px;margin:0 0 4px;letter-spacing:-.2px}
.ls-h3{font-family:var(--fd);font-weight:600;font-size:16px;margin:0 0 6px}
.ls-lead{font-size:17px;color:#33403d;max-width:62ch;margin:16px 0 0}
.ls-p{margin:10px 0 0;max-width:68ch;color:#2c3936}
.ls-muted{color:var(--slate)}
.ls-mono{font-family:var(--fm)}

.ls-divider{height:1px;background:var(--line);margin:34px 0}

/* hero weave */
.ls-hero{display:grid;grid-template-columns:1.1fr .9fr;gap:36px;align-items:center;margin-top:8px}
.ls-weave-wrap{background:var(--surface);border:1px solid var(--line);border-radius:14px;
  padding:18px 20px 14px;overflow:hidden}
.ls-weave-cap{font-family:var(--fm);font-size:11px;color:var(--slate);letter-spacing:.4px;
  display:flex;justify-content:space-between;margin-top:6px}

/* cards / grids */
.ls-grid3{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;margin-top:22px}
.ls-grid2{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:18px}
.ls-card{background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:18px}
.ls-card .ic{width:34px;height:34px;border-radius:8px;background:var(--petrol-tint);
  color:var(--petrol-deep);display:grid;place-items:center;margin-bottom:12px}
.ls-stat{display:flex;gap:26px;flex-wrap:wrap;margin-top:24px}
.ls-stat > div{min-width:88px}
.ls-stat .n{font-family:var(--fd);font-weight:700;font-size:30px;color:var(--petrol-deep);line-height:1}
.ls-stat .l{font-family:var(--fm);font-size:10.5px;letter-spacing:1px;text-transform:uppercase;
  color:var(--slate);margin-top:6px}

/* tabs */
.ls-tabs{display:flex;gap:4px;border-bottom:1px solid var(--line);margin:26px 0 22px;flex-wrap:wrap}
.ls-tab{border:0;background:transparent;font-family:var(--fb);font-size:14px;color:var(--slate);
  padding:10px 14px;cursor:pointer;border-bottom:2px solid transparent;margin-bottom:-1px}
.ls-tab:hover{color:var(--ink)}
.ls-tab.on{color:var(--petrol-deep);border-bottom-color:var(--ember);font-weight:600}

/* doc list (PRD/ADR) */
.ls-row{display:flex;align-items:flex-start;gap:16px;width:100%;text-align:left;cursor:pointer;
  background:var(--surface);border:1px solid var(--line);border-radius:11px;padding:16px 18px;
  margin-bottom:10px;transition:border-color .15s,transform .05s}
.ls-row:hover{border-color:var(--petrol)}
.ls-row .id{font-family:var(--fm);font-size:12px;color:var(--petrol-deep);font-weight:500;
  background:var(--petrol-tint);padding:4px 8px;border-radius:6px;white-space:nowrap;flex:0 0 auto}
.ls-row .body{flex:1 1 auto;min-width:0}
.ls-row .ttl{font-family:var(--fd);font-weight:600;font-size:15px}
.ls-row .sub{font-size:13.5px;color:var(--slate);margin-top:3px}
.ls-row .chev{color:var(--slate);margin-top:2px;flex:0 0 auto}
.ls-badge{font-family:var(--fm);font-size:10px;letter-spacing:.6px;text-transform:uppercase;
  padding:3px 7px;border-radius:5px;font-weight:500;white-space:nowrap}
.ls-badge.ok{background:#e0efe7;color:var(--ok)}
.ls-badge.prop{background:#f4eed6;color:var(--propose)}

/* detail panel */
.ls-detail{background:var(--surface);border:1px solid var(--line);border-radius:13px;
  padding:26px 30px;margin-top:6px}
.ls-back{border:0;background:transparent;color:var(--petrol-deep);font-family:var(--fm);
  font-size:12px;cursor:pointer;padding:0;margin-bottom:14px;letter-spacing:.4px}
.ls-back:hover{text-decoration:underline}
.ls-field{margin-top:20px}
.ls-field .k{font-family:var(--fm);font-size:11px;letter-spacing:1.4px;text-transform:uppercase;
  color:var(--ember);font-weight:500;margin-bottom:7px}
.ls-ul{margin:8px 0 0;padding-left:0;list-style:none}
.ls-ul li{position:relative;padding-left:20px;margin:7px 0;color:#2c3936}
.ls-ul li:before{content:"";position:absolute;left:2px;top:9px;width:6px;height:6px;
  border-radius:2px;background:var(--petrol);transform:rotate(45deg)}

/* mock frame */
.ls-mockbar{display:flex;gap:4px;flex-wrap:wrap;margin:18px 0 14px}
.ls-mockchip{border:1px solid var(--line);background:var(--surface);font-family:var(--fm);
  font-size:12px;color:var(--slate);padding:7px 13px;border-radius:8px;cursor:pointer}
.ls-mockchip.on{background:var(--ink);color:#fff;border-color:var(--ink)}
.ls-frame{border:1px solid var(--line);border-radius:13px;overflow:hidden;background:#fff;
  box-shadow:0 1px 0 rgba(0,0,0,.02)}
.ls-frame-top{display:flex;align-items:center;gap:8px;padding:11px 15px;background:var(--surface-2);
  border-bottom:1px solid var(--line)}
.ls-dot{width:10px;height:10px;border-radius:50%}
.ls-frame-url{font-family:var(--fm);font-size:11.5px;color:var(--slate);margin-left:8px}
.ls-frame iframe{width:100%;height:560px;border:0;display:block;background:#fff}
.ls-mocknote{font-size:13px;color:var(--slate);margin-top:12px;max-width:72ch}

/* phase plan */
.ls-gate{display:flex;gap:16px;align-items:flex-start;background:var(--ember-tint);
  border:1px solid #e7c3b2;border-radius:13px;padding:18px 22px;margin-top:10px}
.ls-gate .ic{flex:0 0 auto;width:36px;height:36px;border-radius:9px;background:var(--ember);
  color:#fff;display:grid;place-items:center}
.ls-phase{display:grid;grid-template-columns:64px 1fr;gap:18px;margin-top:18px}
.ls-phase .num{font-family:var(--fd);font-weight:700;font-size:15px;color:#fff;background:var(--petrol);
  border-radius:10px;height:46px;display:grid;place-items:center}
.ls-phase .num.done{background:var(--ink)}
.ls-pcard{background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:16px 20px}
.ls-pmeta{font-family:var(--fm);font-size:11px;color:var(--slate);letter-spacing:.5px;margin-top:4px}
.ls-tag{display:inline-block;font-family:var(--fm);font-size:11px;color:var(--petrol-deep);
  background:var(--petrol-tint);border-radius:5px;padding:3px 8px;margin:3px 5px 0 0}
.ls-exit{font-size:13px;color:#2c3936;margin-top:10px;padding-top:10px;border-top:1px dashed var(--line-soft)}
.ls-exit b{font-family:var(--fm);font-size:10.5px;letter-spacing:1px;text-transform:uppercase;
  color:var(--ember);font-weight:500}

/* code-ish block */
.ls-code{font-family:var(--fm);font-size:12.5px;background:var(--ink);color:#cfe3df;
  border-radius:11px;padding:18px 20px;overflow-x:auto;line-height:1.7;margin-top:14px;white-space:pre}
.ls-code .c{color:#7e948f}
.ls-code .k{color:#e7a07e}

.ls-mobnav{display:none}
@media (max-width:920px){
  .ls-nav{display:none}
  .ls-shell{flex-direction:column}
  .ls-main{padding:24px 20px 70px}
  .ls-hero{grid-template-columns:1fr}
  .ls-grid3,.ls-grid2{grid-template-columns:1fr}
  .ls-h1{font-size:30px}
  .ls-mobnav{display:flex;gap:6px;overflow-x:auto;padding:14px 16px;background:var(--ink);
    position:sticky;top:0;z-index:5}
  .ls-mobnav button{flex:0 0 auto;border:0;background:#22312d;color:#cfdad7;font-family:var(--fm);
    font-size:12px;padding:8px 13px;border-radius:8px;cursor:pointer}
  .ls-mobnav button.on{background:var(--ember);color:#fff}
}
.ls-navitem:focus-visible,.ls-tab:focus-visible,.ls-row:focus-visible,.ls-mockchip:focus-visible,
.ls-back:focus-visible{outline:2px solid var(--ember);outline-offset:2px}
@media (prefers-reduced-motion:reduce){.ls-weave path{animation:none !important;stroke-dashoffset:0 !important}}
.ls-weave path.draw{stroke-dasharray:620;stroke-dashoffset:620;animation:lsdraw 1.6s ease forwards}
.ls-weave path.d2{animation-delay:.12s}.ls-weave path.d3{animation-delay:.24s}
.ls-weave path.d4{animation-delay:.36s}.ls-weave path.d5{animation-delay:.48s}
.ls-weave path.spine{animation-delay:.55s}
@keyframes lsdraw{to{stroke-dashoffset:0}}
`;

/* ----------------------------- the weave signature ----------------------------- */
function Weave() {
  const sources = ["GitHub", "GitLab", "Bitbucket", "Gitea", "Azure DevOps"];
  const ys = [24, 62, 100, 138, 176];
  return (
    <div className="ls-weave-wrap">
      <svg className="ls-weave" viewBox="0 0 560 200" width="100%" height="auto" role="img"
        aria-label="Five git providers converging into one index">
        {ys.map((y, i) => (
          <text key={"t" + i} x="6" y={y + 4} fontFamily="var(--fm)" fontSize="11" fill="#5b6b68">
            {sources[i]}
          </text>
        ))}
        {ys.map((y, i) => (
          <path key={"p" + i} className={`draw d${i + 1}`}
            d={`M104 ${y} C 230 ${y}, 250 100, 372 100`} fill="none"
            stroke={i === 2 ? "#cf5a32" : "#0e5c5a"} strokeWidth={i === 2 ? 2.4 : 1.7}
            strokeOpacity={i === 2 ? 0.95 : 0.6} />
        ))}
        <path className="draw spine" d="M372 100 L498 100" fill="none" stroke="#0a403f" strokeWidth="6" />
        <circle cx="372" cy="100" r="6" fill="#0a403f" />
        <circle cx="498" cy="100" r="9" fill="#cf5a32" />
        <text x="468" y="86" fontFamily="var(--fm)" fontSize="11" fill="#0a403f">index</text>
      </svg>
      <div className="ls-weave-cap">
        <span>5 sources · anything you can clone</span>
        <span>→ one woven, queryable corpus</span>
      </div>
    </div>
  );
}

/* ----------------------------- DATA ----------------------------- */
const PRDS = [
  {
    id: "PRD-001", title: "Multi-source ingestion", scope: "MVP",
    objective:
      "Connect to GitHub, GitLab, Bitbucket, Gitea and Azure DevOps, let an operator pick repositories or whole orgs/groups, and pull their documentation into one corpus — without cloning anything the system does not need.",
    stories: [
      "As a platform operator, I connect a provider with a read-only credential and see the orgs, groups and projects I can reach.",
      "As an operator, I select repositories (or a whole org) and start a scan; I can watch progress and per-repo status.",
      "As a security reviewer, I can confirm the system only fetches documentation files and that any leaked secret is caught before it is indexed.",
    ],
    reqs: [
      "Provider abstraction: discovery + auth per provider behind one interface; content pulled uniformly via git (blobless sparse checkout of markdown).",
      "Credentials stored encrypted (OS keychain on desktop, secrets manager in cloud); prefer scoped, read-only, short-lived tokens.",
      "Secret scanning on every file before it enters the index; flagged files are quarantined, not embedded.",
      "Incremental sync: diff last-indexed commit → HEAD; webhook-triggered and scheduled refresh.",
    ],
    accept: [
      "An operator connects each of the five providers and selects repos in under 5 minutes.",
      "A repo with a planted API key never appears in query results; it surfaces on the quarantine list instead.",
      "A push to a tracked repo updates the index within the configured refresh window.",
    ],
    metrics: ["Time-to-first-index < 10 min for a 50-repo org", "Re-scan touches only changed files (>90% skipped on no-op runs)"],
  },
  {
    id: "PRD-002", title: "Knowledge base & Ask", scope: "MVP",
    objective:
      "Turn the corpus into a retrieval-augmented knowledge base a developer can ask questions of in plain language, and get back an answer that always cites the exact repo, file and commit it came from.",
    stories: [
      "As a developer, I ask 'how do we rotate service tokens?' and get an answer grounded in our own docs with links to the source.",
      "As a developer, I can tell when an answer is drawn from a stale or contradictory doc, and jump to the source to judge for myself.",
      "As a tech lead, I trust that a person only retrieves content from repos they are allowed to see.",
    ],
    reqs: [
      "Markdown-aware structural chunking with heading breadcrumbs preserved on every chunk.",
      "Hybrid retrieval (dense + keyword/BM25) with a reranking pass over the top candidates.",
      "Every answer renders inline citations → repo · path · commit, each linking back to the portal source.",
      "Retrieval is filtered by the asking user's source permissions (ACL propagation).",
      "Freshness and conflict signals surfaced when sources disagree or a doc lags its repo.",
    ],
    accept: [
      "Answers carry at least one resolvable citation; 'no grounded answer' is returned rather than a guess when retrieval is weak.",
      "A user cannot retrieve a chunk from a repo they lack access to, verified by test.",
      "Golden-question eval set runs in CI; retrieval quality is tracked release over release.",
    ],
    metrics: ["Answer-with-citation rate = 100%", "Eval nDCG@10 tracked, no regressions merged", "p95 query latency < 3s (local model runtime)"],
  },
  {
    id: "PRD-003", title: "Federated docs portal", scope: "MVP+",
    objective:
      "Render the whole corpus as one browsable documentation site — grouped by source, fully searchable, with cross-repo links that actually resolve inside the portal.",
    stories: [
      "As a new hire, I browse all of engineering's docs in one place instead of opening twelve repos.",
      "As a reader, a link from repo A's doc to repo B's doc takes me to the right page in the portal, not a 404.",
      "As a maintainer, Mermaid diagrams, code blocks and frontmatter render the way they do on the host.",
    ],
    reqs: [
      "Markdown rendering with Mermaid, syntax highlighting, frontmatter and image handling.",
      "Cross-repo link rewriting so inter-doc references resolve within the portal.",
      "Source tree grouped by provider → org → repo → path; full-text + semantic search in the same box.",
      "Each page shows provenance: source repo, path, commit, last modified.",
    ],
    accept: [
      "A known set of cross-repo links resolve correctly in the portal.",
      "Search returns both exact-keyword and semantically-related pages.",
    ],
    metrics: ["Cross-repo link resolution > 95%", "Portal is the entry point for >50% of doc reads within a quarter"],
  },
  {
    id: "PRD-004", title: "MCP server for coding agents", scope: "Differentiator",
    objective:
      "Expose the knowledge base as a Model Context Protocol server so a developer's coding agent (Claude Code, Cursor, others) can query the federated docs inline while writing code — the highest-leverage way to 'supplement development work'.",
    stories: [
      "As a developer, my coding agent answers 'how do we use the billing client?' from our own docs without me leaving the editor.",
      "As a developer, the agent prefers our consumption-oriented usage docs over generic guesses.",
      "As an admin, the MCP endpoint respects the same permissions and audit logging as the web app.",
    ],
    reqs: [
      "MCP server exposing search + fetch tools over the same retrieval stack and ACL model.",
      "Usage/consumption docs and anti-pattern sections weighted highest for agent retrieval.",
      "Same citation/provenance returned to the agent as to a human.",
      "Per-token / per-call audit logging and rate limiting.",
    ],
    accept: [
      "A connected agent retrieves and cites internal docs during a coding session.",
      "MCP retrieval honors the connecting identity's permissions.",
    ],
    metrics: ["Agent answer grounded-in-our-docs rate", "MCP daily active editors"],
  },
];

const ADRS = [
  {
    id: "ADR-001", status: "ok", title: "One Go binary serves API and embedded frontend",
    context:
      "The product must run on a single laptop, inside a company's cloud, and as an enterprise service — without maintaining three separate deployment stories.",
    decision:
      "Ship a single Go binary that serves both the JSON/MCP API and the static frontend. That one artifact is the Docker image, the local run, and the core inside any desktop shell.",
    consequences: [
      "Trivial deploy: one process, one port, tiny image.",
      "Frontend is built and embedded at compile time.",
      "Heavy ML work must live outside the binary (see ADR-004).",
    ],
    alts: "Separate microservices per layer (rejected for MVP — operational weight with no early benefit).",
  },
  {
    id: "ADR-002", status: "ok", title: "Extract content via git, not per-provider file APIs",
    context:
      "Five providers each have a different REST file API. We only want documentation, not whole repos.",
    decision:
      "Use provider APIs only for discovery and auth. Pull content with a blobless, sparse git checkout (filter blobs, sparse-checkout markdown). go-git performs this in-process.",
    consequences: [
      "One uniform content path across all providers.",
      "Pull only the files we want, plus real git metadata (commit, last-modified) for citations and freshness.",
      "Per-provider code is confined to discovery/auth, which can't be avoided anyway.",
    ],
    alts: "Per-provider file-content APIs (rejected — five code paths, no history, awkward pagination).",
  },
  {
    id: "ADR-003", status: "ok", title: "Pluggable storage seam: sqlite-vec local, pgvector cloud",
    context: "The same product spans a zero-server laptop install and a durable enterprise database.",
    decision:
      "Define one storage interface with two implementations: sqlite-vec (single file, no server) for local/single-user, pgvector (vectors + metadata + full-text in one Postgres) for company/cloud.",
    consequences: [
      "Laptop install needs no external services.",
      "Enterprise gets boring, durable, ACL-friendly storage.",
      "Hybrid retrieval must be expressible on both backends.",
    ],
    alts: "A dedicated vector DB (Qdrant/Milvus/LanceDB) as the only option — kept as a scale-out path, not the default.",
  },
  {
    id: "ADR-004", status: "ok", title: "Pluggable model runtime; embeddings over HTTP, not in Go",
    context:
      "The embedding/reranking ecosystem is Python-heavy, but Go is the right backend language and many buyers forbid sending internal docs to a third-party LLM.",
    decision:
      "Go talks HTTP to a model runtime behind a seam: a local server (TEI / Ollama) for air-gapped use, or a cloud API, swapped by base URL. No ML is embedded in the binary.",
    consequences: [
      "Fully-local operation is a first-class, supported mode — a sales requirement, not a nice-to-have.",
      "Single deployable artifact preserved.",
      "Runtime is an operational dependency to document and size.",
    ],
    alts: "ONNX runtime inside Go (rejected — fights the ecosystem); Python sidecar as default (kept optional).",
  },
  {
    id: "ADR-005", status: "ok", title: "BGE-M3 as the default embedding model, with a reranker and an eval harness",
    context:
      "Retrieval quality is the whole product. Leaderboards shift constantly and the right model is corpus-dependent.",
    decision:
      "Default to BGE-M3 (self-hostable, dense + sparse in one model → hybrid falls out) plus a reranker. Offer code-tuned options (Qwen3-Embedding for self-host, voyage-code-3 if cloud egress is allowed). Build a golden-question eval harness from day one and let it gate model/chunking changes.",
    consequences: [
      "Hybrid retrieval is available from one model.",
      "Model is swappable; the eval harness is the arbiter, not a leaderboard.",
    ],
    alts: "Pick a single model and freeze it (rejected — can't tell if changes help without evals).",
  },
  {
    id: "ADR-006", status: "ok", title: "Hybrid retrieval with reranking",
    context: "Dense-only retrieval under-performs on exact terms, versions and error strings common in dev docs.",
    decision: "Fuse dense similarity with keyword/BM25, then rerank the top candidates down to the final context set; filter by metadata at query time.",
    consequences: ["Better recall on technical queries.", "More moving parts to tune via the eval harness."],
    alts: "Pure vector search (rejected on quality).",
  },
  {
    id: "ADR-007", status: "ok", title: "Markdown-aware structural chunking",
    context: "Fixed-size chunking destroys the structure markdown gives us for free.",
    decision:
      "Split on heading boundaries, never inside fenced code; prepend the heading breadcrumb (Repo > Section > Subsection) to each chunk; carry frontmatter, path and commit as metadata.",
    consequences: ["Isolated chunks keep their context.", "Chunker must understand markdown, not just bytes."],
    alts: "Fixed-token windows (rejected).",
  },
  {
    id: "ADR-008", status: "ok", title: "Propagate source ACLs into the index",
    context:
      "The knowledge base inherits the sensitivity of its sources. Unfiltered retrieval would turn it into a data-exfiltration tool.",
    decision:
      "Store source repo + visibility on every chunk and filter retrieval by the asking identity's permissions — across the web app and the MCP server alike.",
    consequences: [
      "Passes the first question enterprise security review will ask.",
      "Permission model is genuinely hard; needs its own design spike.",
    ],
    alts: "Index everything, gate only at the UI (rejected — leaks via API/MCP).",
  },
  {
    id: "ADR-009", status: "prop", title: "Desktop shell via Wails (Go-native), with Tauri as fallback",
    context: "A native install needs local keychain/SSH access and 'no server to start' — but we don't want a second backend language.",
    decision:
      "Wrap the existing Go binary with Wails (Go + OS webview) for the desktop shell. Tauri (sidecar the Go binary) is the fallback if we need it; Electron is rejected on footprint. A PWA covers installable/offline reading on the web.",
    consequences: ["Desktop app with no new core language.", "Wails is younger than Electron; risk tracked."],
    alts: "Electron (rejected — bundles Chromium, heavy); pure Tauri+Rust (adds a language).",
  },
  {
    id: "ADR-010", status: "ok", title: "Adopt AGENTS.md / llms.txt; consume every agent file; don't mint a standard",
    context:
      "AGENTS.md is the established, Linux-Foundation-stewarded standard for working IN a repo; llms.txt indexes docs. There's a real gap for consumption-oriented 'how to USE this as a dependency' files (e.g. pirn's AGENTIC_USE.md).",
    decision:
      "Consume AGENTS.md, CLAUDE.md, llms.txt, README and consumption files as high-signal during ingestion. Emit an llms.txt for the portal. Don't fork a new filename standard; if we promote a consumption convention, align it with where the ecosystem is heading.",
    consequences: [
      "Rides existing adoption instead of fighting it.",
      "Consumption docs and anti-pattern sections become the highest-value chunks for agent retrieval.",
    ],
    alts: "Define and push AGENTIC_USE.md as the standard (deferred — own the reading/ranking, not the filename war).",
  },
  {
    id: "ADR-011", status: "ok", title: "Expose the KB as an MCP server as a first-class surface",
    context: "'Supplement development work' in practice means feeding coding agents inline, not a separate chat tab.",
    decision: "Treat the MCP server as a primary serving face alongside the portal and the Ask UI, over the same retrieval + ACL stack.",
    consequences: ["Highest-leverage delivery of the query goal.", "Auth/audit must cover a non-browser client."],
    alts: "Chat UI only (rejected — misses where developers actually work).",
  },
  {
    id: "ADR-012", status: "ok", title: "Secret scanning is part of ingestion, not an afterthought",
    context: "Docs leak credentials more often than expected; an LLM will happily recite them.",
    decision: "Scan and redact/quarantine on the way in, before chunking and embedding.",
    consequences: ["Leaked secrets never reach the index.", "Scanner adds ingestion cost and a quarantine surface to manage."],
    alts: "Scan after indexing (rejected — already exposed).",
  },
];

/* ----------------------------- HTML mockups (real HTML, rendered in iframe) ----------------------------- */
const SHELLCSS = `
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:'IBM Plex Sans',system-ui,sans-serif;color:#16211f;background:#fff;font-size:14px}
.mono{font-family:'IBM Plex Mono',monospace}
.t{display:flex;align-items:center;gap:10px;padding:12px 18px;border-bottom:1px solid #e2e8e6;background:#f4f7f6}
.t .logo{width:22px;height:22px;border-radius:5px;background:#cf5a32;color:#fff;display:grid;place-items:center;font-weight:700;font-size:12px;font-family:'Space Grotesk'}
.t .nm{font-family:'Space Grotesk';font-weight:700;font-size:15px}
.t .sp{flex:1}
.t a{color:#5b6b68;text-decoration:none;font-size:13px;padding:6px 10px;border-radius:7px}
.t a.on{background:#dcebe8;color:#0a403f;font-weight:600}
.eyebrow{font-family:'IBM Plex Mono';font-size:10px;letter-spacing:1.5px;text-transform:uppercase;color:#cf5a32}
.btn{background:#0e5c5a;color:#fff;border:0;border-radius:8px;padding:9px 15px;font-size:13px;font-weight:600;cursor:pointer;font-family:inherit}
.btn.ghost{background:#fff;color:#0a403f;border:1px solid #d2dbd8}
.badge{font-family:'IBM Plex Mono';font-size:10px;padding:3px 7px;border-radius:5px}
.cite{display:inline-flex;align-items:center;gap:5px;font-family:'IBM Plex Mono';font-size:11px;background:#dcebe8;color:#0a403f;border-radius:5px;padding:2px 7px;text-decoration:none;vertical-align:middle}
`;

const MOCK_SOURCES = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><title>Lodestar · Sources</title>
<style>
@import url('https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
:root{
  --void:#070c1b; --void2:#0b1230; --panel:rgba(13,21,48,.72); --panel2:rgba(16,24,54,.55);
  --astral:#d2dbf7; --astral-dim:#9aa6d4; --haze:#6b79ad; --haze-dim:#37436f;
  --gold:#f5cb61; --gold-soft:#f7dd9a; --gold-dim:#9c7e36;
  --drift:#ec7a4e; --line:rgba(124,144,206,.12); --line-key:rgba(124,144,206,.22);
  --fd:'Fraunces',Georgia,serif; --fb:'Hanken Grotesk',system-ui,sans-serif; --fm:'Space Mono',ui-monospace,monospace;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{font-family:var(--fb);color:var(--astral);min-height:100vh;
  background:radial-gradient(120% 90% at 50% 12%, #11183a 0%, #0a1026 44%, #060a18 80%, #04070f 100%);}
body:before{content:"";position:fixed;inset:0;pointer-events:none;opacity:.55;z-index:0;
  background:radial-gradient(38% 50% at 76% 22%, rgba(95,80,160,.16), transparent 70%),
             radial-gradient(34% 44% at 18% 78%, rgba(40,90,120,.13), transparent 70%);}
#starfield{position:fixed;inset:0;z-index:0;pointer-events:none}
.wrap{position:relative;z-index:2;max-width:1180px;margin:0 auto;padding:0 26px 60px}

/* top bar */
.topbar{position:relative;z-index:3;display:flex;align-items:center;gap:14px;height:62px;
  max-width:1180px;margin:0 auto;padding:0 26px}
.mark{display:flex;align-items:center;gap:11px}
.sigil{width:24px;height:24px;position:relative}
.sigil:before,.sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.sigil:before{width:2px;height:24px;box-shadow:0 0 10px 1px var(--gold)}
.sigil:after{width:24px;height:2px;box-shadow:0 0 10px 1px var(--gold)}
.sigil i{position:absolute;inset:0;margin:auto;width:6px;height:6px;border-radius:50%;
  background:var(--gold-soft);box-shadow:0 0 13px 3px var(--gold);z-index:2}
.wordmark{font-family:var(--fd);font-weight:500;font-size:20px}.wordmark em{font-style:italic;color:var(--gold-soft)}
.nav{margin-left:18px;display:flex;gap:6px}
.nav a{color:var(--haze);text-decoration:none;font-size:13.5px;padding:7px 12px;border-radius:8px}
.nav a.on{color:var(--gold-soft);background:rgba(245,203,97,.08)}
.nav a:hover{color:var(--astral)}
.spacer{flex:1}
.readout{font-family:var(--fm);font-size:11px;color:var(--haze);letter-spacing:.4px}
.readout b{color:var(--astral-dim);font-weight:400}

/* type */
.eyebrow{font-family:var(--fm);font-size:11px;letter-spacing:3px;text-transform:uppercase;color:var(--gold);opacity:.9}
h1.title{font-family:var(--fd);font-weight:500;font-size:30px;line-height:1.1;margin:8px 0 4px;letter-spacing:.2px}
.lede{color:var(--astral-dim);font-size:14.5px;max-width:64ch}
.sect{font-family:var(--fm);font-size:10.5px;letter-spacing:2px;text-transform:uppercase;color:var(--haze);margin:26px 0 12px}

/* primitives */
.panel{background:var(--panel);backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);
  border:1px solid rgba(150,170,230,.14);border-radius:14px}
.btn{display:inline-flex;align-items:center;gap:8px;border:0;cursor:pointer;
  background:linear-gradient(180deg,var(--gold-soft),var(--gold));color:#2a1f06;
  font-family:var(--fb);font-weight:600;font-size:13.5px;padding:10px 16px;border-radius:9px;
  box-shadow:0 0 22px -8px var(--gold)}
.btn:hover{filter:brightness(1.06)}
.btn.ghost{background:transparent;color:var(--astral-dim);border:1px solid rgba(150,170,230,.22);box-shadow:none}
.chip{font-family:var(--fm);font-size:10.5px;padding:3px 8px;border-radius:6px;letter-spacing:.4px}
.chip.gold{background:rgba(245,203,97,.13);color:var(--gold-soft)}
.chip.dim{background:rgba(120,140,200,.10);color:var(--haze)}
.chip.drift{background:rgba(236,122,78,.14);color:var(--drift)}
.mono{font-family:var(--fm)}

/* star glyph — a doc as a star */
.star{position:relative;display:inline-block;width:var(--s,9px);height:var(--s,9px);border-radius:50%;
  background:var(--astral);box-shadow:0 0 calc(var(--s,9px)*1.1) calc(var(--s,9px)*.25) rgba(210,219,247,.6)}
.star.lode{background:var(--gold-soft);box-shadow:0 0 16px 4px var(--gold)}
.star.drift{background:var(--drift);box-shadow:0 0 11px 3px rgba(236,122,78,.7)}
.star.dim{opacity:.4;box-shadow:none}
.star.occ{background:#394569;box-shadow:none;opacity:.6}
.star.occ:after{content:"";position:absolute;inset:-3px;border-radius:50%;border:1px solid var(--drift);
  -webkit-mask:linear-gradient(45deg,transparent 46%,#000 46%,#000 54%,transparent 54%);}

@media (prefers-reduced-motion:no-preference){
  .tw{animation:tw var(--d,4s) ease-in-out infinite alternate}
  @keyframes tw{from{opacity:.6}to{opacity:1}}
}
@media (max-width:760px){ .nav{display:none} h1.title{font-size:24px} }

.obs{display:grid;grid-template-columns:repeat(5,1fr);gap:12px;margin-top:6px}
.obscard{padding:16px 14px;text-align:center}
.obscard .nm{font-family:var(--fd);font-size:15px;margin-top:9px}
.obscard .st{font-family:var(--fm);font-size:10px;margin-top:7px}
.obscard.on{border-color:rgba(245,203,97,.4);box-shadow:0 0 30px -16px var(--gold)}
.obscard.on .st{color:var(--gold-soft)} .obscard .st.off{color:var(--haze)}
.cluster{width:38px;height:38px;margin:0 auto;position:relative}
.cluster .s{position:absolute;width:5px;height:5px;border-radius:50%;background:var(--haze)}
.obscard.on .cluster .s{background:var(--gold-soft);box-shadow:0 0 7px 1px var(--gold)}
.catbar{display:flex;align-items:center;justify-content:space-between;margin:22px 0 10px}
.repo{display:flex;align-items:center;gap:14px;padding:14px 16px;margin-bottom:8px}
.repo .glyph{width:30px;height:30px;position:relative;flex:0 0 auto}
.repo .meta{flex:1}.repo .meta .n{font-family:var(--fd);font-size:15.5px}
.repo .meta .p{font-family:var(--fm);font-size:11px;color:var(--haze);margin-top:2px}
.repo .mag{font-family:var(--fm);font-size:12px;color:var(--astral-dim)}
.repo .cm{font-family:var(--fm);font-size:11px;color:var(--haze)}
.charting{color:var(--gold-soft)}
</style></head><body>
<svg id="starfield" preserveAspectRatio="xMidYMid slice" aria-hidden="true"></svg>
<div class="topbar"><div class="mark"><span class="sigil"><i></i></span><span class="wordmark">Lode<em>star</em></span></div>
<nav class="nav"><a class="on">Sources</a><a class="">Portal</a><a class="">Ask</a><a class="">Index</a></nav><div class="spacer"></div>
<div class="readout">FIELD OF VIEW &nbsp;<b>5 constellations · 21 stars · 2 providers</b></div></div>
<div class="wrap">
<div class="eyebrow">Step 01 · Charting</div>
<h1 class="title">Chart new constellations</h1>
<p class="lede">Point an observatory at a provider, then choose the repositories to chart. Each one becomes a constellation in your sky — Lodestar pulls only the documentation.</p>

<div class="sect">Observatories</div>
<div class="obs">
  <div class="panel obscard on"><div class="cluster"><span class="s" style="left:6px;top:8px"></span><span class="s" style="left:20px;top:4px"></span><span class="s" style="left:28px;top:18px"></span><span class="s" style="left:14px;top:24px"></span></div><div class="nm">GitHub</div><div class="st">● charting</div></div>
  <div class="panel obscard on"><div class="cluster"><span class="s" style="left:8px;top:6px"></span><span class="s" style="left:24px;top:12px"></span><span class="s" style="left:16px;top:26px"></span></div><div class="nm">GitLab</div><div class="st">● charting</div></div>
  <div class="panel obscard"><div class="cluster"><span class="s" style="left:10px;top:10px"></span><span class="s" style="left:24px;top:20px"></span></div><div class="nm">Bitbucket</div><div class="st off">+ connect</div></div>
  <div class="panel obscard"><div class="cluster"><span class="s" style="left:8px;top:14px"></span><span class="s" style="left:26px;top:8px"></span></div><div class="nm">Gitea</div><div class="st off">+ connect</div></div>
  <div class="panel obscard"><div class="cluster"><span class="s" style="left:12px;top:8px"></span><span class="s" style="left:22px;top:22px"></span></div><div class="nm">Azure DevOps</div><div class="st off">+ connect</div></div>
</div>

<div class="catbar"><div class="mono" style="font-size:12px;color:var(--haze)">github.com/acme · 3 of 41 constellations selected</div>
<button class="btn">Chart selected →</button></div>

<div class="panel repo"><div class="glyph"><span class="star lode tw" style="--s:9px;position:absolute;left:11px;top:11px"></span></div>
  <div class="meta"><div class="n">platform-core</div><div class="p">/docs · AGENTS.md · llms.txt</div></div>
  <div class="mag">214 stars</div><span class="chip gold">charted</span></div>
<div class="panel repo"><div class="glyph"><span class="star tw" style="--s:7px;position:absolute;left:12px;top:12px"></span></div>
  <div class="meta"><div class="n">billing-service</div><div class="p">/docs · USAGE.md</div></div>
  <div class="mag">63 stars</div><span class="chip dim charting">charting…</span></div>
<div class="panel repo"><div class="glyph"><span class="star dim" style="--s:7px;position:absolute;left:12px;top:12px"></span></div>
  <div class="meta"><div class="n">design-system</div><div class="p">/README.md · /docs</div></div>
  <div class="mag">88 stars</div><span class="chip dim">queued</span></div>
<div class="panel repo" style="opacity:.55"><div class="glyph"><span class="star occ" style="--s:7px;position:absolute;left:12px;top:12px"></span></div>
  <div class="meta"><div class="n">legacy-monolith</div><div class="p">/docs (archived)</div></div>
  <div class="mag">—</div><span class="chip dim">skipped</span></div>
</div>
<script>
(function(){
  const sf=document.getElementById('starfield'); if(!sf) return;
  const NS='http://www.w3.org/2000/svg';
  const W=innerWidth,H=innerHeight;
  sf.setAttribute('viewBox','0 0 '+W+' '+H);
  let seed=20260618; const rnd=()=>{seed=(seed*1664525+1013904223)>>>0;return seed/4294967296;};
  const reduce=matchMedia('(prefers-reduced-motion:reduce)').matches;
  for(let i=0;i<150;i++){
    const x=rnd()*W,y=rnd()*H,r=rnd()*1.3+.2,o=rnd()*.6+.2;
    const c=document.createElementNS(NS,'circle');
    c.setAttribute('cx',x);c.setAttribute('cy',y);c.setAttribute('r',r);
    c.setAttribute('fill','#cdd7f5');c.setAttribute('opacity',o);
    if(!reduce && rnd()>.6){c.style.animation='tw '+(3+rnd()*4)+'s ease-in-out infinite alternate';}
    sf.appendChild(c);
  }
})();
</script></body></html>`;

const MOCK_PORTAL = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><title>Lodestar · Portal</title>
<style>
@import url('https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
:root{
  --void:#070c1b; --void2:#0b1230; --panel:rgba(13,21,48,.72); --panel2:rgba(16,24,54,.55);
  --astral:#d2dbf7; --astral-dim:#9aa6d4; --haze:#6b79ad; --haze-dim:#37436f;
  --gold:#f5cb61; --gold-soft:#f7dd9a; --gold-dim:#9c7e36;
  --drift:#ec7a4e; --line:rgba(124,144,206,.12); --line-key:rgba(124,144,206,.22);
  --fd:'Fraunces',Georgia,serif; --fb:'Hanken Grotesk',system-ui,sans-serif; --fm:'Space Mono',ui-monospace,monospace;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{font-family:var(--fb);color:var(--astral);min-height:100vh;
  background:radial-gradient(120% 90% at 50% 12%, #11183a 0%, #0a1026 44%, #060a18 80%, #04070f 100%);}
body:before{content:"";position:fixed;inset:0;pointer-events:none;opacity:.55;z-index:0;
  background:radial-gradient(38% 50% at 76% 22%, rgba(95,80,160,.16), transparent 70%),
             radial-gradient(34% 44% at 18% 78%, rgba(40,90,120,.13), transparent 70%);}
#starfield{position:fixed;inset:0;z-index:0;pointer-events:none}
.wrap{position:relative;z-index:2;max-width:1180px;margin:0 auto;padding:0 26px 60px}

/* top bar */
.topbar{position:relative;z-index:3;display:flex;align-items:center;gap:14px;height:62px;
  max-width:1180px;margin:0 auto;padding:0 26px}
.mark{display:flex;align-items:center;gap:11px}
.sigil{width:24px;height:24px;position:relative}
.sigil:before,.sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.sigil:before{width:2px;height:24px;box-shadow:0 0 10px 1px var(--gold)}
.sigil:after{width:24px;height:2px;box-shadow:0 0 10px 1px var(--gold)}
.sigil i{position:absolute;inset:0;margin:auto;width:6px;height:6px;border-radius:50%;
  background:var(--gold-soft);box-shadow:0 0 13px 3px var(--gold);z-index:2}
.wordmark{font-family:var(--fd);font-weight:500;font-size:20px}.wordmark em{font-style:italic;color:var(--gold-soft)}
.nav{margin-left:18px;display:flex;gap:6px}
.nav a{color:var(--haze);text-decoration:none;font-size:13.5px;padding:7px 12px;border-radius:8px}
.nav a.on{color:var(--gold-soft);background:rgba(245,203,97,.08)}
.nav a:hover{color:var(--astral)}
.spacer{flex:1}
.readout{font-family:var(--fm);font-size:11px;color:var(--haze);letter-spacing:.4px}
.readout b{color:var(--astral-dim);font-weight:400}

/* type */
.eyebrow{font-family:var(--fm);font-size:11px;letter-spacing:3px;text-transform:uppercase;color:var(--gold);opacity:.9}
h1.title{font-family:var(--fd);font-weight:500;font-size:30px;line-height:1.1;margin:8px 0 4px;letter-spacing:.2px}
.lede{color:var(--astral-dim);font-size:14.5px;max-width:64ch}
.sect{font-family:var(--fm);font-size:10.5px;letter-spacing:2px;text-transform:uppercase;color:var(--haze);margin:26px 0 12px}

/* primitives */
.panel{background:var(--panel);backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);
  border:1px solid rgba(150,170,230,.14);border-radius:14px}
.btn{display:inline-flex;align-items:center;gap:8px;border:0;cursor:pointer;
  background:linear-gradient(180deg,var(--gold-soft),var(--gold));color:#2a1f06;
  font-family:var(--fb);font-weight:600;font-size:13.5px;padding:10px 16px;border-radius:9px;
  box-shadow:0 0 22px -8px var(--gold)}
.btn:hover{filter:brightness(1.06)}
.btn.ghost{background:transparent;color:var(--astral-dim);border:1px solid rgba(150,170,230,.22);box-shadow:none}
.chip{font-family:var(--fm);font-size:10.5px;padding:3px 8px;border-radius:6px;letter-spacing:.4px}
.chip.gold{background:rgba(245,203,97,.13);color:var(--gold-soft)}
.chip.dim{background:rgba(120,140,200,.10);color:var(--haze)}
.chip.drift{background:rgba(236,122,78,.14);color:var(--drift)}
.mono{font-family:var(--fm)}

/* star glyph — a doc as a star */
.star{position:relative;display:inline-block;width:var(--s,9px);height:var(--s,9px);border-radius:50%;
  background:var(--astral);box-shadow:0 0 calc(var(--s,9px)*1.1) calc(var(--s,9px)*.25) rgba(210,219,247,.6)}
.star.lode{background:var(--gold-soft);box-shadow:0 0 16px 4px var(--gold)}
.star.drift{background:var(--drift);box-shadow:0 0 11px 3px rgba(236,122,78,.7)}
.star.dim{opacity:.4;box-shadow:none}
.star.occ{background:#394569;box-shadow:none;opacity:.6}
.star.occ:after{content:"";position:absolute;inset:-3px;border-radius:50%;border:1px solid var(--drift);
  -webkit-mask:linear-gradient(45deg,transparent 46%,#000 46%,#000 54%,transparent 54%);}

@media (prefers-reduced-motion:no-preference){
  .tw{animation:tw var(--d,4s) ease-in-out infinite alternate}
  @keyframes tw{from{opacity:.6}to{opacity:1}}
}
@media (max-width:760px){ .nav{display:none} h1.title{font-size:24px} }

.pgrid{display:grid;grid-template-columns:220px 1fr 210px;gap:18px;margin-top:18px;align-items:start}
.navi{padding:16px 14px}
.navi .grp{font-family:var(--fm);font-size:10px;letter-spacing:1.4px;text-transform:uppercase;color:var(--haze);margin:12px 0 8px}
.navi a{display:flex;align-items:center;gap:9px;color:var(--astral-dim);text-decoration:none;padding:6px 8px;border-radius:7px;font-size:13.5px}
.navi a:hover{background:rgba(120,140,200,.08)}
.navi a.on{background:rgba(245,203,97,.08);color:var(--gold-soft)}
.plate{padding:30px 34px;background:linear-gradient(180deg,rgba(15,22,50,.78),rgba(9,14,33,.78))}
.crumb{font-family:var(--fm);font-size:11px;color:var(--haze);margin-bottom:14px}
.plate h2{font-family:var(--fd);font-weight:500;font-size:26px;margin-bottom:6px}
.plate h3{font-family:var(--fd);font-weight:500;font-size:17px;margin:22px 0 8px}
.plate p{color:var(--astral-dim);line-height:1.66;margin:9px 0;max-width:60ch}
.plate code{font-family:var(--fm);font-size:12.5px;background:rgba(120,140,200,.12);padding:2px 5px;border-radius:4px;color:var(--astral)}
.constdiag{border:1px solid rgba(150,170,230,.18);border-radius:11px;padding:16px;margin:14px 0;background:rgba(8,12,28,.5)}
.sight-link{display:inline-flex;align-items:center;gap:7px;color:var(--gold-soft);text-decoration:none;
  font-size:13.5px;border-bottom:1px dashed var(--gold-dim);padding-bottom:1px}
.aside{padding:16px 14px}
.aside .h{font-family:var(--fm);font-size:10px;letter-spacing:1.4px;text-transform:uppercase;color:var(--haze);margin-bottom:9px}
.aside a{display:block;color:var(--astral-dim);text-decoration:none;font-size:13px;padding:3px 0}
.prov{font-family:var(--fm);font-size:11px;color:var(--haze);line-height:1.8;margin-top:14px;
  border-top:1px solid rgba(150,170,230,.12);padding-top:12px}
</style></head><body>
<svg id="starfield" preserveAspectRatio="xMidYMid slice" aria-hidden="true"></svg>
<div class="topbar"><div class="mark"><span class="sigil"><i></i></span><span class="wordmark">Lode<em>star</em></span></div>
<nav class="nav"><a class="">Sources</a><a class="on">Portal</a><a class="">Ask</a><a class="">Index</a></nav><div class="spacer"></div>
<div class="readout">FIELD OF VIEW &nbsp;<b>5 constellations · 21 stars · 2 providers</b></div></div>
<div class="wrap">
<div class="eyebrow">Constellation · platform-core</div>
<h1 class="title">Fly into a constellation</h1>
<p class="lede">Reading a doc is approaching one star up close. The whole corpus stays navigable around it; provenance and cross-references travel with the page.</p>
<div class="pgrid">
  <div class="panel navi">
    <div class="grp">GitHub · acme</div>
    <a class="on"><span class="star lode" style="--s:7px"></span> platform-core</a>
    <a style="padding-left:26px"><span class="star" style="--s:5px"></span> Architecture</a>
    <a style="padding-left:26px" class="on"><span class="star lode" style="--s:6px"></span> Token rotation</a>
    <a style="padding-left:26px"><span class="star" style="--s:5px"></span> Deployment</a>
    <a><span class="star" style="--s:6px"></span> billing-service</a>
    <a><span class="star dim" style="--s:5px"></span> design-system</a>
    <div class="grp">GitLab · acme-infra</div>
    <a><span class="star drift" style="--s:6px"></span> runbooks</a>
    <a><span class="star" style="--s:5px"></span> terraform-modules</a>
  </div>

  <div class="panel plate">
    <div class="crumb">platform-core / docs / architecture / Token rotation &nbsp;·&nbsp; 14ʰ22ᵐ +38°</div>
    <h2>Token rotation</h2>
    <p>Service tokens are minted by the <code>auth-broker</code> and rotate automatically on a rolling 24-hour window. Callers exchange a workload identity for a short-lived token at startup rather than holding a long-lived secret.</p>
    <h3>Flow</h3>
    <div class="constdiag mono" style="font-size:12px;color:var(--gold-soft);text-align:center">workload ✦ → auth-broker ✦ → (mint 24h) → service ✦ &nbsp; · &nbsp; refresh @ 18h</div>
    <h3>Rotation policy</h3>
    <p>Rotation is automatic. To force an early rotation, call <code>brokerctl rotate &lt;service&gt;</code>. For how the billing client consumes the broker, sight across to its usage note:</p>
    <p><a class="sight-link"><span class="star lode" style="--s:7px"></span> sight → billing-service / docs/USAGE.md</a></p>
  </div>

  <div class="panel aside">
    <div class="h">On this page</div>
    <a>Flow</a><a>Rotation policy</a>
    <div class="prov">repo · platform-core<br>path · /docs/architecture/tokens.md<br>commit · 3a91f0c<br>updated · 2h ago<br>coord · 14ʰ22ᵐ +38°</div>
  </div>
</div>
</div>
<script>
(function(){
  const sf=document.getElementById('starfield'); if(!sf) return;
  const NS='http://www.w3.org/2000/svg';
  const W=innerWidth,H=innerHeight;
  sf.setAttribute('viewBox','0 0 '+W+' '+H);
  let seed=20260618; const rnd=()=>{seed=(seed*1664525+1013904223)>>>0;return seed/4294967296;};
  const reduce=matchMedia('(prefers-reduced-motion:reduce)').matches;
  for(let i=0;i<150;i++){
    const x=rnd()*W,y=rnd()*H,r=rnd()*1.3+.2,o=rnd()*.6+.2;
    const c=document.createElementNS(NS,'circle');
    c.setAttribute('cx',x);c.setAttribute('cy',y);c.setAttribute('r',r);
    c.setAttribute('fill','#cdd7f5');c.setAttribute('opacity',o);
    if(!reduce && rnd()>.6){c.style.animation='tw '+(3+rnd()*4)+'s ease-in-out infinite alternate';}
    sf.appendChild(c);
  }
})();
</script></body></html>`;

const MOCK_ASK = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Lodestar · Sight a bearing</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap" rel="stylesheet">
<style>
:root{
  --void:#070c1b; --void2:#0b1230; --panel:rgba(13,21,48,.74); --panel-solid:#0d1530;
  --astral:#d2dbf7; --astral-dim:#9aa6d4; --haze:#6b79ad; --haze-dim:#37436f;
  --gold:#f5cb61; --gold-soft:#f7dd9a; --gold-dim:#9c7e36;
  --drift:#ec7a4e;
  --line:rgba(124,144,206,.10); --line-key:rgba(124,144,206,.22); --cross:rgba(150,168,224,.20);
  --fd:'Fraunces',Georgia,serif; --fb:'Hanken Grotesk',system-ui,sans-serif; --fm:'Space Mono',ui-monospace,monospace;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{
  font-family:var(--fb); color:var(--astral); overflow:hidden;
  background:
    radial-gradient(120% 80% at 50% 18%, #11183a 0%, #0a1026 42%, #060a18 78%, #04070f 100%);
}
body:before{ /* faint nebular wash, off-centre so it isn't symmetrical-default */
  content:""; position:fixed; inset:0; pointer-events:none; opacity:.5;
  background:
    radial-gradient(40% 50% at 72% 30%, rgba(95,80,160,.16), transparent 70%),
    radial-gradient(35% 45% at 22% 72%, rgba(40,90,120,.14), transparent 70%);
}

/* ---- top bar ---- */
.bar{position:fixed;top:0;left:0;right:0;height:60px;display:flex;align-items:center;
  gap:14px;padding:0 26px;z-index:40}
.mark{display:flex;align-items:center;gap:11px}
.sigil{width:26px;height:26px;position:relative}
.sigil:before,.sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.sigil:before{width:2px;height:26px;box-shadow:0 0 10px 1px var(--gold)}
.sigil:after{width:26px;height:2px;box-shadow:0 0 10px 1px var(--gold)}
.sigil i{position:absolute;inset:0;margin:auto;width:7px;height:7px;border-radius:50%;
  background:var(--gold-soft);box-shadow:0 0 14px 3px var(--gold);z-index:2}
.wordmark{font-family:var(--fd);font-weight:500;font-size:21px;letter-spacing:.3px}
.wordmark em{font-style:italic;color:var(--gold-soft)}
.bar .spacer{flex:1}
.fov{font-family:var(--fm);font-size:11px;color:var(--haze);letter-spacing:.5px}
.fov b{color:var(--astral-dim);font-weight:400}

/* ---- stage ---- */
#stage{position:fixed;inset:0}
#sky{position:absolute;inset:0;width:100%;height:100%}
.tip{position:fixed;z-index:50;pointer-events:none;opacity:0;transform:translateY(4px);
  transition:opacity .14s,transform .14s;max-width:230px;
  background:var(--panel);backdrop-filter:blur(9px);-webkit-backdrop-filter:blur(9px);
  border:1px solid rgba(150,170,230,.18);border-radius:10px;padding:10px 12px}
.tip.on{opacity:1;transform:translateY(0)}
.tip .r{font-family:var(--fm);font-size:10px;color:var(--gold);letter-spacing:.6px;text-transform:uppercase}
.tip .t{font-family:var(--fd);font-size:15px;margin:3px 0 2px}
.tip .p{font-family:var(--fm);font-size:11px;color:var(--haze)}
.tip .c{font-family:var(--fm);font-size:10.5px;color:var(--astral-dim);margin-top:5px}

/* ---- query dock ---- */
.dock{position:fixed;top:84px;left:50%;transform:translateX(-50%);z-index:35;
  width:min(620px,calc(100% - 40px));text-align:center}
.eye{font-family:var(--fm);font-size:11px;letter-spacing:3.5px;text-transform:uppercase;
  color:var(--gold);opacity:.85}
.sub{font-size:13px;color:var(--haze);margin:6px 0 13px}
.field{display:flex;gap:9px;align-items:center;background:rgba(9,14,33,.62);
  backdrop-filter:blur(10px);-webkit-backdrop-filter:blur(10px);
  border:1px solid rgba(140,160,225,.20);border-radius:13px;padding:7px 7px 7px 16px;
  box-shadow:0 14px 40px -20px rgba(0,0,0,.8)}
.field:focus-within{border-color:var(--gold);box-shadow:0 0 0 1px var(--gold-dim),0 14px 40px -20px rgba(0,0,0,.9)}
.field input{flex:1;background:transparent;border:0;outline:0;color:var(--astral);
  font-family:var(--fb);font-size:15px}
.field input::placeholder{color:var(--haze)}
.sight{display:inline-flex;align-items:center;gap:8px;border:0;cursor:pointer;
  background:linear-gradient(180deg,var(--gold-soft),var(--gold));color:#2a1f06;
  font-family:var(--fb);font-weight:600;font-size:14px;padding:10px 17px;border-radius:9px;
  box-shadow:0 0 22px -6px var(--gold)}
.sight:hover{filter:brightness(1.06)}
.sight svg{width:14px;height:14px}

/* ---- bearing report ---- */
.report{position:fixed;top:0;right:0;height:100%;width:min(390px,90%);z-index:38;
  background:linear-gradient(200deg,rgba(15,23,52,.92),rgba(9,14,33,.92));
  backdrop-filter:blur(16px);-webkit-backdrop-filter:blur(16px);
  border-left:1px solid rgba(150,170,230,.16);padding:26px 26px 30px;overflow-y:auto;
  transform:translateX(102%);transition:transform .5s cubic-bezier(.2,.8,.2,1)}
.report.on{transform:translateX(0)}
.report .close{position:absolute;top:18px;right:18px;border:0;background:transparent;
  color:var(--haze);font-family:var(--fm);font-size:18px;cursor:pointer}
.report .close:hover{color:var(--astral)}
.report .label{font-family:var(--fm);font-size:11px;letter-spacing:2.5px;text-transform:uppercase;color:var(--gold)}
.report h2{font-family:var(--fd);font-weight:500;font-size:21px;line-height:1.2;margin:8px 0 4px}
.report .q{font-size:13px;color:var(--astral-dim);margin-bottom:18px}
.report .ans{font-size:14.5px;line-height:1.62;color:var(--astral)}
.report .ans sup{font-family:var(--fm);font-size:10px;color:var(--gold);font-weight:700;
  background:rgba(245,203,97,.12);border-radius:4px;padding:1px 4px;margin:0 1px;cursor:pointer}
.divider{height:1px;background:rgba(150,170,230,.14);margin:20px 0 16px}
.sec{font-family:var(--fm);font-size:10.5px;letter-spacing:1.6px;text-transform:uppercase;
  color:var(--haze);margin-bottom:11px}
.cite{display:flex;gap:11px;align-items:flex-start;padding:11px;border-radius:11px;
  background:rgba(120,140,200,.05);border:1px solid rgba(150,170,230,.10);margin-bottom:9px;cursor:pointer}
.cite:hover{background:rgba(120,140,200,.10);border-color:rgba(150,170,230,.22)}
.cite .gl{flex:0 0 auto;width:24px;height:24px;position:relative;margin-top:1px}
.cite .star{position:absolute;inset:0;margin:auto;width:7px;height:7px;border-radius:50%;
  background:var(--astral);box-shadow:0 0 9px 2px rgba(210,219,247,.7)}
.cite.lode .star{background:var(--gold-soft);box-shadow:0 0 11px 3px var(--gold)}
.cite.drift .star{background:var(--drift);box-shadow:0 0 10px 2px var(--drift)}
.cite .n{position:absolute;top:-2px;right:-2px;font-family:var(--fm);font-size:9px;color:var(--gold)}
.cite .meta .nm{font-family:var(--fd);font-size:14px}
.cite .meta .pth{font-family:var(--fm);font-size:11px;color:var(--haze);margin-top:2px}
.cite .meta .coord{font-family:var(--fm);font-size:10px;color:var(--astral-dim);margin-top:4px}
.driftchip{display:inline-flex;align-items:center;gap:6px;margin-top:6px;
  font-family:var(--fm);font-size:10px;color:var(--drift);
  background:rgba(236,122,78,.12);border:1px solid rgba(236,122,78,.3);border-radius:6px;padding:3px 7px}

/* ---- legend ---- */
.legend{position:fixed;left:24px;bottom:22px;z-index:30;display:flex;flex-direction:column;gap:9px;
  font-family:var(--fm);font-size:10.5px;color:var(--haze);opacity:.92}
.legend .row{display:flex;align-items:center;gap:9px}
.legend .k{width:30px;height:1px;flex:0 0 auto}
.dotk{width:9px;height:9px;border-radius:50%;flex:0 0 auto}

/* ---- intro / motion ---- */
.star-node{cursor:pointer}
.star-node .core{transition:r .2s, opacity .2s}
.twinkle{animation:tw var(--td,4s) ease-in-out infinite alternate}
@keyframes tw{from{opacity:.55}to{opacity:1}}
.fade-seq{opacity:0;animation:fin .9s ease forwards}
@keyframes fin{to{opacity:1}}
.trace{stroke-dasharray:var(--len);stroke-dashoffset:var(--len);animation:tr 1.4s ease forwards}
@keyframes tr{to{stroke-dashoffset:0}}
.sightline{stroke-dasharray:var(--len);stroke-dashoffset:var(--len);animation:sl .7s ease forwards}
@keyframes sl{to{stroke-dashoffset:0}}
.pulse{animation:pl 1.1s ease-out}
@keyframes pl{0%{r:var(--r)}40%{r:calc(var(--r) * 2.4);opacity:1}100%{r:var(--r)}}
@media (prefers-reduced-motion:reduce){
  .twinkle,.fade-seq,.trace,.sightline,.pulse{animation:none}
  .fade-seq{opacity:1}.trace,.sightline{stroke-dashoffset:0}
}
@media (max-width:680px){
  .dock{top:74px}.wordmark{font-size:18px}.legend{display:none}
}
</style>
</head>
<body>

<div class="bar">
  <div class="mark"><span class="sigil"><i></i></span><span class="wordmark">Lode<em>star</em></span></div>
  <div class="spacer"></div>
  <div class="fov">FIELD OF VIEW &nbsp;<b id="fov">5 constellations · 21 stars · 2 providers</b></div>
</div>

<div id="stage">
  <svg id="sky" preserveAspectRatio="xMidYMid slice" viewBox="0 0 1100 680" aria-label="A star chart of the documentation corpus"></svg>
  <div class="tip" id="tip"></div>
</div>

<div class="dock">
  <div class="eye">Sight a bearing</div>
  <div class="sub">Ask your documentation in plain language. The chart swings to the sources that answer it.</div>
  <div class="field">
    <input id="q" value="How do we rotate service tokens, and what does the billing client do?" autocomplete="off">
    <button class="sight" id="go">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><circle cx="12" cy="12" r="7"/><line x1="12" y1="2" x2="12" y2="5"/><line x1="12" y1="19" x2="12" y2="22"/><line x1="2" y1="12" x2="5" y2="12"/><line x1="19" y1="12" x2="22" y2="12"/></svg>
      Sight
    </button>
  </div>
</div>

<aside class="report" id="report">
  <button class="close" id="close">✕</button>
  <div class="label">Bearing report</div>
  <h2 id="rh">Token rotation</h2>
  <div class="q" id="rq"></div>
  <div class="ans" id="rans"></div>
  <div class="divider"></div>
  <div class="sec">Stars sighted · 3</div>
  <div id="cites"></div>
</aside>

<div class="legend">
  <div class="row"><span class="dotk" style="background:var(--gold-soft);box-shadow:0 0 9px 2px var(--gold)"></span> lodestar — closest match</div>
  <div class="row"><span class="dotk" style="background:var(--astral)"></span> doc · size = how central it is</div>
  <div class="row"><span class="dotk" style="background:var(--drift)"></span> drift — source lags its repo</div>
  <div class="row"><span class="k" style="border-top:1px dashed var(--cross)"></span> cross-reference between repos</div>
</div>

<script>
const SVG="http://www.w3.org/2000/svg";
const sky=document.getElementById("sky");
const tip=document.getElementById("tip");

// ---- the corpus, as a sky. positions hand-placed for composition. ----
const REPOS={
  pc:{name:"platform-core",prov:"github"},
  bs:{name:"billing-service",prov:"github"},
  ds:{name:"design-system",prov:"github"},
  rb:{name:"runbooks",prov:"gitlab"},
  tf:{name:"terraform-modules",prov:"gitlab"},
};
const STARS=[
  {id:"pc1",repo:"pc",title:"Token rotation",path:"docs/architecture/tokens.md",commit:"3a91f0c",x:520,y:312,mag:3,lode:true},
  {id:"pc2",repo:"pc",title:"Architecture",path:"docs/architecture/overview.md",commit:"3a91f0c",x:418,y:232,mag:2},
  {id:"pc3",repo:"pc",title:"Deployment",path:"docs/deployment.md",commit:"1c84aa2",x:330,y:300,mag:2},
  {id:"pc4",repo:"pc",title:"Auth broker",path:"docs/auth-broker.md",commit:"3a91f0c",x:476,y:382,mag:2},
  {id:"pc5",repo:"pc",title:"Overview",path:"README.md",commit:"77be01d",x:300,y:196,mag:1},
  {id:"bs1",repo:"bs",title:"Billing client usage",path:"docs/USAGE.md",commit:"e2c7bb1",x:772,y:330,mag:2},
  {id:"bs2",repo:"bs",title:"API reference",path:"docs/api.md",commit:"e2c7bb1",x:856,y:282,mag:1},
  {id:"bs3",repo:"bs",title:"Webhooks",path:"docs/webhooks.md",commit:"b4490ff",x:832,y:404,mag:1},
  {id:"ds1",repo:"ds",title:"Design system",path:"README.md",commit:"55aa1cd",x:842,y:150,mag:2},
  {id:"ds2",repo:"ds",title:"Tokens",path:"docs/tokens.md",commit:"55aa1cd",x:922,y:118,mag:1},
  {id:"ds3",repo:"ds",title:"Components",path:"docs/components.md",commit:"0fe2a90",x:770,y:112,mag:1},
  {id:"rb1",repo:"rb",title:"Token rotation runbook",path:"token-rotation.md",commit:"9f2a1d0",x:566,y:506,mag:2,drift:true},
  {id:"rb2",repo:"rb",title:"Incident response",path:"incident.md",commit:"a1b2c33",x:472,y:546,mag:1},
  {id:"rb3",repo:"rb",title:"On-call",path:"oncall.md",commit:"a1b2c33",x:660,y:548,mag:1},
  {id:"tf1",repo:"tf",title:"VPC module",path:"vpc/README.md",commit:"2d9e10a",x:196,y:470,mag:1},
  {id:"tf2",repo:"tf",title:"Modules",path:"docs/modules.md",commit:"2d9e10a",x:252,y:524,mag:1},
  {id:"tf3",repo:"tf",title:"Overview",path:"README.md",commit:"6c7d1ab",x:150,y:548,mag:1},
  {id:"x1",repo:"pc",title:"Service mesh",path:"docs/mesh.md",commit:"3a91f0c",x:602,y:236,mag:1},
  {id:"x2",repo:"bs",title:"Invoicing",path:"docs/invoice.md",commit:"e2c7bb1",x:902,y:360,mag:1},
  {id:"x3",repo:"ds",title:"Theming",path:"docs/theming.md",commit:"55aa1cd",x:892,y:200,mag:1},
  {id:"x4",repo:"rb",title:"Backups",path:"backups.md",commit:"a1b2c33",x:640,y:472,mag:1},
];
const S=Object.fromEntries(STARS.map(s=>[s.id,s]));
const CONSTELLATIONS=[["pc5","pc3","pc2","pc1","pc4"],["pc2","x1"],["bs2","bs1","bs3"],["bs1","x2"],["ds3","ds1","ds2"],["ds1","x3"],["rb2","rb1","rb3"],["rb1","x4"],["tf1","tf2","tf3"],["tf3","tf1"]];
const CROSSREF=[["pc1","bs1"],["pc1","rb1"],["pc4","bs1"],["ds1","pc2"],["pc1","x1"]];
const OBS={x:550,y:662};

function coord(s){
  const ra=(s.x/1100)*24, h=Math.floor(ra), m=Math.floor((ra-h)*60);
  const dec=Math.round(58-(s.y/680)*78);
  return \`\${String(h).padStart(2,"0")}ʰ\${String(m).padStart(2,"0")}ᵐ · \${dec>=0?"+":"−"}\${Math.abs(dec)}°\`;
}
function el(t,a){const e=document.createElementNS(SVG,t);for(const k in a)e.setAttribute(k,a[k]);return e;}
function dist(a,b){return Math.hypot(a.x-b.x,a.y-b.y);}

// defs: glows
const defs=el("defs",{});
defs.innerHTML=\`
<radialGradient id="vig" cx="50%" cy="30%" r="80%">
  <stop offset="0%" stop-color="#0c1430" stop-opacity="0"/>
  <stop offset="100%" stop-color="#04060f" stop-opacity=".9"/>
</radialGradient>
<filter id="g" x="-200%" y="-200%" width="500%" height="500%">
  <feGaussianBlur stdDeviation="2.4" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
</filter>
<filter id="gg" x="-300%" y="-300%" width="700%" height="700%">
  <feGaussianBlur stdDeviation="5" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge>
</filter>\`;
sky.appendChild(defs);

// coordinate grid (structural, not decorative — it's a chart)
const grid=el("g",{});
for(let x=110;x<1100;x+=140){
  grid.appendChild(el("line",{x1:x,y1:0,x2:x,y2:680,stroke:"var(--line)","stroke-width":1}));
  const t=el("text",{x:x+5,y:18,fill:"var(--haze-dim)","font-family":"var(--fm)","font-size":10});
  t.textContent=\`\${String(Math.floor((x/1100)*24)).padStart(2,"0")}ʰ\`; grid.appendChild(t);
}
for(let y=80;y<680;y+=120){
  grid.appendChild(el("line",{x1:0,y1:y,x2:1100,y2:y,stroke:"var(--line)","stroke-width":1}));
  const dec=Math.round(58-(y/680)*78);
  const t=el("text",{x:8,y:y-5,fill:"var(--haze-dim)","font-family":"var(--fm)","font-size":10});
  t.textContent=\`\${dec>=0?"+":"−"}\${Math.abs(dec)}°\`; grid.appendChild(t);
}
sky.appendChild(grid);

// cross-reference lines (faint dashed)
const crossG=el("g",{});
CROSSREF.forEach(([a,b])=>{
  crossG.appendChild(el("line",{x1:S[a].x,y1:S[a].y,x2:S[b].x,y2:S[b].y,
    stroke:"var(--cross)","stroke-width":1,"stroke-dasharray":"3 5"}));
});
sky.appendChild(crossG);

// constellation lines (traced on load)
const lineG=el("g",{});
CONSTELLATIONS.forEach((path,ci)=>{
  for(let i=0;i<path.length-1;i++){
    const a=S[path[i]],b=S[path[i+1]];
    const ln=el("line",{x1:a.x,y1:a.y,x2:b.x,y2:b.y,stroke:"var(--line-key)","stroke-width":1.1});
    ln.classList.add("trace"); ln.style.setProperty("--len",dist(a,b));
    ln.style.animationDelay=(.3+ci*.12)+"s";
    lineG.appendChild(ln);
  }
});
sky.appendChild(lineG);

// repo labels (one per cluster, near its brightest star)
const centroids={};
STARS.forEach(s=>{(centroids[s.repo]??=[]).push(s)});
const labelG=el("g",{});
for(const r in centroids){
  const arr=centroids[r], cx=arr.reduce((a,s)=>a+s.x,0)/arr.length, cy=Math.min(...arr.map(s=>s.y));
  const t=el("text",{x:cx,y:cy-22,fill:"var(--astral-dim)","font-family":"var(--fd)","font-size":15,"font-style":"italic","text-anchor":"middle","fill-opacity":.7});
  t.textContent=REPOS[r].name; t.classList.add("fade-seq"); t.style.animationDelay="1.2s";
  labelG.appendChild(t);
  const tag=el("text",{x:cx,y:cy-7,fill:"var(--haze)","font-family":"var(--fm)","font-size":9.5,"text-anchor":"middle","letter-spacing":1.5});
  tag.textContent=REPOS[r].prov.toUpperCase(); tag.classList.add("fade-seq"); tag.style.animationDelay="1.35s";
  labelG.appendChild(tag);
}
sky.appendChild(labelG);

// stars
const starG=el("g",{});
const nodeById={};
STARS.forEach((s,i)=>{
  const r=2.2+s.mag*1.7;
  const g=el("g",{}); g.classList.add("star-node","fade-seq"); g.style.animationDelay=(.2+i*.045)+"s";
  let fill="var(--astral)", filt="url(#g)";
  if(s.lode){fill="var(--gold-soft)";filt="url(#gg)";}
  else if(s.drift){fill="var(--drift)";}
  // soft halo
  g.appendChild(el("circle",{cx:s.x,cy:s.y,r:r*2.6,fill:fill,"fill-opacity":s.lode?.16:.07}));
  const core=el("circle",{cx:s.x,cy:s.y,r:r,fill:fill,filter:filt});
  core.classList.add("core","twinkle"); core.style.setProperty("--r",r); core.style.setProperty("--td",(3+Math.random()*4)+"s");
  g.appendChild(core);
  if(s.lode){ // sparkle spikes for the lodestar
    g.appendChild(el("line",{x1:s.x-r*3.4,y1:s.y,x2:s.x+r*3.4,y2:s.y,stroke:"var(--gold)","stroke-width":.8,"stroke-opacity":.7}));
    g.appendChild(el("line",{x1:s.x,y1:s.y-r*3.4,x2:s.x,y2:s.y+r*3.4,stroke:"var(--gold)","stroke-width":.8,"stroke-opacity":.7}));
  }
  g.addEventListener("mousemove",e=>showTip(e,s));
  g.addEventListener("mouseleave",hideTip);
  g.addEventListener("mouseenter",()=>{core.setAttribute("r",r*1.5);highlightRefs(s.id,true);});
  g.addEventListener("mouseleave",()=>{core.setAttribute("r",r);highlightRefs(s.id,false);});
  starG.appendChild(g); nodeById[s.id]={g,core,r};
});
sky.appendChild(starG);
sky.appendChild(el("rect",{x:0,y:0,width:1100,height:680,fill:"url(#vig)","pointer-events":"none"}));

// observer reticle
const obsG=el("g",{}); obsG.classList.add("fade-seq"); obsG.style.animationDelay="1.5s";
obsG.appendChild(el("circle",{cx:OBS.x,cy:OBS.y,r:10,fill:"none",stroke:"var(--gold)","stroke-width":1.3,"stroke-opacity":.8}));
obsG.appendChild(el("circle",{cx:OBS.x,cy:OBS.y,r:2.4,fill:"var(--gold)"}));
obsG.appendChild(el("line",{x1:OBS.x-16,y1:OBS.y,x2:OBS.x-12,y2:OBS.y,stroke:"var(--gold)","stroke-width":1.3}));
obsG.appendChild(el("line",{x1:OBS.x+12,y1:OBS.y,x2:OBS.x+16,y2:OBS.y,stroke:"var(--gold)","stroke-width":1.3}));
const ot=el("text",{x:OBS.x,y:OBS.y+26,fill:"var(--haze)","font-family":"var(--fm)","font-size":9.5,"text-anchor":"middle","letter-spacing":2});
ot.textContent="OBSERVER"; obsG.appendChild(ot);
sky.appendChild(obsG);

// a layer for sighting lines, drawn on query
const sightG=el("g",{}); sky.appendChild(sightG);

// ---- interactions ----
function showTip(e,s){
  tip.innerHTML=\`<div class="r">\${REPOS[s.repo].name}</div><div class="t">\${s.title}</div>
    <div class="p">\${s.path} · \${s.commit}</div><div class="c">\${coord(s)}\${s.drift?' · ⚠ drift':''}</div>\`;
  tip.style.left=Math.min(e.clientX+16,innerWidth-244)+"px";
  tip.style.top=(e.clientY+16)+"px"; tip.classList.add("on");
}
function hideTip(){tip.classList.remove("on");}
function highlightRefs(id,on){
  crossG.querySelectorAll("line").forEach((ln,i)=>{
    const pair=CROSSREF[i];
    if(pair&&(pair[0]===id||pair[1]===id)){ln.setAttribute("stroke",on?"var(--gold)":"var(--cross)");ln.setAttribute("stroke-opacity",on?.9:1);}
  });
}

// the headline result (canned, mirrors the real skeleton output)
const RESULT={
  heading:"Token rotation",
  answer:\`Service tokens are minted by the <b>auth-broker</b> and rotate automatically on a rolling 24-hour window<sup data-s="pc1">1</sup>. Callers exchange a workload identity for a short-lived token at startup rather than holding a long-lived secret<sup data-s="pc1">1</sup>. The billing service consumes the broker through its generated client, calling <b>broker.Token(ctx)</b> on each outbound request and refreshing transparently<sup data-s="bs1">2</sup>. To force an early rotation, run <b>brokerctl rotate &lt;service&gt;</b><sup data-s="rb1">3</sup>.\`,
  cites:[
    {s:"pc1",n:1,lode:true},
    {s:"bs1",n:2},
    {s:"rb1",n:3,drift:"40 days behind HEAD — verify before relying on it"},
  ]
};

function sight(){
  hideTip();
  sightG.innerHTML="";
  const ids=RESULT.cites.map(c=>c.s);
  // dim the field
  STARS.forEach(s=>{const inSet=ids.includes(s.id); nodeById[s.id].g.style.transition="opacity .4s"; nodeById[s.id].g.style.opacity=inSet?1:.32;});
  // draw sighting lines + pulse
  RESULT.cites.forEach((c,i)=>{
    const s=S[c.s];
    const ln=el("line",{x1:OBS.x,y1:OBS.y,x2:s.x,y2:s.y,
      stroke:c.lode?"var(--gold)":"rgba(245,203,97,.5)","stroke-width":c.lode?1.5:1,"stroke-linecap":"round"});
    ln.classList.add("sightline"); ln.style.setProperty("--len",dist(OBS,s)); ln.style.animationDelay=(i*.14)+"s";
    sightG.appendChild(ln);
    setTimeout(()=>{const core=nodeById[s.id].core; core.classList.remove("pulse"); void core.offsetWidth; core.classList.add("pulse");}, 220+i*140);
  });
  buildReport();
  setTimeout(()=>document.getElementById("report").classList.add("on"),360);
}
function buildReport(){
  document.getElementById("rh").textContent=RESULT.heading;
  document.getElementById("rq").textContent="“"+document.getElementById("q").value+"”";
  document.getElementById("rans").innerHTML=RESULT.answer;
  const wrap=document.getElementById("cites"); wrap.innerHTML="";
  RESULT.cites.forEach(c=>{
    const s=S[c.s];
    const d=document.createElement("div");
    d.className="cite"+(c.lode?" lode":"")+(c.drift?" drift":"");
    d.innerHTML=\`<div class="gl"><span class="star"></span><span class="n">\${c.n}</span></div>
      <div class="meta"><div class="nm">\${REPOS[s.repo].name}</div>
      <div class="pth">\${s.path} · \${s.commit}</div>
      <div class="coord">\${coord(s)}</div>
      \${c.drift?\`<span class="driftchip">⚠ drift · \${c.drift}</span>\`:""}</div>\`;
    d.addEventListener("click",()=>{const core=nodeById[s.id].core;core.classList.remove("pulse");void core.offsetWidth;core.classList.add("pulse");});
    wrap.appendChild(d);
  });
  // wire inline citation chips to pulse their star
  document.querySelectorAll("#rans sup").forEach(sup=>{
    sup.addEventListener("click",()=>{const id=sup.dataset.s,core=nodeById[id].core;core.classList.remove("pulse");void core.offsetWidth;core.classList.add("pulse");});
  });
}
document.getElementById("go").addEventListener("click",sight);
document.getElementById("q").addEventListener("keydown",e=>{if(e.key==="Enter")sight();});
document.getElementById("close").addEventListener("click",()=>{
  document.getElementById("report").classList.remove("on");
  sightG.innerHTML=""; STARS.forEach(s=>nodeById[s.id].g.style.opacity=1);
});

// auto-perform the demo sighting once the sky has settled — so opening the file lands immediately
const reduce=matchMedia("(prefers-reduced-motion:reduce)").matches;
setTimeout(sight, reduce?200:2300);
</script>
</body>
</html>
`;

const MOCK_INDEX = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><title>Lodestar · Index</title>
<style>
@import url('https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
:root{
  --void:#070c1b; --void2:#0b1230; --panel:rgba(13,21,48,.72); --panel2:rgba(16,24,54,.55);
  --astral:#d2dbf7; --astral-dim:#9aa6d4; --haze:#6b79ad; --haze-dim:#37436f;
  --gold:#f5cb61; --gold-soft:#f7dd9a; --gold-dim:#9c7e36;
  --drift:#ec7a4e; --line:rgba(124,144,206,.12); --line-key:rgba(124,144,206,.22);
  --fd:'Fraunces',Georgia,serif; --fb:'Hanken Grotesk',system-ui,sans-serif; --fm:'Space Mono',ui-monospace,monospace;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{font-family:var(--fb);color:var(--astral);min-height:100vh;
  background:radial-gradient(120% 90% at 50% 12%, #11183a 0%, #0a1026 44%, #060a18 80%, #04070f 100%);}
body:before{content:"";position:fixed;inset:0;pointer-events:none;opacity:.55;z-index:0;
  background:radial-gradient(38% 50% at 76% 22%, rgba(95,80,160,.16), transparent 70%),
             radial-gradient(34% 44% at 18% 78%, rgba(40,90,120,.13), transparent 70%);}
#starfield{position:fixed;inset:0;z-index:0;pointer-events:none}
.wrap{position:relative;z-index:2;max-width:1180px;margin:0 auto;padding:0 26px 60px}

/* top bar */
.topbar{position:relative;z-index:3;display:flex;align-items:center;gap:14px;height:62px;
  max-width:1180px;margin:0 auto;padding:0 26px}
.mark{display:flex;align-items:center;gap:11px}
.sigil{width:24px;height:24px;position:relative}
.sigil:before,.sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.sigil:before{width:2px;height:24px;box-shadow:0 0 10px 1px var(--gold)}
.sigil:after{width:24px;height:2px;box-shadow:0 0 10px 1px var(--gold)}
.sigil i{position:absolute;inset:0;margin:auto;width:6px;height:6px;border-radius:50%;
  background:var(--gold-soft);box-shadow:0 0 13px 3px var(--gold);z-index:2}
.wordmark{font-family:var(--fd);font-weight:500;font-size:20px}.wordmark em{font-style:italic;color:var(--gold-soft)}
.nav{margin-left:18px;display:flex;gap:6px}
.nav a{color:var(--haze);text-decoration:none;font-size:13.5px;padding:7px 12px;border-radius:8px}
.nav a.on{color:var(--gold-soft);background:rgba(245,203,97,.08)}
.nav a:hover{color:var(--astral)}
.spacer{flex:1}
.readout{font-family:var(--fm);font-size:11px;color:var(--haze);letter-spacing:.4px}
.readout b{color:var(--astral-dim);font-weight:400}

/* type */
.eyebrow{font-family:var(--fm);font-size:11px;letter-spacing:3px;text-transform:uppercase;color:var(--gold);opacity:.9}
h1.title{font-family:var(--fd);font-weight:500;font-size:30px;line-height:1.1;margin:8px 0 4px;letter-spacing:.2px}
.lede{color:var(--astral-dim);font-size:14.5px;max-width:64ch}
.sect{font-family:var(--fm);font-size:10.5px;letter-spacing:2px;text-transform:uppercase;color:var(--haze);margin:26px 0 12px}

/* primitives */
.panel{background:var(--panel);backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);
  border:1px solid rgba(150,170,230,.14);border-radius:14px}
.btn{display:inline-flex;align-items:center;gap:8px;border:0;cursor:pointer;
  background:linear-gradient(180deg,var(--gold-soft),var(--gold));color:#2a1f06;
  font-family:var(--fb);font-weight:600;font-size:13.5px;padding:10px 16px;border-radius:9px;
  box-shadow:0 0 22px -8px var(--gold)}
.btn:hover{filter:brightness(1.06)}
.btn.ghost{background:transparent;color:var(--astral-dim);border:1px solid rgba(150,170,230,.22);box-shadow:none}
.chip{font-family:var(--fm);font-size:10.5px;padding:3px 8px;border-radius:6px;letter-spacing:.4px}
.chip.gold{background:rgba(245,203,97,.13);color:var(--gold-soft)}
.chip.dim{background:rgba(120,140,200,.10);color:var(--haze)}
.chip.drift{background:rgba(236,122,78,.14);color:var(--drift)}
.mono{font-family:var(--fm)}

/* star glyph — a doc as a star */
.star{position:relative;display:inline-block;width:var(--s,9px);height:var(--s,9px);border-radius:50%;
  background:var(--astral);box-shadow:0 0 calc(var(--s,9px)*1.1) calc(var(--s,9px)*.25) rgba(210,219,247,.6)}
.star.lode{background:var(--gold-soft);box-shadow:0 0 16px 4px var(--gold)}
.star.drift{background:var(--drift);box-shadow:0 0 11px 3px rgba(236,122,78,.7)}
.star.dim{opacity:.4;box-shadow:none}
.star.occ{background:#394569;box-shadow:none;opacity:.6}
.star.occ:after{content:"";position:absolute;inset:-3px;border-radius:50%;border:1px solid var(--drift);
  -webkit-mask:linear-gradient(45deg,transparent 46%,#000 46%,#000 54%,transparent 54%);}

@media (prefers-reduced-motion:no-preference){
  .tw{animation:tw var(--d,4s) ease-in-out infinite alternate}
  @keyframes tw{from{opacity:.6}to{opacity:1}}
}
@media (max-width:760px){ .nav{display:none} h1.title{font-size:24px} }

.kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin-top:6px}
.kpi{padding:16px}
.kpi .n{font-family:var(--fd);font-weight:500;font-size:27px;color:var(--gold-soft)}
.kpi .l{font-family:var(--fm);font-size:10px;letter-spacing:1px;text-transform:uppercase;color:var(--haze);margin-top:5px}
.sky{padding:14px 16px;margin-top:14px}
.health{display:flex;align-items:center;gap:14px;padding:12px 14px;border-bottom:1px solid rgba(150,170,230,.08)}
.health:last-child{border-bottom:0}
.health .glyph{width:26px;flex:0 0 auto;text-align:center}
.health .n{flex:1;font-family:var(--fd);font-size:15px}
.health .commit{font-family:var(--fm);font-size:11px;color:var(--haze);width:90px}
.bar{width:120px;height:5px;border-radius:3px;background:rgba(120,140,200,.14);overflow:hidden;flex:0 0 auto}
.bar i{display:block;height:100%;background:var(--gold)}
.health .when{font-family:var(--fm);font-size:11px;color:var(--haze);width:120px;text-align:right}
.quar{padding:16px;margin-top:14px;border-color:rgba(236,122,78,.28)}
.quar .h{font-family:var(--fd);font-size:16px;color:var(--drift);margin-bottom:8px}
.quar .row{font-family:var(--fm);font-size:12px;color:#e6a486;padding:5px 0;display:flex;align-items:center;gap:10px}
</style></head><body>
<svg id="starfield" preserveAspectRatio="xMidYMid slice" aria-hidden="true"></svg>
<div class="topbar"><div class="mark"><span class="sigil"><i></i></span><span class="wordmark">Lode<em>star</em></span></div>
<nav class="nav"><a class="">Sources</a><a class="">Portal</a><a class="">Ask</a><a class="on">Index</a></nav><div class="spacer"></div>
<div class="readout">FIELD OF VIEW &nbsp;<b>5 constellations · 21 stars · 2 providers</b></div></div>
<div class="wrap">
<div class="eyebrow">Operations</div>
<h1 class="title">Sky health</h1>
<p class="lede">The state of the chart at a glance. Freshness is brightness, drift is dimming, and a quarantined secret is an occluded star — flagged, never indexed.</p>

<div class="kpis">
  <div class="panel kpi"><div class="n">3,142</div><div class="l">stars charted</div></div>
  <div class="panel kpi"><div class="n">28</div><div class="l">constellations · 2 providers</div></div>
  <div class="panel kpi"><div class="n">96%</div><div class="l">fresh ≤ 24h</div></div>
  <div class="panel kpi"><div class="n">2</div><div class="l">occluded (quarantined)</div></div>
</div>

<div class="sect">Constellations</div>
<div class="panel sky">
  <div class="health"><div class="glyph"><span class="star lode tw" style="--s:9px"></span></div><div class="n">platform-core</div><div class="commit">3a91f0c</div><div class="bar"><i style="width:100%"></i></div><div class="when">2h ago · webhook</div></div>
  <div class="health"><div class="glyph"><span class="star tw" style="--s:7px"></span></div><div class="n">billing-service</div><div class="commit">e2c7bb1</div><div class="bar"><i style="width:92%"></i></div><div class="when">1d ago · scheduled</div></div>
  <div class="health"><div class="glyph"><span class="star drift" style="--s:7px"></span></div><div class="n">runbooks</div><div class="commit">9f2a1d0</div><div class="bar"><i style="width:34%;background:var(--drift)"></i></div><div class="when" style="color:var(--drift)">40d behind · drift</div></div>
</div>

<div class="panel quar">
  <div class="h">Occluded · excluded from the chart</div>
  <div class="row"><span class="star occ" style="--s:8px"></span> billing-service /docs/legacy-setup.md — AWS access key</div>
  <div class="row"><span class="star occ" style="--s:8px"></span> platform-core /docs/onboarding.md — bearer token in example</div>
</div>
</div>
<script>
(function(){
  const sf=document.getElementById('starfield'); if(!sf) return;
  const NS='http://www.w3.org/2000/svg';
  const W=innerWidth,H=innerHeight;
  sf.setAttribute('viewBox','0 0 '+W+' '+H);
  let seed=20260618; const rnd=()=>{seed=(seed*1664525+1013904223)>>>0;return seed/4294967296;};
  const reduce=matchMedia('(prefers-reduced-motion:reduce)').matches;
  for(let i=0;i<150;i++){
    const x=rnd()*W,y=rnd()*H,r=rnd()*1.3+.2,o=rnd()*.6+.2;
    const c=document.createElementNS(NS,'circle');
    c.setAttribute('cx',x);c.setAttribute('cy',y);c.setAttribute('r',r);
    c.setAttribute('fill','#cdd7f5');c.setAttribute('opacity',o);
    if(!reduce && rnd()>.6){c.style.animation='tw '+(3+rnd()*4)+'s ease-in-out infinite alternate';}
    sf.appendChild(c);
  }
})();
</script></body></html>`;

const MOCKS = [
  { id: "sources", label: "Sources", url: "lodestar.local/sources", html: MOCK_SOURCES },
  { id: "portal", label: "Portal", url: "lodestar.local/portal", html: MOCK_PORTAL },
  { id: "ask", label: "Ask", url: "lodestar.local/ask", html: MOCK_ASK },
  { id: "index", label: "Index status", url: "lodestar.local/index", html: MOCK_INDEX },
];

const PHASES = [
  { n: "0", done: true, title: "Foundations", meta: "skeleton · contracts · CI",
    tags: ["Provider interface", "Storage interface", "Model-runtime interface", "Eval harness scaffold"],
    body: "Stand up the Go binary, the three seam interfaces, and CI. Nothing real flows yet — but every later phase plugs into a stable contract.",
    exit: "Empty binary serves a health endpoint and a static page; interfaces compile with in-memory stubs." },
  { n: "1", title: "Ingestion MVP — one provider", meta: "GitHub · git extraction",
    tags: ["Discovery + auth", "Blobless sparse checkout", "Secret scan", "Incremental diff"],
    body: "Implement GitHub end-to-end: discover repos, blobless sparse-checkout of markdown, secret-scan, store raw docs with git metadata. Incremental sync via diff + webhook.",
    exit: "Operator selects GitHub repos and sees docs land in storage; planted secrets are quarantined; re-scan skips unchanged files." },
  { n: "2", title: "Processing & retrieval", meta: "chunk · embed · hybrid · rerank",
    tags: ["Markdown chunking", "BGE-M3 via runtime", "sqlite-vec", "Hybrid + rerank", "Golden-question evals"],
    body: "Turn docs into a queryable index: structural chunking, embeddings over the model-runtime seam, hybrid retrieval with reranking, all measured by the eval harness.",
    exit: "A scripted question returns a grounded passage with provenance; eval scores recorded in CI." },
  { n: "3", title: "Serving — mock first, then build", meta: "HTML mockups → React",
    tags: ["HTML mockups validated", "Docs portal", "Ask UI", "Citations + freshness"],
    body: "Every screen ships as an HTML mockup first (Sources, Portal, Ask, Index — see Design Artifacts), validated for appearance and interaction, then implemented in React against the real API.",
    exit: "Each mockup is signed off before its React build starts; portal renders cross-repo links; Ask answers with resolvable citations." },
  { n: "4", title: "MCP server", meta: "agent-facing retrieval",
    tags: ["search + fetch tools", "ACL-aware", "Usage-doc weighting", "Audit + rate limit"],
    body: "Expose the same retrieval + ACL stack over MCP so coding agents query the corpus inline. Weight consumption docs and anti-pattern sections highest.",
    exit: "A connected agent retrieves and cites internal docs in a coding session, honoring the connecting identity's permissions." },
  { n: "5", title: "Every provider", meta: "GitLab · Bitbucket · Gitea · Azure DevOps",
    tags: ["4 more providers", "Unified content path", "Provider conformance tests"],
    body: "Add the remaining providers behind the same interface. Because content extraction is git-uniform, only discovery/auth differs per provider.",
    exit: "All five providers pass the same conformance suite; mixed-provider corpus indexes cleanly." },
  { n: "6", title: "Enterprise hardening", meta: "scale · security · deploy",
    tags: ["ACL propagation", "pgvector", "Docker / compose / Helm", "Wails desktop shell", "Observability + cost"],
    body: "Move to durable storage, finish permission-filtered retrieval, ship the deployment tiers and the desktop shell, and add query/cost observability.",
    exit: "Permission tests pass across web + MCP; one-command Docker trial and a Helm path both work; desktop build accesses local keychain." },
];

const NAV = [
  { id: "overview", label: "Overview", ix: "00", icon: Compass },
  { id: "design", label: "Design Artifacts", ix: "01", icon: Layers },
  { id: "prd", label: "PRDs", ix: "02", icon: FileText },
  { id: "adr", label: "ADRs", ix: "03", icon: ScrollText },
  { id: "plan", label: "Development Plan", ix: "04", icon: Route },
];

/* ----------------------------- SECTIONS ----------------------------- */
function Overview({ go }) {
  return (
    <div>
      <div className="ls-eyebrow">Product planning hub · working codename</div>
      <h1 className="ls-h1">Lodestar</h1>
      <p className="ls-lead">
        One index for the documentation scattered across every repository you can clone. Lodestar
        federates docs from GitHub, GitLab, Bitbucket, Gitea and Azure DevOps into a single corpus,
        then serves it three ways: a browsable portal, a question-answering knowledge base, and an
        MCP endpoint your coding agents query while they work.
      </p>
      <div className="ls-hero">
        <div>
          <h3 className="ls-h3" style={{ marginTop: 26 }}>The spine</h3>
          <p className="ls-p">
            One Go binary serves the API and the frontend. It has exactly two pluggable seams —
            <b> storage</b> (sqlite-vec on a laptop, pgvector in the cloud) and the <b> model runtime</b>
            {" "}(a local server for air-gapped use, or a cloud API). That single artifact is the Docker
            image, the local run, and the core of the desktop app. Everything else hangs off it.
          </p>
          <div className="ls-stat">
            <div><div className="n">5</div><div className="l">Git providers</div></div>
            <div><div className="n">3</div><div className="l">Serving faces</div></div>
            <div><div className="n">{ADRS.length}</div><div className="l">Decisions logged</div></div>
            <div><div className="n">7</div><div className="l">Build phases</div></div>
          </div>
        </div>
        <Weave />
      </div>
      <div className="ls-divider" />
      <h3 className="ls-h3">What's in this hub</h3>
      <div className="ls-grid2">
        {[
          { icon: Layers, t: "Design Artifacts", d: "Architecture, data flow, the data model — and the product UI mocked in real HTML so we can validate it before building.", to: "design" },
          { icon: FileText, t: "PRDs", d: "What we're building and why, per surface: ingestion, the knowledge base, the portal, the MCP server.", to: "prd" },
          { icon: ScrollText, t: "ADRs", d: "The architecture decisions, with context, consequences and the alternatives we set aside.", to: "adr" },
          { icon: Route, t: "Development Plan", d: "Seven phases, with the HTML-mock-first rule as an explicit gate before any UI gets built in React.", to: "plan" },
        ].map((c) => (
          <button key={c.t} className="ls-card" style={{ cursor: "pointer", textAlign: "left" }}
            onClick={() => go(c.to)}>
            <div className="ic"><c.icon size={18} /></div>
            <div className="ls-h3">{c.t}</div>
            <p className="ls-p ls-muted" style={{ marginTop: 4, fontSize: 14 }}>{c.d}</p>
          </button>
        ))}
      </div>
    </div>
  );
}

function ArchDiagram() {
  return (
    <svg viewBox="0 0 760 340" width="100%" role="img" aria-label="System architecture: ingestion, processing, storage and three serving faces around a single Go binary"
      style={{ background: "#fff", border: "1px solid var(--line)", borderRadius: 13, marginTop: 14 }}>
      <defs>
        <marker id="ah" markerWidth="8" markerHeight="8" refX="6" refY="3" orient="auto">
          <path d="M0,0 L6,3 L0,6 Z" fill="#5b6b68" />
        </marker>
      </defs>
      {/* sources */}
      <text x="24" y="28" fontFamily="var(--fm)" fontSize="10" fill="#cf5a32" letterSpacing="1.5">SOURCES</text>
      {["GitHub", "GitLab", "Bitbucket", "Gitea", "Azure"].map((s, i) => (
        <g key={s}>
          <rect x="24" y={42 + i * 40} width="96" height="30" rx="7" fill="#16211f" />
          <text x="72" y={61 + i * 40} fontFamily="var(--fm)" fontSize="11" fill="#cfdad7" textAnchor="middle">{s}</text>
          <line x1="120" y1={57 + i * 40} x2="168" y2="150" stroke="#d2dbd8" markerEnd="url(#ah)" />
        </g>
      ))}
      {/* the binary */}
      <rect x="170" y="44" width="420" height="256" rx="14" fill="#f4f7f6" stroke="#0e5c5a" strokeDasharray="4 4" />
      <text x="186" y="66" fontFamily="var(--fm)" fontSize="10" fill="#0a403f" letterSpacing="1.5">ONE GO BINARY</text>
      {[
        { x: 188, t: "Ingestion", s: "discover · sparse clone · secret-scan" },
        { x: 188, y: 138, t: "Processing", s: "chunk · embed · hybrid + rerank" },
      ].map((b, i) => (
        <g key={i}>
          <rect x={b.x} y={b.y || 78} width="180" height="48" rx="9" fill="#fff" stroke="#d2dbd8" />
          <text x={b.x + 14} y={(b.y || 78) + 21} fontFamily="var(--fd)" fontSize="13" fontWeight="600" fill="#16211f">{b.t}</text>
          <text x={b.x + 14} y={(b.y || 78) + 37} fontFamily="var(--fm)" fontSize="9" fill="#5b6b68">{b.s}</text>
        </g>
      ))}
      {/* seams */}
      <rect x="188" y={198} width="180" height="40" rx="9" fill="#dcebe8" stroke="#0e5c5a" />
      <text x="278" y={214} fontFamily="var(--fm)" fontSize="9.5" fill="#0a403f" textAnchor="middle">SEAM · storage</text>
      <text x="278" y={228} fontFamily="var(--fm)" fontSize="9" fill="#5b6b68" textAnchor="middle">sqlite-vec / pgvector</text>
      <rect x="188" y={250} width="180" height="40" rx="9" fill="#f6e2d8" stroke="#cf5a32" />
      <text x="278" y={266} fontFamily="var(--fm)" fontSize="9.5" fill="#cf5a32" textAnchor="middle">SEAM · model runtime</text>
      <text x="278" y={280} fontFamily="var(--fm)" fontSize="9" fill="#7a3a22" textAnchor="middle">local server / cloud API</text>
      {/* three faces */}
      <text x="404" y="66" fontFamily="var(--fm)" fontSize="10" fill="#cf5a32" letterSpacing="1.5">SERVING FACES</text>
      {[
        { t: "Docs portal", s: "browse · search · cross-links" },
        { t: "Ask (RAG)", s: "answers + citations", y: 138 },
        { t: "MCP server", s: "agents query inline", y: 198 },
      ].map((b, i) => (
        <g key={i}>
          <rect x="404" y={b.y || 78} width="170" height="48" rx="9" fill="#fff" stroke="#0e5c5a" />
          <text x="418" y={(b.y || 78) + 21} fontFamily="var(--fd)" fontSize="13" fontWeight="600" fill="#0a403f">{b.t}</text>
          <text x="418" y={(b.y || 78) + 37} fontFamily="var(--fm)" fontSize="9" fill="#5b6b68">{b.s}</text>
        </g>
      ))}
      <line x1="368" y1="102" x2="404" y2="102" stroke="#5b6b68" markerEnd="url(#ah)" />
      <line x1="368" y1="162" x2="404" y2="162" stroke="#5b6b68" markerEnd="url(#ah)" />
      <line x1="368" y1="162" x2="404" y2="218" stroke="#5b6b68" markerEnd="url(#ah)" />
    </svg>
  );
}

function Design() {
  const [tab, setTab] = useState("arch");
  const [mock, setMock] = useState("sources");
  const cur = MOCKS.find((m) => m.id === mock);
  return (
    <div>
      <div className="ls-eyebrow">01 · Design Artifacts</div>
      <h1 className="ls-h1" style={{ fontSize: 30 }}>How it's put together</h1>
      <div className="ls-tabs">
        {[["arch", "Architecture"], ["flow", "Data flow"], ["model", "Data model"], ["ui", "UI mockups (HTML)"]].map(([k, l]) => (
          <button key={k} className={"ls-tab" + (tab === k ? " on" : "")} onClick={() => setTab(k)}>{l}</button>
        ))}
      </div>

      {tab === "arch" && (
        <div>
          <h2 className="ls-h2">System architecture</h2>
          <p className="ls-p">Sources feed one Go binary. Inside it, ingestion and processing flow through the two pluggable
            seams into the serving faces. Swapping a seam — laptop to cloud, local model to hosted — never changes the rest.</p>
          <ArchDiagram />
        </div>
      )}

      {tab === "flow" && (
        <div>
          <h2 className="ls-h2">Ingestion data flow</h2>
          <p className="ls-p">Discovery and auth are the only per-provider steps. Everything after the clone is uniform.</p>
          <div className="ls-code">{`discover (provider API)        ` + "// orgs, groups, repos, visibility\n" +
            `  └─ select repos\n` +
            `clone --filter=blob:none --sparse   ` + "// markdown only, + git metadata\n" +
            `  └─ secret scan ───────────────►  quarantine (excluded)\n` +
            `chunk (markdown-aware, breadcrumbs)\n` +
            `embed (model-runtime seam)\n` +
            `index (storage seam)  ─── dense + keyword\n\n` +
            `incremental:  diff last-indexed..HEAD  +  webhook  +  scheduled`}</div>
          <p className="ls-p ls-muted" style={{ fontSize: 14 }}>Per-doc commit and last-modified ride along from git, powering both citations and the freshness signal.</p>
        </div>
      )}

      {tab === "model" && (
        <div>
          <h2 className="ls-h2">Chunk &amp; provider contracts</h2>
          <p className="ls-p">Each chunk carries enough provenance to cite it, filter it by permission, and judge whether it's stale.</p>
          <div className="ls-code">{`Chunk {\n` +
            `  id            string\n` +
            `  provider      enum   ` + "// github | gitlab | bitbucket | gitea | azure\n" +
            `  repo, path    string\n` +
            `  commit        string\n` +
            `  heading_path  []string   ` + "// breadcrumb prepended to content\n" +
            `  content       string\n` +
            `  doc_type      enum   ` + "// readme | usage | adr | api | guide | other\n" +
            `  visibility    enum   ` + "// drives ACL-filtered retrieval\n" +
            `  last_modified time\n` +
            `  embedding     vector\n` +
            `}`}</div>
          <div className="ls-code" style={{ marginTop: 14 }}>{`type Provider interface {   ` + "// the only per-provider code\n" +
            `  Authenticate(cred) error\n` +
            `  ListRepos(scope) ([]Repo, error)\n` +
            `  CloneURL(repo) (url, auth)\n` +
            `  Subscribe(repo, webhook) error\n` +
            `}`}</div>
        </div>
      )}

      {tab === "ui" && (
        <div>
          <h2 className="ls-h2">UI mocked in HTML, first</h2>
          <p className="ls-p">These are real HTML mockups — not React — so appearance and interaction can be checked and signed off
            before anything is built for real. The Development Plan treats sign-off here as a gate on Phase 3.</p>
          <div className="ls-mockbar">
            {MOCKS.map((m) => (
              <button key={m.id} className={"ls-mockchip" + (mock === m.id ? " on" : "")} onClick={() => setMock(m.id)}>{m.label}</button>
            ))}
          </div>
          <div className="ls-frame">
            <div className="ls-frame-top">
              <span className="ls-dot" style={{ background: "#e06c5a" }} />
              <span className="ls-dot" style={{ background: "#e8b94e" }} />
              <span className="ls-dot" style={{ background: "#5aa97e" }} />
              <span className="ls-frame-url">{cur.url}</span>
            </div>
            <iframe title={cur.label} srcDoc={cur.html} />
          </div>
          <p className="ls-mocknote">
            <b>Sources</b> connects providers and picks repos · <b>Portal</b> browses the federated corpus with resolving
            cross-repo links · <b>Ask</b> answers with inline citations and a freshness warning · <b>Index status</b> shows
            sync health and the secret-scan quarantine.
          </p>
        </div>
      )}
    </div>
  );
}

function PRDList() {
  const [open, setOpen] = useState(null);
  const cur = PRDS.find((p) => p.id === open);
  if (cur) {
    return (
      <div>
        <div className="ls-detail">
          <button className="ls-back" onClick={() => setOpen(null)}>← All PRDs</button>
          <div style={{ display: "flex", gap: 12, alignItems: "center", flexWrap: "wrap" }}>
            <span className="ls-row" style={{ all: "unset" }} />
            <span className="id" style={{ fontFamily: "var(--fm)", fontSize: 12, color: "var(--petrol-deep)", background: "var(--petrol-tint)", padding: "4px 8px", borderRadius: 6 }}>{cur.id}</span>
            <span className="ls-tag">{cur.scope}</span>
          </div>
          <h2 className="ls-h2" style={{ marginTop: 12 }}>{cur.title}</h2>
          <div className="ls-field"><div className="k">Objective</div><p className="ls-p" style={{ marginTop: 0 }}>{cur.objective}</p></div>
          <div className="ls-field"><div className="k">User stories</div><ul className="ls-ul">{cur.stories.map((s, i) => <li key={i}>{s}</li>)}</ul></div>
          <div className="ls-field"><div className="k">Functional requirements</div><ul className="ls-ul">{cur.reqs.map((s, i) => <li key={i}>{s}</li>)}</ul></div>
          <div className="ls-field"><div className="k">Acceptance criteria</div><ul className="ls-ul">{cur.accept.map((s, i) => <li key={i}>{s}</li>)}</ul></div>
          <div className="ls-field"><div className="k">Success metrics</div><ul className="ls-ul">{cur.metrics.map((s, i) => <li key={i}>{s}</li>)}</ul></div>
        </div>
      </div>
    );
  }
  return (
    <div>
      <div className="ls-eyebrow">02 · Product Requirements</div>
      <h1 className="ls-h1" style={{ fontSize: 30 }}>What we're building, per surface</h1>
      <p className="ls-p" style={{ marginBottom: 22 }}>Four PRDs, scoped from MVP to differentiator. Open one for stories, requirements, acceptance criteria and metrics.</p>
      {PRDS.map((p) => (
        <button key={p.id} className="ls-row" onClick={() => setOpen(p.id)}>
          <span className="id">{p.id}</span>
          <span className="body">
            <span className="ttl">{p.title}</span>
            <span className="sub">{p.objective.slice(0, 132)}…</span>
          </span>
          <span className="ls-tag" style={{ marginTop: 2 }}>{p.scope}</span>
          <ChevronRight className="chev" size={18} />
        </button>
      ))}
    </div>
  );
}

function ADRList() {
  const [open, setOpen] = useState(null);
  const cur = ADRS.find((a) => a.id === open);
  if (cur) {
    return (
      <div className="ls-detail">
        <button className="ls-back" onClick={() => setOpen(null)}>← All ADRs</button>
        <div style={{ display: "flex", gap: 10, alignItems: "center", flexWrap: "wrap" }}>
          <span style={{ fontFamily: "var(--fm)", fontSize: 12, color: "var(--petrol-deep)", background: "var(--petrol-tint)", padding: "4px 8px", borderRadius: 6 }}>{cur.id}</span>
          <span className={"ls-badge " + (cur.status === "ok" ? "ok" : "prop")}>{cur.status === "ok" ? "Accepted" : "Proposed"}</span>
        </div>
        <h2 className="ls-h2" style={{ marginTop: 12 }}>{cur.title}</h2>
        <div className="ls-field"><div className="k">Context</div><p className="ls-p" style={{ marginTop: 0 }}>{cur.context}</p></div>
        <div className="ls-field"><div className="k">Decision</div><p className="ls-p" style={{ marginTop: 0 }}>{cur.decision}</p></div>
        <div className="ls-field"><div className="k">Consequences</div><ul className="ls-ul">{cur.consequences.map((s, i) => <li key={i}>{s}</li>)}</ul></div>
        <div className="ls-field"><div className="k">Alternatives set aside</div><p className="ls-p" style={{ marginTop: 0 }}>{cur.alts}</p></div>
      </div>
    );
  }
  return (
    <div>
      <div className="ls-eyebrow">03 · Architecture Decision Records</div>
      <h1 className="ls-h1" style={{ fontSize: 30 }}>The decisions, and why</h1>
      <p className="ls-p" style={{ marginBottom: 22 }}>Each record fixes one choice with its context, consequences and the roads not taken. Open one to read it in full.</p>
      {ADRS.map((a) => (
        <button key={a.id} className="ls-row" onClick={() => setOpen(a.id)}>
          <span className="id">{a.id}</span>
          <span className="body">
            <span className="ttl">{a.title}</span>
            <span className="sub">{a.decision.slice(0, 120)}…</span>
          </span>
          <span className={"ls-badge " + (a.status === "ok" ? "ok" : "prop")} style={{ marginTop: 3 }}>{a.status === "ok" ? "Accepted" : "Proposed"}</span>
          <ChevronRight className="chev" size={18} />
        </button>
      ))}
    </div>
  );
}

function Plan() {
  return (
    <div>
      <div className="ls-eyebrow">04 · Development Plan</div>
      <h1 className="ls-h1" style={{ fontSize: 30 }}>Seven phases, contracts first</h1>
      <p className="ls-p">Each phase plugs into the seams defined in Phase 0, so work parallelizes and nothing is rebuilt later. One rule
        runs across all of them, called out below.</p>
      <div className="ls-gate">
        <div className="ic"><MonitorCheck size={19} /></div>
        <div>
          <div className="ls-h3" style={{ marginBottom: 2 }}>The UI gate: HTML first, always</div>
          <p className="ls-p" style={{ marginTop: 2 }}>
            No interface is built in React until it exists as an HTML mockup that's been checked for appearance <i>and</i>
            {" "}interaction and signed off. The mockups live in <b>Design Artifacts → UI mockups</b>; they are the spec the
            React build follows, not a sketch to be reinterpreted. This is a hard dependency on Phase 3, not a suggestion.
          </p>
        </div>
      </div>
      {PHASES.map((p) => (
        <div className="ls-phase" key={p.n}>
          <div className={"num" + (p.done ? " done" : "")}>{p.n}</div>
          <div className="ls-pcard">
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", flexWrap: "wrap", gap: 8 }}>
              <div className="ls-h3" style={{ marginBottom: 0 }}>{p.title}</div>
              <div className="ls-pmeta">{p.meta}</div>
            </div>
            <p className="ls-p" style={{ marginTop: 8, fontSize: 14 }}>{p.body}</p>
            <div style={{ marginTop: 8 }}>{p.tags.map((t) => <span className="ls-tag" key={t}>{t}</span>)}</div>
            <div className="ls-exit"><b>Exit criteria · </b>{p.exit}</div>
          </div>
        </div>
      ))}
      <div className="ls-divider" />
      <div className="ls-grid2">
        <div className="ls-card">
          <div className="ic"><Workflow size={18} /></div>
          <div className="ls-h3">Runs in parallel</div>
          <p className="ls-p ls-muted" style={{ fontSize: 14, marginTop: 4 }}>The eval harness (from Phase 0) and secret scanning are
            cross-cutting — they grow alongside every phase rather than waiting for one.</p>
        </div>
        <div className="ls-card">
          <div className="ic"><ShieldCheck size={18} /></div>
          <div className="ls-h3">Biggest risks to retire early</div>
          <p className="ls-p ls-muted" style={{ fontSize: 14, marginTop: 4 }}>ACL-filtered retrieval (ADR-008) and retrieval quality
            on real docs (ADR-005/006) are the two that can sink the product. Spike both before committing the full build.</p>
        </div>
      </div>
    </div>
  );
}

/* ----------------------------- APP ----------------------------- */
export default function App() {
  const [sec, setSec] = useState("overview");
  const mainRef = useRef(null);
  useEffect(() => { if (mainRef.current) mainRef.current.scrollTop = 0; }, [sec]);

  return (
    <div className="ls-root">
      <style>{STYLE}</style>
      <div className="ls-mobnav">
        {NAV.map((n) => (
          <button key={n.id} className={sec === n.id ? "on" : ""} onClick={() => setSec(n.id)}>{n.label}</button>
        ))}
      </div>
      <div className="ls-shell">
        <nav className="ls-nav">
          <div className="ls-brand">
            <div className="ls-brand-mark"><Compass size={17} /></div>
            <div className="ls-brand-name">Lodestar</div>
          </div>
          <div className="ls-brand-sub">planning hub</div>
          <div className="ls-navsec">Artifacts</div>
          {NAV.map((n) => {
            const Icon = n.icon;
            return (
              <button key={n.id} className={"ls-navitem" + (sec === n.id ? " on" : "")} onClick={() => setSec(n.id)}>
                <Icon size={16} /> {n.label} <span className="ix">{n.ix}</span>
              </button>
            );
          })}
          <div className="ls-navfoot">
            Working codename — the name isn't precious.<br /><br />
            Five providers · three serving faces · one Go binary, two seams.
          </div>
        </nav>
        <main className="ls-main" ref={mainRef}>
          {sec === "overview" && <Overview go={setSec} />}
          {sec === "design" && <Design />}
          {sec === "prd" && <PRDList />}
          {sec === "adr" && <ADRList />}
          {sec === "plan" && <Plan />}
        </main>
      </div>
    </div>
  );
}
