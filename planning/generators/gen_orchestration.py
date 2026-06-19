import csv, json, pathlib

OUT = pathlib.Path("/mnt/user-data/outputs")

# ---- load canonical tickets from the backlog CSV (single source of truth) ----
rows = list(csv.DictReader(open(OUT / "lodestar-backlog.csv")))
tk = {}
for r in rows:
    tid = r["Issue ID"]
    deps = [d.strip() for d in r["Dependencies"].split(",") if d.strip()]
    tk[tid] = {
        "id": tid, "num": int(tid.split("-")[1]), "title": r["Summary"],
        "type": r["Issue Type"], "points": int(r["Story Points"]),
        "epic": r["Epic"].split(" ")[0], "phase": int(r["Phase"].replace("Phase ", "")),
        "sprint": r["Sprint"], "deps": deps, "status": r["Status"],
    }

# ---- lanes: a track one agent can own with minimal cross-talk ----
LANES = [
    {"id":"F0","name":"Foundations","color":"#16211f","note":"contract gate — must stabilise before heavy fan-out"},
    {"id":"ING","name":"Ingestion","color":"#0e5c5a","note":"git extraction → the keystone pipeline"},
    {"id":"RAG","name":"Retrieval & eval","color":"#137a6f","note":"chunk, embed, retrieve, measure"},
    {"id":"PROV","name":"Providers & auth","color":"#2f7d63","note":"mostly independent after the interface"},
    {"id":"UI","name":"Serving / UI","color":"#cf5a32","note":"gated on mockup sign-off"},
    {"id":"SEC","name":"Security / ACL","color":"#9a7b22","note":"design spike → enforcement"},
    {"id":"MCP","name":"MCP","color":"#9a5bcf","note":"agent-facing surface"},
    {"id":"INF","name":"Infra & deploy","color":"#5b6b68","note":"storage, packaging, desktop, observability"},
]
LANE = {
 "LDS-1":"F0","LDS-2":"F0","LDS-3":"F0","LDS-4":"F0",
 "LDS-6":"ING","LDS-8":"ING","LDS-9":"ING","LDS-17":"ING","LDS-18":"ING","LDS-19":"ING",
 "LDS-7":"RAG","LDS-10":"RAG","LDS-11":"RAG","LDS-12":"RAG","LDS-13":"RAG","LDS-15":"RAG","LDS-16":"RAG",
 "LDS-5":"PROV","LDS-30":"PROV","LDS-31":"PROV","LDS-32":"PROV","LDS-33":"PROV","LDS-34":"PROV","LDS-35":"PROV","LDS-36":"PROV",
 "LDS-20":"UI","LDS-21":"UI","LDS-22":"UI","LDS-23":"UI","LDS-24":"UI","LDS-25":"UI","LDS-43":"UI",
 "LDS-46":"UI","LDS-47":"UI","LDS-48":"UI","LDS-49":"UI",
 "LDS-14":"SEC","LDS-38":"SEC",
 "LDS-26":"MCP","LDS-27":"MCP","LDS-28":"MCP","LDS-29":"MCP",
 "LDS-37":"INF","LDS-39":"INF","LDS-40":"INF","LDS-41":"INF","LDS-42":"INF","LDS-44":"INF","LDS-45":"INF",
}
for tid,t in tk.items():
    t["lane"] = LANE[tid]

# ---- wave (earliest start) = longest dependency chain to this node ----
from functools import lru_cache
@lru_cache(maxsize=None)
def depth(tid):
    d = tk[tid]["deps"]
    return 0 if not d else 1 + max(depth(x) for x in d)
for tid,t in tk.items():
    t["wave"] = depth(tid)
MAXW = max(t["wave"] for t in tk.values())

# ---- critical path: backtrack the longest chain ----
end = max(tk.values(), key=lambda t:(t["wave"], t["points"]))["id"]
crit, cur = [], end
while cur:
    crit.append(cur)
    deps = tk[cur]["deps"]
    cur = max(deps, key=lambda x: tk[x]["wave"]) if deps else None
crit = set(crit)
for tid,t in tk.items():
    t["critical"] = tid in crit

tickets = sorted(tk.values(), key=lambda x:x["num"])
crit_pts = sum(tk[c]["points"] for c in crit)
total_pts = sum(t["points"] for t in tickets)
wave0 = sorted([t["id"] for t in tickets if t["wave"]==0], key=lambda x:int(x.split('-')[1]))

