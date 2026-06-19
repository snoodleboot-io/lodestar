import React, { useState, useMemo } from "react";

/* Lodestar — wave / status board. Rows are dependency waves (W0 = no prereqs,
   W8 = deepest). Chip color = status; ring = critical path. Click a legend
   status to filter. Data mirrors the backlog generator; regenerate from
   gen_backlog.py + gen_orchestration.py to refresh. */

const WAVES = [
  { w: "W0", t: [[1, "D", 1, "Repo, Go module & CI"], [7, "D", 0, "Markdown chunker + frontmatter"], [14, "D", 0, "ACL / permission design"], [20, "D", 0, "Ask mockup sign-off"], [39, "D", 0, "All-in-one Docker image"]] },
  { w: "W1", t: [[2, "I", 0, "sqlite-vec backend"], [3, "D", 0, "Runtime HTTP client"], [4, "D", 1, "GitHub client"], [38, "D", 0, "ACL-filtered retrieval"], [46, "D", 0, "Star-chart design system"]] },
  { w: "W2", t: [[5, "D", 0, "PAT connect"], [6, "I", 1, "Blobless sparse checkout"], [30, "D", 0, "Provider conformance suite"], [37, "I", 0, "pgvector backend"], [47, "D", 0, "Sources redraw"], [48, "D", 0, "Portal redraw"], [49, "D", 0, "Index redraw"]] },
  { w: "W3", t: [[8, "D", 1, "Secret scan + quarantine"], [25, "D", 0, "Index & sync screen"], [31, "D", 0, "GitLab provider"], [32, "D", 0, "Bitbucket provider"], [33, "D", 0, "Gitea provider"], [34, "D", 0, "Azure DevOps provider"], [35, "D", 0, "GitHub App auth"], [36, "D", 0, "OAuth device flow"], [40, "I", 0, "docker-compose"]] },
  { w: "W4", t: [[9, "R", 1, "Ingestion pipeline wiring"], [41, "I", 0, "Helm chart"]] },
  { w: "W5", t: [[10, "R", 1, "Dense retrieval endpoint"], [17, "B", 0, "Incremental sync"], [21, "D", 0, "Portal API"], [42, "I", 0, "Wails desktop shell"], [45, "D", 0, "Embedding / answer caching"]] },
  { w: "W6", t: [[11, "R", 1, "Grounded answer + citations"], [12, "D", 0, "Eval harness v0"], [15, "D", 0, "Hybrid retrieval (BM25)"], [18, "B", 0, "Webhook-triggered refresh"], [19, "B", 0, "Freshness signal"], [22, "D", 0, "Portal frontend"]] },
  { w: "W7", t: [[13, "I", 0, "Embedding model bake-off"], [16, "D", 0, "Reranking pass"], [23, "D", 0, "Cross-repo link resolution"], [24, "D", 0, "Ask UI (React)"], [26, "D", 1, "MCP server"], [43, "D", 0, "PWA"], [44, "D", 0, "Observability"]] },
  { w: "W8", t: [[27, "D", 1, "MCP ACL enforcement"], [28, "D", 0, "Usage-doc weighting"], [29, "D", 0, "Audit + rate limiting"]] },
];

const STATUS = {
  D: { label: "done", base: "#46c08a", bg: "rgba(70,192,138,.16)", fg: "#8fe3bd" },
  I: { label: "intermediate", base: "#ec7a4e", bg: "rgba(236,122,78,.16)", fg: "#f3a583" },
  R: { label: "ready", base: "#5b8fd6", bg: "rgba(91,143,214,.16)", fg: "#9cc0ef" },
  B: { label: "backlog", base: "#6b79ad", bg: "rgba(107,121,173,.14)", fg: "#9aa6d4" },
};
const ORDER = ["D", "I", "R", "B"];
const GOLD = "#f5cb61";

