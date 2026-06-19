import React, { useState } from "react";

/* Lodestar — Ask ("sight a bearing"), LDS-24, star-chart design system (LDS-46).
   Ported from the approved ask-v2 mockup. Uses a mock corpus so it responds
   offline; swap askAPI() for a POST to the portal /api/search + ask endpoints. */

const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
:root{--void:#070c1b;--panel:rgba(13,21,48,.72);--astral:#d2dbf7;--astral-dim:#9aa6d4;
  --haze:#6b79ad;--gold:#f5cb61;--gold-soft:#f7dd9a;--drift:#ec7a4e;
  --fd:'Fraunces',Georgia,serif;--fb:'Hanken Grotesk',system-ui,sans-serif;--fm:'Space Mono',monospace;}
*{box-sizing:border-box;margin:0;padding:0}
.ak-root{position:relative;font-family:var(--fb);color:var(--astral);min-height:100%;overflow:hidden;
  background:radial-gradient(120% 90% at 50% 8%,#11183a 0%,#0a1026 46%,#060a18 82%,#04070f 100%);padding:0 0 60px}
.ak-root:before{content:"";position:absolute;inset:0;opacity:.5;pointer-events:none;
  background:radial-gradient(40% 50% at 75% 16%,rgba(95,80,160,.18),transparent 70%),
            radial-gradient(34% 44% at 18% 82%,rgba(40,90,120,.13),transparent 70%)}
.ak-sf{position:absolute;inset:0;pointer-events:none}
.ak-wrap{position:relative;z-index:2;max-width:760px;margin:0 auto;padding:0 26px}
.ak-top{display:flex;align-items:center;gap:12px;height:60px}
.ak-sigil{width:22px;height:22px;position:relative}
.ak-sigil:before,.ak-sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.ak-sigil:before{width:2px;height:22px;box-shadow:0 0 9px 1px var(--gold)}
.ak-sigil:after{width:22px;height:2px;box-shadow:0 0 9px 1px var(--gold)}
.ak-sigil i{position:absolute;inset:0;margin:auto;width:6px;height:6px;border-radius:50%;background:var(--gold-soft);box-shadow:0 0 12px 3px var(--gold)}
.ak-wm{font-family:var(--fd);font-weight:500;font-size:19px}.ak-wm em{font-style:italic;color:var(--gold-soft)}
.ak-hero{text-align:center;margin:36px 0 8px}
.ak-eye{font-family:var(--fm);font-size:11px;letter-spacing:3px;text-transform:uppercase;color:var(--gold);opacity:.9}
.ak-h1{font-family:var(--fd);font-weight:500;font-size:34px;margin:10px 0 6px}
.ak-sub{color:var(--astral-dim);font-size:14.5px}
.ak-form{display:flex;gap:10px;margin:26px 0 8px}
.ak-input{flex:1;background:rgba(8,12,28,.6);border:1px solid rgba(150,170,230,.22);border-radius:11px;
  color:var(--astral);font-family:var(--fb);font-size:15px;padding:14px 16px;outline:none}
.ak-input:focus{border-color:rgba(245,203,97,.5)}
.ak-btn{border:0;cursor:pointer;background:linear-gradient(180deg,var(--gold-soft),var(--gold));color:#2a1f06;
  font-family:var(--fb);font-weight:600;font-size:14.5px;padding:0 20px;border-radius:11px}
.ak-chips{display:flex;gap:8px;flex-wrap:wrap;justify-content:center;margin-top:6px}
.ak-chip{font-family:var(--fm);font-size:11px;color:var(--haze);background:rgba(120,140,200,.1);
  padding:5px 10px;border-radius:7px;cursor:pointer}
.ak-chip:hover{color:var(--gold-soft)}
.ak-answer{margin-top:30px}
.ak-plate{background:rgba(13,21,48,.72);backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);
  border:1px solid rgba(150,170,230,.16);border-radius:14px;padding:26px 28px}
.ak-atext{font-size:16px;line-height:1.7}
.ak-atext sup{color:var(--gold-soft);font-family:var(--fm);font-size:11px;margin-left:1px}
.ak-cites{font-family:var(--fm);font-size:11px;letter-spacing:1.5px;text-transform:uppercase;color:var(--haze);margin:22px 0 10px}
.ak-cite{display:flex;align-items:center;gap:12px;padding:11px 14px;border:1px solid rgba(150,170,230,.12);
  border-radius:10px;margin-bottom:8px;background:rgba(8,12,28,.4)}
.ak-cstar{flex:0 0 auto}
.ak-cmeta{flex:1}.ak-cmeta .r{font-family:var(--fd);font-size:14px}
.ak-cmeta .p{font-family:var(--fm);font-size:11px;color:var(--haze);margin-top:2px}
.ak-star{display:inline-block;width:9px;height:9px;border-radius:50%;background:var(--gold-soft);box-shadow:0 0 13px 3px var(--gold)}
.ak-empty{color:var(--drift);font-family:var(--fm);font-size:13px;margin-top:24px;text-align:center}
.ak-load{color:var(--haze);font-family:var(--fm);font-size:13px;text-align:center;margin-top:24px}
`;

/* tiny mock corpus + retrieval so the screen responds offline */
const CORPUS = [
  { repo: "github:acme/platform-core", path: "docs/architecture/tokens.md", commit: "3a91f0c",
    text: "Service tokens are minted by the auth-broker and rotate automatically on a rolling 24-hour window.",
    terms: ["token", "tokens", "rotate", "rotation", "auth", "broker", "service"] },
  { repo: "github:acme/platform-core", path: "docs/architecture/tokens.md", commit: "3a91f0c",
    text: "To force an early rotation, run brokerctl rotate <service>.",
    terms: ["token", "rotate", "rotation", "early", "force", "brokerctl"] },
  { repo: "github:acme/billing-service", path: "docs/USAGE.md", commit: "e2c7bb1",
    text: "The billing client exchanges a workload identity for a short-lived token at startup.",
    terms: ["billing", "client", "token", "usage", "startup", "identity"] },
];

function askAPI(q) {
  const qt = q.toLowerCase().split(/[^a-z0-9]+/).filter(Boolean);
  const scored = CORPUS.map((c) => ({ c, n: c.terms.filter((t) => qt.includes(t)).length }))
    .filter((s) => s.n > 0).sort((a, b) => b.n - a.n).slice(0, 3);
  if (scored.length === 0) return { grounded: false };
  return {
    grounded: true,
    text: scored.map((s, i) => `${s.c.text}`).join(" "),
    citations: scored.map((s) => s.c),
  };
}

function Starfield() {
  const stars = [];
  let seed = 7;
  const rnd = () => ((seed = (seed * 1664525 + 1013904223) >>> 0) / 4294967296);
  for (let i = 0; i < 110; i++)
    stars.push(<circle key={i} cx={rnd() * 1000} cy={rnd() * 700} r={rnd() * 1.2 + 0.2} fill="#cdd7f5" opacity={rnd() * 0.5 + 0.2} />);
  return <svg className="ak-sf" viewBox="0 0 1000 700" preserveAspectRatio="xMidYMid slice" aria-hidden="true">{stars}</svg>;
}

const SUGGESTED = ["How do we rotate service tokens?", "What does the billing client do?", "Force an early token rotation"];

export default function App() {
  const [q, setQ] = useState("");
  const [ans, setAns] = useState(null);
  const [loading, setLoading] = useState(false);

  const sight = (question) => {
    const text = (question ?? q).trim();
    if (!text) return;
    setQ(text);
    setLoading(true);
    setAns(null);
    setTimeout(() => { setAns(askAPI(text)); setLoading(false); }, 500);
  };

  return (
    <div className="ak-root">
      <style>{STYLE}</style>
      <Starfield />
      <div className="ak-wrap">
        <div className="ak-top"><span className="ak-sigil"><i /></span><span className="ak-wm">Lode<em>star</em></span></div>

        <div className="ak-hero">
          <div className="ak-eye">Ask</div>
          <h1 className="ak-h1">Sight a bearing</h1>
          <p className="ak-sub">One question, answered from every charted repo — with the stars it came from.</p>
        </div>

        <div className="ak-form">
          <input className="ak-input" placeholder="Ask the documentation…" value={q}
            onChange={(e) => setQ(e.target.value)} onKeyDown={(e) => e.key === "Enter" && sight()} />
          <button className="ak-btn" onClick={() => sight()}>Sight</button>
        </div>
        <div className="ak-chips">
          {SUGGESTED.map((s) => <span className="ak-chip" key={s} onClick={() => sight(s)}>{s}</span>)}
        </div>

        {loading && <div className="ak-load">sighting…</div>}

        {ans && !ans.grounded && (
          <div className="ak-empty">No grounded bearing — nothing charted is a close enough match.</div>
        )}

        {ans && ans.grounded && (
          <div className="ak-answer">
            <div className="ak-plate">
              <div className="ak-atext">
                {ans.text}{ans.citations.map((_, i) => <sup key={i}>[{i + 1}]</sup>)}
              </div>
              <div className="ak-cites">sighted from</div>
              {ans.citations.map((c, i) => (
                <div className="ak-cite" key={i}>
                  <span className="ak-cstar"><span className="ak-star" /></span>
                  <div className="ak-cmeta">
                    <div className="r">{c.repo.replace("github:", "")}</div>
                    <div className="p">{c.path} · {c.commit}</div>
                  </div>
                  <span style={{ fontFamily: "var(--fm)", fontSize: 11, color: "var(--haze)" }}>[{i + 1}]</span>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