# ---- enriched CSV for the real tracker ----
with open(OUT / "lodestar-backlog-orchestration.csv","w",newline="") as f:
    w = csv.writer(f)
    w.writerow(["Issue ID","Type","Summary","Lane","Wave (earliest start)","On critical path",
                "Story Points","Phase","Sprint","Dependencies"])
    for t in tickets:
        w.writerow([t["id"],t["type"],t["title"],t["lane"],t["wave"],
                    "YES" if t["critical"] else "",t["points"],
                    f'Phase {t["phase"]}',t["sprint"],", ".join(t["deps"])])

# ---- live dispatch board ----
TEMPLATE = r'''
import React, { useState, useEffect, useMemo } from "react";
import { RotateCcw, Zap, GitMerge, CornerDownRight } from "lucide-react";

const LANES = __LANES_JSON__;
const TICKETS = __TICKETS_JSON__;
const MAXW = __MAXW__;
const META = __META_JSON__;
const SEEDED = __SEEDED_JSON__;
const T = Object.fromEntries(TICKETS.map(t=>[t.id,t]));
const LANEC = Object.fromEntries(LANES.map(l=>[l.id,l.color]));
const TYPEC = { Story:"#0e5c5a", Task:"#5b6b68", Spike:"#9a7b22", Chore:"#16211f" };

const STYLE = `
@import url('https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;600;700&family=IBM+Plex+Sans:wght@400;500;600&family=IBM+Plex+Mono:wght@400;500&display=swap');
:root{--ink:#16211f;--paper:#eaeeed;--surface:#fff;--surface2:#f4f7f6;--petrol:#0e5c5a;--petrol-deep:#0a403f;--petrol-tint:#dcebe8;--ember:#cf5a32;--slate:#5b6b68;--line:#d2dbd8;--fd:'Space Grotesk',system-ui,sans-serif;--fb:'IBM Plex Sans',system-ui,sans-serif;--fm:'IBM Plex Mono',monospace;}
*{box-sizing:border-box}
.o-root{background:var(--paper);color:var(--ink);font-family:var(--fb);min-height:100%;font-size:15px;line-height:1.5}
.o-wrap{max-width:1180px;margin:0 auto;padding:32px 26px 90px}
.o-eye{font-family:var(--fm);font-size:11px;letter-spacing:2px;text-transform:uppercase;color:var(--ember)}
.o-h1{font-family:var(--fd);font-weight:700;font-size:30px;margin:8px 0 0;letter-spacing:-.4px}
.o-lead{color:#33403d;max-width:70ch;margin:9px 0 0}
.o-stats{display:flex;gap:24px;flex-wrap:wrap;margin:20px 0 0}
.o-stats .n{font-family:var(--fd);font-weight:700;font-size:24px;color:var(--petrol-deep);line-height:1}
.o-stats .l{font-family:var(--fm);font-size:10px;letter-spacing:.8px;text-transform:uppercase;color:var(--slate);margin-top:5px;max-width:120px}
.o-bar{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin:22px 0 6px}
.o-btn{display:inline-flex;align-items:center;gap:7px;border:1px solid var(--line);background:var(--surface);font-family:var(--fb);font-size:13px;color:var(--ink);padding:8px 13px;border-radius:9px;cursor:pointer}
.o-btn.on{background:var(--ink);color:#fff;border-color:var(--ink)}
.o-dispatch{background:var(--ink);color:#cfdad7;border-radius:13px;padding:16px 20px;margin-top:14px}
.o-dispatch h3{font-family:var(--fd);color:#fff;font-size:15px;margin:0 0 4px;display:flex;align-items:center;gap:8px}
.o-q{display:flex;gap:7px;flex-wrap:wrap;margin-top:10px}
.o-qchip{font-family:var(--fm);font-size:12px;background:#22312d;color:#eaf3f0;border:0;padding:6px 10px;border-radius:7px;cursor:pointer;display:flex;align-items:center;gap:7px}
.o-qchip:hover{background:#2c3f3a}
.o-qdot{width:8px;height:8px;border-radius:2px}
.o-counts{display:flex;gap:18px;font-family:var(--fm);font-size:11px;color:#8aa39d;margin-top:6px}
.o-counts b{color:#fff}
.o-matrix{margin-top:24px;overflow-x:auto;border:1px solid var(--line);border-radius:13px;background:var(--surface)}
.o-grid{display:grid;grid-template-columns:128px repeat(${MAXW+1}, minmax(96px,1fr));min-width:760px}
.o-axis{font-family:var(--fm);font-size:10px;letter-spacing:.5px;text-transform:uppercase;color:var(--slate);padding:10px 8px;border-bottom:1px solid var(--line);background:var(--surface2);position:sticky;top:0}
.o-axis.lbl{text-align:left}
.o-lane-l{padding:12px 10px;border-bottom:1px solid var(--line-soft,#eef2f1);display:flex;flex-direction:column;gap:3px;justify-content:center}
.o-lane-name{font-family:var(--fd);font-weight:600;font-size:13px;display:flex;align-items:center;gap:7px}
.o-lane-dot{width:9px;height:9px;border-radius:2px;flex:0 0 auto}
.o-lane-note{font-size:10.5px;color:var(--slate);line-height:1.3}
.o-cell{border-bottom:1px solid #eef2f1;border-left:1px solid #f1f5f4;padding:8px 6px;display:flex;flex-direction:column;gap:6px;min-height:54px}
.o-tk{position:relative;text-align:left;border:1px solid var(--line);background:#fff;border-radius:8px;padding:6px 8px;cursor:pointer;transition:transform .04s,box-shadow .12s,opacity .12s}
.o-tk:hover{box-shadow:0 2px 8px rgba(0,0,0,.08)}
.o-tk .tid{font-family:var(--fm);font-size:11px;font-weight:500}
.o-tk .ttl{font-size:10.5px;color:#3a4744;line-height:1.25;margin-top:2px;overflow:hidden;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical}
.o-tk .pt{font-family:var(--fm);font-size:9.5px;color:var(--slate);margin-top:3px}
.o-tk.crit{border-color:var(--ember);box-shadow:inset 3px 0 0 var(--ember)}
.o-tk.done{opacity:.5;background:var(--surface2)}
.o-tk.done .tid{text-decoration:line-through}
.o-tk.ready{border-color:var(--petrol);box-shadow:0 0 0 2px var(--petrol-tint)}
.o-tk.sel{outline:2px solid var(--ink);outline-offset:1px}
.o-tk.dephi{box-shadow:0 0 0 2px #f6c9a8}
.o-check{position:absolute;top:5px;right:6px;font-size:11px;color:var(--petrol)}
.o-detail{margin-top:16px;background:var(--surface);border:1px solid var(--line);border-radius:13px;padding:18px 22px}
.o-dh{font-family:var(--fd);font-weight:600;font-size:17px}
.o-dmeta{display:flex;gap:8px;flex-wrap:wrap;align-items:center;margin-top:8px}
.o-tag{font-family:var(--fm);font-size:11px;color:var(--slate);background:var(--surface2);border:1px solid var(--line);border-radius:6px;padding:3px 8px}
.o-ty{font-family:var(--fm);font-size:9.5px;letter-spacing:.5px;text-transform:uppercase;color:#fff;padding:3px 7px;border-radius:5px}
.o-deps{display:flex;gap:7px;flex-wrap:wrap;margin-top:6px}
.o-dep{font-family:var(--fm);font-size:11px;border:0;border-radius:6px;padding:5px 9px;cursor:pointer}
.o-markbtn{border:0;border-radius:9px;padding:9px 15px;font-family:var(--fb);font-weight:600;font-size:13px;cursor:pointer;color:#fff;background:var(--petrol);margin-top:12px}
.o-markbtn.undo{background:var(--slate)}
.o-block{font-size:13px;color:var(--ember);margin-top:8px}
.o-legend{display:flex;gap:16px;flex-wrap:wrap;margin-top:14px;font-family:var(--fm);font-size:11px;color:var(--slate)}
.o-legend span{display:inline-flex;align-items:center;gap:6px}
.o-key{width:16px;height:11px;border-radius:3px;display:inline-block}
@media(max-width:640px){.o-wrap{padding:20px 14px 70px}}
.o-tk:focus-visible,.o-btn:focus-visible,.o-qchip:focus-visible,.o-dep:focus-visible,.o-markbtn:focus-visible{outline:2px solid var(--ember);outline-offset:2px}
`;

export default function App(){
  const [done,setDone]=useState(()=>new Set(SEEDED));
  const [sel,setSel]=useState(null);
  const [loaded,setLoaded]=useState(false);
  const [showCrit,setShowCrit]=useState(true);

  useEffect(()=>{(async()=>{
    try{ if(window.storage){ const r=await window.storage.get("lds_done"); if(r&&r.value){ const saved=JSON.parse(r.value); setDone(new Set([...SEEDED,...saved])); } } }catch(e){}
    setLoaded(true);
  })();},[]);
  useEffect(()=>{ if(!loaded) return;
    (async()=>{ try{ if(window.storage) await window.storage.set("lds_done", JSON.stringify([...done])); }catch(e){} })();
  },[done,loaded]);

  const isReady = (t)=> !done.has(t.id) && t.deps.every(d=>done.has(d));
  const ready = useMemo(()=>TICKETS.filter(isReady).sort((a,b)=>a.wave-b.wave||a.num-b.num),[done]);
  const blocked = TICKETS.filter(t=>!done.has(t.id) && !isReady(t)).length;

  const toggle = (id)=> setDone(prev=>{ const n=new Set(prev); n.has(id)?n.delete(id):n.add(id); return n; });

  const selT = sel? T[sel]:null;
  const selDeps = selT? new Set(selT.deps):new Set();
  const dependents = selT? new Set(TICKETS.filter(t=>t.deps.includes(sel)).map(t=>t.id)):new Set();

  const cell = (lane,wave)=> TICKETS.filter(t=>t.lane===lane && t.wave===wave).sort((a,b)=>a.num-b.num);

  return (
    <div className="o-root"><style>{STYLE}</style><div className="o-wrap">
      <div className="o-eye">Lodestar · build orchestration</div>
      <h1 className="o-h1">Parallel lanes, one dependency graph</h1>
      <p className="o-lead">Each lane is a track one agent can own. Columns are waves — the earliest a ticket can start, set by its dependencies. A vertical slice is work that runs at the same time; the orange spine is the critical path, the floor no amount of agents can shorten. Tick a ticket done and the dispatch queue recomputes.</p>

      <div className="o-stats">
        <div><div className="n">{LANES.length}</div><div className="l">parallel lanes</div></div>
        <div><div className="n">{META.wave0}</div><div className="l">start day one, in parallel</div></div>
        <div><div className="n">{MAXW+1}</div><div className="l">waves (serial depth)</div></div>
        <div><div className="n">{META.critN}</div><div className="l">tickets on critical path</div></div>
        <div><div className="n">{META.critPts}<span style={{fontSize:14,color:"var(--slate)"}}> / {META.totalPts}</span></div><div className="l">critical-path pts vs total</div></div>
      </div>

      <div className="o-bar">
        <button className={"o-btn"+(showCrit?" on":"")} onClick={()=>setShowCrit(!showCrit)}><Zap size={14}/> Critical path</button>
        <button className="o-btn" onClick={()=>{setDone(new Set(SEEDED));setSel(null);}}><RotateCcw size={14}/> Reset to baseline</button>
      </div>

      <div className="o-dispatch">
        <h3><CornerDownRight size={16}/> Dispatch now — {ready.length} ready</h3>
        <div style={{fontSize:13,color:"#aebfba"}}>Tickets whose dependencies are all done. Hand these to free agents; tick them off as they merge.</div>
        <div className="o-q">
          {ready.length===0 && <span style={{fontFamily:"var(--fm)",fontSize:12,color:"#8aa39d"}}>Nothing ready — everything is done or blocked.</span>}
          {ready.map(t=>(
            <button key={t.id} className="o-qchip" onClick={()=>setSel(t.id)}>
              <span className="o-qdot" style={{background:LANEC[t.lane]}}/>{t.id}<span style={{color:"#8aa39d"}}>· {t.lane}</span>
            </button>
          ))}
        </div>
        <div className="o-counts"><span>Done <b>{done.size}</b></span><span>Ready <b>{ready.length}</b></span><span>Blocked <b>{blocked}</b></span></div>
      </div>

      {selT && (
        <div className="o-detail">
          <div className="o-dh">{selT.id} · {selT.title}</div>
          <div className="o-dmeta">
            <span className="o-ty" style={{background:TYPEC[selT.type]}}>{selT.type}</span>
            <span className="o-tag" style={{borderColor:LANEC[selT.lane],color:LANEC[selT.lane]}}>{LANES.find(l=>l.id===selT.lane).name}</span>
            <span className="o-tag">Wave {selT.wave}</span>
            <span className="o-tag">{selT.points} pts</span>
            {selT.critical && <span className="o-tag" style={{borderColor:"var(--ember)",color:"var(--ember)"}}>critical path</span>}
          </div>
          <div style={{marginTop:12,fontFamily:"var(--fm)",fontSize:11,color:"var(--slate)"}}>BLOCKED BY</div>
          {selT.deps.length? <div className="o-deps">{selT.deps.map(d=>(
            <button key={d} className="o-dep" style={{background:done.has(d)?"var(--petrol-tint)":"#f6e2d8",color:done.has(d)?"var(--petrol-deep)":"#8a3a1f"}} onClick={()=>setSel(d)}>
              {done.has(d)?"✓ ":"○ "}{d}</button>))}</div>
            : <div style={{fontSize:13,color:"var(--slate)"}}>Nothing — startable immediately.</div>}
          {dependents.size>0 && <><div style={{marginTop:12,fontFamily:"var(--fm)",fontSize:11,color:"var(--slate)"}}>UNLOCKS</div>
            <div className="o-deps">{[...dependents].map(d=>(<button key={d} className="o-dep" style={{background:"var(--surface2)",color:"var(--ink)"}} onClick={()=>setSel(d)}>{d}</button>))}</div></>}
          {!done.has(selT.id) && !selT.deps.every(d=>done.has(d)) && <div className="o-block">Can't start yet — {selT.deps.filter(d=>!done.has(d)).length} dependency(ies) still open.</div>}
          <button className={"o-markbtn"+(done.has(selT.id)?" undo":"")} onClick={()=>toggle(selT.id)}>{done.has(selT.id)?"Mark not done":"Mark done"}</button>
        </div>
      )}

      <div className="o-matrix"><div className="o-grid">
        <div className="o-axis lbl">Lane \\ Wave</div>
        {Array.from({length:MAXW+1}).map((_,w)=><div key={w} className="o-axis">W{w}</div>)}
        {LANES.map(l=>(
          <React.Fragment key={l.id}>
            <div className="o-lane-l">
              <div className="o-lane-name"><span className="o-lane-dot" style={{background:l.color}}/>{l.name}</div>
              <div className="o-lane-note">{l.note}</div>
            </div>
            {Array.from({length:MAXW+1}).map((_,w)=>(
              <div className="o-cell" key={w}>
                {cell(l.id,w).map(t=>{
                  const cls=["o-tk"];
                  if(showCrit&&t.critical)cls.push("crit");
                  if(done.has(t.id))cls.push("done");
                  else if(isReady(t))cls.push("ready");
                  if(sel===t.id)cls.push("sel");
                  else if(selDeps.has(t.id)||dependents.has(t.id))cls.push("dephi");
                  return (
                    <button key={t.id} className={cls.join(" ")} onClick={()=>setSel(t.id)}>
                      {done.has(t.id)&&<span className="o-check">✓</span>}
                      <div className="tid">{t.id}</div>
                      <div className="ttl">{t.title}</div>
                      <div className="pt">{t.points}pt</div>
                    </button>
                  );
                })}
              </div>
            ))}
          </React.Fragment>
        ))}
      </div></div>

      <div className="o-legend">
        <span><i className="o-key" style={{background:"#fff",border:"1px solid var(--petrol)",boxShadow:"0 0 0 2px var(--petrol-tint)"}}/> ready to dispatch</span>
        <span><i className="o-key" style={{background:"#fff",boxShadow:"inset 3px 0 0 var(--ember)",border:"1px solid var(--ember)"}}/> critical path</span>
        <span><i className="o-key" style={{background:"var(--surface2)",border:"1px solid var(--line)"}}/> done</span>
        <span><GitMerge size={13}/> tickets pulling deps from another lane are your sync points</span>
      </div>
    </div></div>
  );
}
'''

seeded = [t["id"] for t in tickets if t.get("status") in ("Done","Intermediate")]
meta = {"wave0":len(wave0),"critN":len(crit),"critPts":crit_pts,"totalPts":total_pts}
jsx = (TEMPLATE
       .replace("__LANES_JSON__", json.dumps(LANES))
       .replace("__TICKETS_JSON__", json.dumps(tickets))
       .replace("__SEEDED_JSON__", json.dumps(seeded))
       .replace("__META_JSON__", json.dumps(meta))
       .replace("${MAXW+1}", str(MAXW+1))
       .replace("__MAXW__", str(MAXW)))
(OUT / "lodestar-orchestration.jsx").write_text(jsx)

print("lanes:", len(LANES), "maxwave:", MAXW, "(waves W0..W%d)" % MAXW)
print("critical path:", " → ".join(sorted(crit, key=lambda x:tk[x]["wave"])), f"({len(crit)} tk, {crit_pts}/{total_pts} pts)")
print("day-one starts (no deps):", ", ".join(wave0))
