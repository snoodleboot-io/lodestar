import React, { useState } from "react";

/* Lodestar — Portal ("fly into a constellation"), LDS-22, star-chart system (LDS-46).
   Ported from the approved portal-v2 mockup. Mock data so it renders offline;
   swap the DATA constant for fetches to /api/repos and /api/doc (LDS-21), whose
   doc sections already arrive with cross-repo links resolved (LDS-23). */

const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght@0,9..144,400;0,9..144,500;1,9..144,400&family=Hanken+Grotesk:wght@400;500;600&family=Space+Mono:wght@400;700&display=swap');
:root{--void:#070c1b;--panel:rgba(13,21,48,.72);--astral:#d2dbf7;--astral-dim:#9aa6d4;
  --haze:#6b79ad;--gold:#f5cb61;--gold-soft:#f7dd9a;--drift:#ec7a4e;
  --fd:'Fraunces',Georgia,serif;--fb:'Hanken Grotesk',system-ui,sans-serif;--fm:'Space Mono',monospace;}
*{box-sizing:border-box;margin:0;padding:0}
.pt-root{position:relative;font-family:var(--fb);color:var(--astral);min-height:100%;overflow:hidden;
  background:radial-gradient(120% 90% at 50% 8%,#11183a 0%,#0a1026 46%,#060a18 82%,#04070f 100%);padding:0 0 50px}
.pt-root:before{content:"";position:absolute;inset:0;opacity:.45;pointer-events:none;
  background:radial-gradient(40% 50% at 78% 16%,rgba(95,80,160,.16),transparent 70%),
            radial-gradient(34% 44% at 16% 82%,rgba(40,90,120,.12),transparent 70%)}
.pt-sf{position:absolute;inset:0;pointer-events:none}
.pt-wrap{position:relative;z-index:2;max-width:1040px;margin:0 auto;padding:0 26px}
.pt-top{display:flex;align-items:center;gap:12px;height:60px}
.pt-sigil{width:22px;height:22px;position:relative}
.pt-sigil:before,.pt-sigil:after{content:"";position:absolute;inset:0;margin:auto;background:var(--gold)}
.pt-sigil:before{width:2px;height:22px;box-shadow:0 0 9px 1px var(--gold)}
.pt-sigil:after{width:22px;height:2px;box-shadow:0 0 9px 1px var(--gold)}
.pt-sigil i{position:absolute;inset:0;margin:auto;width:6px;height:6px;border-radius:50%;background:var(--gold-soft);box-shadow:0 0 12px 3px var(--gold)}
.pt-wm{font-family:var(--fd);font-weight:500;font-size:19px}.pt-wm em{font-style:italic;color:var(--gold-soft)}
.pt-eye{font-family:var(--fm);font-size:11px;letter-spacing:3px;text-transform:uppercase;color:var(--gold);opacity:.9;margin-top:10px}
.pt-h1{font-family:var(--fd);font-weight:500;font-size:28px;margin:8px 0 18px}
.pt-grid{display:grid;grid-template-columns:230px 1fr 200px;gap:18px;align-items:start}
.pt-panel{background:var(--panel);backdrop-filter:blur(12px);-webkit-backdrop-filter:blur(12px);
  border:1px solid rgba(150,170,230,.14);border-radius:14px}
.pt-nav{padding:14px 12px}
.pt-grp{font-family:var(--fm);font-size:10px;letter-spacing:1.4px;text-transform:uppercase;color:var(--haze);margin:10px 6px 6px}
.pt-link{display:flex;align-items:center;gap:9px;color:var(--astral-dim);padding:6px 8px;border-radius:7px;font-size:13.5px;cursor:pointer}
.pt-link:hover{background:rgba(120,140,200,.08)}
.pt-link.on{background:rgba(245,203,97,.08);color:var(--gold-soft)}
.pt-star{display:inline-block;width:7px;height:7px;border-radius:50%;background:var(--astral);box-shadow:0 0 8px 2px rgba(210,219,247,.5)}
.pt-star.lode{background:var(--gold-soft);box-shadow:0 0 12px 3px var(--gold)}
.pt-star.dim{opacity:.4;box-shadow:none}
.pt-plate{padding:28px 32px;background:linear-gradient(180deg,rgba(15,22,50,.78),rgba(9,14,33,.78))}
.pt-crumb{font-family:var(--fm);font-size:11px;color:var(--haze);margin-bottom:12px}
.pt-plate h2{font-family:var(--fd);font-weight:500;font-size:25px;margin-bottom:6px}
.pt-plate h3{font-family:var(--fd);font-weight:500;font-size:16px;margin:20px 0 8px}
.pt-plate p{color:var(--astral-dim);line-height:1.66;margin:9px 0}
.pt-plate code{font-family:var(--fm);font-size:12.5px;background:rgba(120,140,200,.12);padding:2px 5px;border-radius:4px;color:var(--astral)}
.pt-sight{color:var(--gold-soft);border-bottom:1px dashed var(--gold);cursor:pointer}
.pt-aside{padding:14px 12px}
.pt-aside .h{font-family:var(--fm);font-size:10px;letter-spacing:1.4px;text-transform:uppercase;color:var(--haze);margin:0 0 8px}
.pt-prov{font-family:var(--fm);font-size:11px;color:var(--haze);line-height:1.85}
@media (max-width:820px){.pt-grid{grid-template-columns:1fr}.pt-aside{display:none}}
`;

const DATA = {
  "github:acme/platform-core": {
    label: "platform-core", provider: "GitHub · acme",
    docs: {
      "docs/architecture/tokens.md": {
        title: "Token rotation", commit: "3a91f0c", coord: "14ʰ22ᵐ +38°",
        body: [
          { h: null, t: "Service tokens are minted by the auth-broker and rotate automatically on a rolling 24-hour window. Callers exchange a workload identity for a short-lived token at startup." },
          { h: "Rotation policy", t: "Rotation is automatic. To force an early rotation, run brokerctl rotate <service>." },
          { h: "See also", t: "For how the billing client consumes the broker, sight across to its usage note.", sight: { repo: "github:acme/billing-service", path: "docs/USAGE.md" } },
        ],
      },
      "docs/architecture/deploy.md": { title: "Deployment", commit: "3a91f0c", coord: "14ʰ40ᵐ +33°", body: [{ h: null, t: "Deploys roll region by region behind the gateway." }] },
    },
  },
  "github:acme/billing-service": {
    label: "billing-service", provider: "GitHub · acme",
    docs: { "docs/USAGE.md": { title: "Using the billing client", commit: "e2c7bb1", coord: "9ʰ10ᵐ +21°", body: [{ h: null, t: "The billing client exchanges a workload identity for a short-lived token at startup, then calls the metered endpoints." }] } },
  },
};

function Starfield() {
  const s = []; let seed = 99;
  const rnd = () => ((seed = (seed * 1664525 + 1013904223) >>> 0) / 4294967296);
  for (let i = 0; i < 90; i++) s.push(<circle key={i} cx={rnd() * 1000} cy={rnd() * 700} r={rnd() * 1.1 + 0.2} fill="#cdd7f5" opacity={rnd() * 0.5 + 0.2} />);
  return <svg className="pt-sf" viewBox="0 0 1000 700" preserveAspectRatio="xMidYMid slice" aria-hidden="true">{s}</svg>;
}

export default function App() {
  const [repo, setRepo] = useState("github:acme/platform-core");
  const [path, setPath] = useState("docs/architecture/tokens.md");
  const doc = DATA[repo].docs[path];

  const go = (r, p) => { setRepo(r); setPath(p); };

  return (
    <div className="pt-root">
      <style>{STYLE}</style>
      <Starfield />
      <div className="pt-wrap">
        <div className="pt-top"><span className="pt-sigil"><i /></span><span className="pt-wm">Lode<em>star</em></span></div>
        <div className="pt-eye">Portal</div>
        <h1 className="pt-h1">Fly into a constellation</h1>

        <div className="pt-grid">
          <div className="pt-panel pt-nav">
            {Object.entries(DATA).map(([slug, r]) => (
              <div key={slug}>
                <div className="pt-grp">{r.provider}</div>
                <div className={"pt-link " + (slug === repo ? "on" : "")} onClick={() => go(slug, Object.keys(r.docs)[0])}>
                  <span className={"pt-star " + (slug === repo ? "lode" : "")} /> {r.label}
                </div>
                {slug === repo && Object.entries(r.docs).map(([p, d]) => (
                  <div key={p} className={"pt-link " + (p === path ? "on" : "")} style={{ paddingLeft: 26 }} onClick={() => go(slug, p)}>
                    <span className={"pt-star " + (p === path ? "lode" : "dim")} /> {d.title}
                  </div>
                ))}
              </div>
            ))}
          </div>

          <div className="pt-panel pt-plate">
            <div className="pt-crumb">{DATA[repo].label} / {path} · {doc.coord}</div>
            <h2>{doc.title}</h2>
            {doc.body.map((b, i) => (
              <div key={i}>
                {b.h && <h3>{b.h}</h3>}
                <p>
                  {b.t}{" "}
                  {b.sight && <span className="pt-sight" onClick={() => go(b.sight.repo, b.sight.path)}>sight → {b.sight.repo.replace("github:", "")}/{b.sight.path}</span>}
                </p>
              </div>
            ))}
          </div>

          <div className="pt-panel pt-aside">
            <div className="h">provenance</div>
            <div className="pt-prov">
              repo · {DATA[repo].label}<br />path · {path}<br />commit · {doc.commit}<br />coord · {doc.coord}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
