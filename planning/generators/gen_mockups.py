import pathlib
OUT = pathlib.Path("/mnt/user-data/outputs")

# ============================================================== DESIGN SYSTEM (LDS-46)
DS = """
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
"""

SF_SCRIPT = """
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
"""

def page(title, active, body, extra_css="", extra_js=""):
    nav = "".join(
        f'<a class="{ "on" if k==active else "" }">{k.title()}</a>'
        for k in ["sources","portal","ask","index"]
    )
    return f"""<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1"><title>{title}</title>
<style>{DS}{extra_css}</style></head><body>
<svg id="starfield" preserveAspectRatio="xMidYMid slice" aria-hidden="true"></svg>
<div class="topbar"><div class="mark"><span class="sigil"><i></i></span><span class="wordmark">Lode<em>star</em></span></div>
<nav class="nav">{nav}</nav><div class="spacer"></div>
<div class="readout">FIELD OF VIEW &nbsp;<b>5 constellations · 21 stars · 2 providers</b></div></div>
<div class="wrap">{body}</div>
<script>{SF_SCRIPT}{extra_js}</script></body></html>"""

# ============================================================== SOURCES (LDS-47)
sources_css = """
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
"""
sources_body = """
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
"""

# ============================================================== PORTAL (LDS-48)
portal_css = """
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
"""
portal_body = """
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
"""

# ============================================================== INDEX (LDS-49)
index_css = """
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
"""
index_body = """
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
"""

# ============================================================== EMIT
(OUT / "lodestar-design-system.css").write_text(DS.strip() + "\n")
files = {
    "lodestar-mockup-sources-v2.html": page("Lodestar · Sources", "sources", sources_body, sources_css),
    "lodestar-mockup-portal-v2.html":  page("Lodestar · Portal",  "portal",  portal_body,  portal_css),
    "lodestar-mockup-index-v2.html":   page("Lodestar · Index",   "index",   index_body,   index_css),
}
for name, html in files.items():
    (OUT / name).write_text(html)
    print("wrote", name, len(html), "bytes")
print("wrote lodestar-design-system.css", len(DS), "bytes")