const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,500&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
.wb-root{font-family:'Hanken Grotesk',system-ui,sans-serif;color:#d2dbf7;padding:26px;border-radius:16px;
  background:radial-gradient(120% 90% at 50% 0%,#11183a 0%,#0a1026 50%,#060a18 100%)}
.wb-h1{font-family:'Fraunces',serif;font-weight:500;font-size:23px}
.wb-sub{color:#9aa6d4;font-size:13px;margin-top:3px}
.wb-bar{display:flex;height:10px;border-radius:6px;overflow:hidden;margin:18px 0 10px}
.wb-leg{display:flex;flex-wrap:wrap;gap:10px;font-size:12.5px;color:#9aa6d4;margin-bottom:20px;align-items:center}
.wb-legchip{cursor:pointer;display:inline-flex;align-items:center;gap:6px;padding:3px 8px;border-radius:7px;user-select:none}
.wb-dot{width:10px;height:10px;border-radius:3px;display:inline-block}
.wb-row{display:flex;align-items:flex-start;gap:12px;padding:7px 0;border-top:1px solid rgba(124,144,206,.1)}
.wb-w{width:34px;flex:0 0 auto;font-family:'Space Mono',monospace;font-size:13px;font-weight:700;color:#9aa6d4;padding-top:4px}
.wb-chips{display:flex;flex-wrap:wrap;gap:5px}
.wb-chip{font-family:'Space Mono',monospace;min-width:28px;text-align:center;font-size:12px;padding:5px 8px;border-radius:7px;transition:opacity .15s;cursor:default}
`;

export default function App() {
  const [filter, setFilter] = useState(null);
  const counts = useMemo(() => {
    const c = { D: 0, I: 0, R: 0, B: 0 };
    WAVES.forEach((row) => row.t.forEach(([, s]) => c[s]++));
    return c;
  }, []);
  const total = Object.values(counts).reduce((a, b) => a + b, 0);

  return (
    <div className="wb-root">
      <style>{STYLE}</style>
      <div className="wb-h1">Lodestar — waves &amp; status</div>
      <div className="wb-sub">{counts.D + counts.I} of {total} dispatched · rows are dependency waves · ring = critical path</div>

      <div className="wb-bar">
        {ORDER.map((s) => (
          <div key={s} title={`${counts[s]} ${STATUS[s].label}`} style={{ width: `${(counts[s] / total) * 100}%`, background: STATUS[s].base }} />
        ))}
      </div>

      <div className="wb-leg">
        {ORDER.map((s) => (
          <span key={s} className="wb-legchip" onClick={() => setFilter(filter === s ? null : s)}
            style={{ background: filter === s ? STATUS[s].bg : "transparent", color: filter === s ? STATUS[s].fg : "#9aa6d4" }}>
            <span className="wb-dot" style={{ background: STATUS[s].base }} />
            {counts[s]} {STATUS[s].label}
          </span>
        ))}
        <span style={{ marginLeft: "auto", display: "inline-flex", alignItems: "center", gap: 6 }}>
          <span className="wb-dot" style={{ background: "transparent", boxShadow: `0 0 0 1.5px ${GOLD}`, borderRadius: 3 }} /> critical path
        </span>
        {filter && <span onClick={() => setFilter(null)} style={{ cursor: "pointer", color: GOLD }}>clear filter</span>}
      </div>

      {WAVES.map((row) => (
        <div className="wb-row" key={row.w}>
          <div className="wb-w">{row.w}</div>
          <div className="wb-chips">
            {row.t.map(([n, s, c, title]) => {
              const dim = filter && filter !== s;
              return (
                <span key={n} className="wb-chip" title={`LDS-${n} · ${title} · ${STATUS[s].label}${c ? " · critical path" : ""}`}
                  style={{ background: STATUS[s].bg, color: STATUS[s].fg, opacity: dim ? 0.18 : 1, boxShadow: c ? `0 0 0 1.5px ${GOLD}` : "none" }}>
                  {n}
                </span>
              );
            })}
          </div>
        </div>
      ))}
    </div>
  );
}
