import React, { useState } from "react";

/* Lodestar — Index & sync status (LDS-25), star-chart design system (LDS-46).
   Renders from mock data; wire `repos`/`kpis`/`quarantine` to the /index API. */

const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
:root{--void:#070c1b;--panel:rgba(13,21,48,.72);--astral:#d2dbf7;--astral-dim:#9aa6d4;
  --haze:#6b79ad;--gold:#f5cb61;--gold-soft:#f7dd9a;--drift:#ec7a4e;
  --fd:'Fraunces',Georgia,serif;--fb:'Hanken Grotesk',system-ui,sans-serif;--fm:'Space Mono',monospace;}
*{box-sizing:border-box;margin:0;padding:0}
.ix-root{position:relative;font-family:var(--fb);color:var(--astral);min-height:100%;
  background:radial-gradient(120% 90% at 50% 10%,#11183a 0%,#0a1026 45%,#060a18 82%,#04070f 100%);
  padding:0 0 50px;overflow:hidden}
.ix-root:before{content:"";position:absolute;inset:0;opacity:.5;pointer-events:none;
  background:radial-gradient(38% 50% at 78% 18%,rgba(95,80,160,.16),transparent 70%),
            radial-gradient(34% 44% at 16% 80%,rgba(40,90,120,.13),transparent 70%)}
.ix-sf{position:absolute;inset:0;pointer-events:none}
.ix-wrap{position:relative;z-index:2;max-width:1000px;margin:0 auto;padding:0 26px}
.ix-top{display:flex;align-items:center;gap:12px;height:60px}
.ix-sigil{width:22px;height:22px;position:relative}
.ix-sigil:before,.ix-sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.ix-sigil:before{width:2px;height:22px;box-shadow:0 0 9px 1px var(--gold)}
.ix-sigil:after{width:22px;height:2px;box-shadow:0 0 9px 1px var(--gold)}
.ix-sigil i{position:absolute;inset:0;margin:auto;width:6px;height:6px;border-radius:50%;
  background:var(--gold-soft);box-shadow:0 0 12px 3px var(--gold)}
.ix-wm{font-family:var(--fd);font-weight:500;font-size:19px}.ix-wm em{font-style:italic;color:var(--gold-soft)}
.ix-eye{font-family:var(--fm);font-size:11px;letter-spacing:3px;text-transform:uppercase;color:var(--gold);opacity:.9;margin-top:12px}
.ix-h1{font-family:var(--fd);font-weight:500;font-size:29px;margin:8px 0 4px}
.ix-lede{color:var(--astral-dim);font-size:14px;max-width:62ch}
.ix-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin-top:20px}
.ix-panel{background:var(--panel);backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);
  border:1px solid rgba(150,170,230,.14);border-radius:13px}
.ix-kpi{padding:16px}
.ix-kpi .n{font-family:var(--fd);font-weight:500;font-size:26px;color:var(--gold-soft)}
.ix-kpi .l{font-family:var(--fm);font-size:10px;letter-spacing:1px;text-transform:uppercase;color:var(--haze);margin-top:5px}
.ix-sect{font-family:var(--fm);font-size:10.5px;letter-spacing:2px;text-transform:uppercase;color:var(--haze);margin:24px 0 11px}
.ix-row{display:flex;align-items:center;gap:14px;padding:13px 16px;border-bottom:1px solid rgba(150,170,230,.08)}
.ix-row:last-child{border-bottom:0}
.ix-glyph{width:26px;flex:0 0 auto;text-align:center}
.ix-star{display:inline-block;width:9px;height:9px;border-radius:50%;background:var(--astral);
  box-shadow:0 0 11px 3px rgba(210,219,247,.55)}
.ix-star.lode{background:var(--gold-soft);box-shadow:0 0 15px 4px var(--gold)}
.ix-star.drift{background:var(--drift);box-shadow:0 0 11px 3px rgba(236,122,78,.6)}
.ix-star.occ{width:8px;height:8px;background:#394569;box-shadow:none;opacity:.7;position:relative}
.ix-star.occ:after{content:"";position:absolute;left:-3px;right:-3px;top:50%;height:1px;background:var(--drift);transform:rotate(-45deg)}
.ix-name{flex:1;font-family:var(--fd);font-size:15px}
.ix-commit{font-family:var(--fm);font-size:11px;color:var(--haze);width:80px}
.ix-bar{width:120px;height:5px;border-radius:3px;background:rgba(120,140,200,.14);overflow:hidden;flex:0 0 auto}
.ix-bar i{display:block;height:100%;background:var(--gold);transition:width .5s}
.ix-when{font-family:var(--fm);font-size:11px;color:var(--haze);width:130px;text-align:right}
.ix-sync{border:0;background:rgba(245,203,97,.12);color:var(--gold-soft);font-family:var(--fb);
  font-size:12px;padding:6px 11px;border-radius:8px;cursor:pointer}
.ix-sync:hover{background:rgba(245,203,97,.2)}
.ix-quar{padding:16px;margin-top:14px;border-color:rgba(236,122,78,.28)}
.ix-quar .h{font-family:var(--fd);font-size:16px;color:var(--drift);margin-bottom:9px}
.ix-quar .q{font-family:var(--fm);font-size:12px;color:#e6a486;padding:5px 0;display:flex;align-items:center;gap:11px}
@media (max-width:680px){.ix-kpis{grid-template-columns:1fr 1fr}.ix-when{display:none}}
`;

const KPIS = [
  { n: "3,142", l: "stars charted" },
  { n: "28", l: "constellations · 2 providers" },
  { n: "96%", l: "fresh ≤ 24h" },
  { n: "2", l: "occluded (quarantined)" },
];
const REPOS0 = [
  { name: "platform-core", commit: "3a91f0c", fresh: 100, cls: "lode", when: "2h ago · webhook" },
  { name: "billing-service", commit: "e2c7bb1", fresh: 92, cls: "", when: "1d ago · scheduled" },
  { name: "runbooks", commit: "9f2a1d0", fresh: 34, cls: "drift", when: "40d behind · drift" },
];
const QUAR = [
  "billing-service /docs/legacy-setup.md — AWS access key",
  "platform-core /docs/onboarding.md — bearer token in example",
];

function Starfield() {
  const stars = [];
  let seed = 4242;
  const rnd = () => ((seed = (seed * 1664525 + 1013904223) >>> 0) / 4294967296);
  for (let i = 0; i < 90; i++) {
    stars.push(<circle key={i} cx={rnd() * 1000} cy={rnd() * 700} r={rnd() * 1.2 + 0.2}
      fill="#cdd7f5" opacity={rnd() * 0.5 + 0.2} />);
  }
  return <svg className="ix-sf" viewBox="0 0 1000 700" preserveAspectRatio="xMidYMid slice" aria-hidden="true">{stars}</svg>;
}

export default function App() {
  const [repos, setRepos] = useState(REPOS0);
  const [syncing, setSyncing] = useState(null);

  const resync = (name) => {
    setSyncing(name);
    setTimeout(() => {
      setRepos((rs) => rs.map((r) => r.name === name ? { ...r, fresh: 100, cls: "lode", commit: "newhash", when: "just now · manual" } : r));
      setSyncing(null);
    }, 900);
  };

  return (
    <div className="ix-root">
      <style>{STYLE}</style>
      <Starfield />
      <div className="ix-wrap">
        <div className="ix-top">
          <span className="ix-sigil"><i /></span>
          <span className="ix-wm">Lode<em>star</em></span>
        </div>
        <div className="ix-eye">Operations</div>
        <h1 className="ix-h1">Sky health</h1>
        <p className="ix-lede">The state of the chart at a glance. Freshness is brightness, drift is dimming, a quarantined secret is an occluded star — flagged, never indexed.</p>

        <div className="ix-kpis">
          {KPIS.map((k) => (
            <div className="ix-panel ix-kpi" key={k.l}><div className="n">{k.n}</div><div className="l">{k.l}</div></div>
          ))}
        </div>

        <div className="ix-sect">Constellations</div>
        <div className="ix-panel">
          {repos.map((r) => (
            <div className="ix-row" key={r.name}>
              <div className="ix-glyph"><span className={"ix-star " + r.cls} /></div>
              <div className="ix-name">{r.name}</div>
              <div className="ix-commit">{r.commit}</div>
              <div className="ix-bar"><i style={{ width: r.fresh + "%", background: r.cls === "drift" ? "var(--drift)" : "var(--gold)" }} /></div>
              <div className="ix-when" style={r.cls === "drift" ? { color: "var(--drift)" } : null}>
                {syncing === r.name ? "syncing…" : r.when}
              </div>
              <button className="ix-sync" onClick={() => resync(r.name)} disabled={syncing === r.name}>re-sync</button>
            </div>
          ))}
        </div>

        <div className="ix-panel ix-quar">
          <div className="h">Occluded · excluded from the chart</div>
          {QUAR.map((q, i) => (
            <div className="q" key={i}><span className="ix-star occ" /> {q}</div>
          ))}
        </div>
      </div>
    </div>
  );
}
