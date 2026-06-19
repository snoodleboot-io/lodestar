
import React, { useState, useEffect, useMemo } from "react";
import { RotateCcw, Zap, GitMerge, CornerDownRight } from "lucide-react";

const LANES = [{"id": "F0", "name": "Foundations", "color": "#16211f", "note": "contract gate \u2014 must stabilise before heavy fan-out"}, {"id": "ING", "name": "Ingestion", "color": "#0e5c5a", "note": "git extraction \u2192 the keystone pipeline"}, {"id": "RAG", "name": "Retrieval & eval", "color": "#137a6f", "note": "chunk, embed, retrieve, measure"}, {"id": "PROV", "name": "Providers & auth", "color": "#2f7d63", "note": "mostly independent after the interface"}, {"id": "UI", "name": "Serving / UI", "color": "#cf5a32", "note": "gated on mockup sign-off"}, {"id": "SEC", "name": "Security / ACL", "color": "#9a7b22", "note": "design spike \u2192 enforcement"}, {"id": "MCP", "name": "MCP", "color": "#9a5bcf", "note": "agent-facing surface"}, {"id": "INF", "name": "Infra & deploy", "color": "#5b6b68", "note": "storage, packaging, desktop, observability"}];
const TICKETS = [{"id": "LDS-1", "num": 1, "title": "Repo, Go module & CI scaffold", "type": "Chore", "points": 2, "epic": "E0", "phase": 0, "sprint": "M1", "deps": [], "status": "Done", "lane": "F0", "wave": 0, "critical": true}, {"id": "LDS-2", "num": 2, "title": "Storage interface + sqlite-vec backend", "type": "Task", "points": 5, "epic": "E0", "phase": 0, "sprint": "M1", "deps": ["LDS-1"], "status": "Intermediate", "lane": "F0", "wave": 1, "critical": false}, {"id": "LDS-3", "num": 3, "title": "Model-runtime interface + HTTP client", "type": "Task", "points": 3, "epic": "E0", "phase": 0, "sprint": "M1", "deps": ["LDS-1"], "status": "Done", "lane": "F0", "wave": 1, "critical": false}, {"id": "LDS-4", "num": 4, "title": "Provider interface + GitHub client", "type": "Task", "points": 5, "epic": "E0", "phase": 0, "sprint": "M1", "deps": ["LDS-1"], "status": "Done", "lane": "F0", "wave": 1, "critical": true}, {"id": "LDS-5", "num": 5, "title": "Connect GitHub via read-only PAT", "type": "Story", "points": 3, "epic": "E1", "phase": 1, "sprint": "M1", "deps": ["LDS-4"], "status": "Done", "lane": "PROV", "wave": 2, "critical": false}, {"id": "LDS-6", "num": 6, "title": "Blobless sparse checkout of markdown", "type": "Story", "points": 5, "epic": "E1", "phase": 1, "sprint": "M1", "deps": ["LDS-4"], "status": "Intermediate", "lane": "ING", "wave": 2, "critical": true}, {"id": "LDS-7", "num": 7, "title": "Markdown chunker + frontmatter parser", "type": "Task", "points": 5, "epic": "E1", "phase": 1, "sprint": "M1", "deps": [], "status": "Done", "lane": "RAG", "wave": 0, "critical": false}, {"id": "LDS-8", "num": 8, "title": "Secret scan + quarantine on ingest", "type": "Story", "points": 3, "epic": "E1", "phase": 1, "sprint": "M1", "deps": ["LDS-6"], "status": "Done", "lane": "ING", "wave": 3, "critical": true}, {"id": "LDS-9", "num": 9, "title": "Ingestion pipeline wiring", "type": "Story", "points": 3, "epic": "E1", "phase": 1, "sprint": "M1", "deps": ["LDS-2", "LDS-3", "LDS-6", "LDS-7", "LDS-8"], "status": "Done", "lane": "ING", "wave": 4, "critical": true}, {"id": "LDS-10", "num": 10, "title": "Dense retrieval endpoint", "type": "Story", "points": 3, "epic": "E2", "phase": 2, "sprint": "M1", "deps": ["LDS-2", "LDS-3", "LDS-9"], "status": "Done", "lane": "RAG", "wave": 5, "critical": true}, {"id": "LDS-11", "num": 11, "title": "Grounded answer with citations", "type": "Story", "points": 5, "epic": "E2", "phase": 2, "sprint": "M1", "deps": ["LDS-10"], "status": "Done", "lane": "RAG", "wave": 6, "critical": true}, {"id": "LDS-12", "num": 12, "title": "Eval harness v0", "type": "Task", "points": 5, "epic": "EX", "phase": 2, "sprint": "M1", "deps": ["LDS-10"], "status": "Done", "lane": "RAG", "wave": 6, "critical": false}, {"id": "LDS-13", "num": 13, "title": "Embedding model bake-off on our docs", "type": "Spike", "points": 3, "epic": "E2", "phase": 2, "sprint": "M2", "deps": ["LDS-12"], "status": "Intermediate", "lane": "RAG", "wave": 7, "critical": false}, {"id": "LDS-14", "num": 14, "title": "ACL / permission model design", "type": "Spike", "points": 5, "epic": "EX", "phase": 2, "sprint": "M2", "deps": [], "status": "Done", "lane": "SEC", "wave": 0, "critical": false}, {"id": "LDS-15", "num": 15, "title": "Hybrid retrieval (dense + BM25 fusion)", "type": "Story", "points": 5, "epic": "E2", "phase": 2, "sprint": "M2", "deps": ["LDS-10"], "status": "Done", "lane": "RAG", "wave": 6, "critical": false}, {"id": "LDS-16", "num": 16, "title": "Reranking pass", "type": "Story", "points": 3, "epic": "E2", "phase": 2, "sprint": "M2", "deps": ["LDS-15"], "status": "Done", "lane": "RAG", "wave": 7, "critical": false}, {"id": "LDS-17", "num": 17, "title": "Incremental sync (diff last-indexed..HEAD)", "type": "Story", "points": 5, "epic": "E1", "phase": 2, "sprint": "M2", "deps": ["LDS-9"], "status": "Done", "lane": "ING", "wave": 5, "critical": false}, {"id": "LDS-18", "num": 18, "title": "GitHub webhook-triggered refresh", "type": "Story", "points": 3, "epic": "E1", "phase": 2, "sprint": "M2", "deps": ["LDS-17"], "status": "Done", "lane": "ING", "wave": 6, "critical": false}, {"id": "LDS-19", "num": 19, "title": "Freshness signal on chunks & answers", "type": "Story", "points": 2, "epic": "E1", "phase": 2, "sprint": "M2", "deps": ["LDS-17"], "status": "Done", "lane": "ING", "wave": 6, "critical": false}, {"id": "LDS-20", "num": 20, "title": "Ask mockup sign-off (flagship, star-chart style)", "type": "Task", "points": 2, "epic": "E3", "phase": 3, "sprint": "", "deps": [], "status": "Done", "lane": "UI", "wave": 0, "critical": false}, {"id": "LDS-21", "num": 21, "title": "Portal API: doc tree + render", "type": "Story", "points": 3, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-9"], "status": "Done", "lane": "UI", "wave": 5, "critical": false}, {"id": "LDS-22", "num": 22, "title": "Portal frontend from approved (star-chart) mockup", "type": "Story", "points": 8, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-46", "LDS-48", "LDS-21"], "status": "Done", "lane": "UI", "wave": 6, "critical": false}, {"id": "LDS-23", "num": 23, "title": "Cross-repo link resolution", "type": "Story", "points": 5, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-22"], "status": "Done", "lane": "UI", "wave": 7, "critical": false}, {"id": "LDS-24", "num": 24, "title": "Ask UI \u2014 port approved star-chart mockup to React", "type": "Story", "points": 8, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-11", "LDS-46"], "status": "Done", "lane": "UI", "wave": 7, "critical": false}, {"id": "LDS-25", "num": 25, "title": "Index & sync status screen (star-chart style)", "type": "Story", "points": 3, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-46", "LDS-49"], "status": "Done", "lane": "UI", "wave": 3, "critical": false}, {"id": "LDS-26", "num": 26, "title": "MCP server: search + fetch tools", "type": "Story", "points": 5, "epic": "E4", "phase": 4, "sprint": "", "deps": ["LDS-11"], "status": "Done", "lane": "MCP", "wave": 7, "critical": true}, {"id": "LDS-27", "num": 27, "title": "MCP ACL enforcement", "type": "Story", "points": 5, "epic": "E4", "phase": 4, "sprint": "", "deps": ["LDS-14", "LDS-26"], "status": "Done", "lane": "MCP", "wave": 8, "critical": true}, {"id": "LDS-28", "num": 28, "title": "Usage / anti-pattern doc weighting", "type": "Story", "points": 3, "epic": "E4", "phase": 4, "sprint": "", "deps": ["LDS-7", "LDS-26"], "status": "Done", "lane": "MCP", "wave": 8, "critical": false}, {"id": "LDS-29", "num": 29, "title": "MCP audit logging + rate limiting", "type": "Task", "points": 3, "epic": "E4", "phase": 4, "sprint": "", "deps": ["LDS-26"], "status": "Done", "lane": "MCP", "wave": 8, "critical": false}, {"id": "LDS-30", "num": 30, "title": "Provider conformance test suite", "type": "Task", "points": 3, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-4"], "status": "Done", "lane": "PROV", "wave": 2, "critical": false}, {"id": "LDS-31", "num": 31, "title": "GitLab provider", "type": "Story", "points": 5, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-30"], "status": "Done", "lane": "PROV", "wave": 3, "critical": false}, {"id": "LDS-32", "num": 32, "title": "Bitbucket provider", "type": "Story", "points": 5, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-30"], "status": "Done", "lane": "PROV", "wave": 3, "critical": false}, {"id": "LDS-33", "num": 33, "title": "Gitea provider", "type": "Story", "points": 3, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-30"], "status": "Done", "lane": "PROV", "wave": 3, "critical": false}, {"id": "LDS-34", "num": 34, "title": "Azure DevOps provider", "type": "Story", "points": 8, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-30"], "status": "Done", "lane": "PROV", "wave": 3, "critical": false}, {"id": "LDS-35", "num": 35, "title": "GitHub App auth (short-lived tokens)", "type": "Story", "points": 5, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-5"], "status": "Done", "lane": "PROV", "wave": 3, "critical": false}, {"id": "LDS-36", "num": 36, "title": "OAuth device-flow connect", "type": "Story", "points": 3, "epic": "E5", "phase": 5, "sprint": "", "deps": ["LDS-5"], "status": "Done", "lane": "PROV", "wave": 3, "critical": false}, {"id": "LDS-37", "num": 37, "title": "pgvector storage backend", "type": "Story", "points": 5, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-2"], "status": "Intermediate", "lane": "INF", "wave": 2, "critical": false}, {"id": "LDS-38", "num": 38, "title": "ACL-filtered retrieval (implementation)", "type": "Story", "points": 8, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-14"], "status": "Done", "lane": "SEC", "wave": 1, "critical": false}, {"id": "LDS-39", "num": 39, "title": "All-in-one Docker image", "type": "Task", "points": 2, "epic": "E6", "phase": 6, "sprint": "", "deps": [], "status": "Done", "lane": "INF", "wave": 0, "critical": false}, {"id": "LDS-40", "num": 40, "title": "docker-compose (backend + pgvector + runtime)", "type": "Task", "points": 3, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-37", "LDS-39"], "status": "Intermediate", "lane": "INF", "wave": 3, "critical": false}, {"id": "LDS-41", "num": 41, "title": "Helm chart", "type": "Task", "points": 5, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-40"], "status": "Intermediate", "lane": "INF", "wave": 4, "critical": false}, {"id": "LDS-42", "num": 42, "title": "Wails desktop shell", "type": "Story", "points": 8, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-9"], "status": "Intermediate", "lane": "INF", "wave": 5, "critical": false}, {"id": "LDS-43", "num": 43, "title": "PWA: installable + offline reading", "type": "Story", "points": 3, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-22"], "status": "Done", "lane": "UI", "wave": 7, "critical": false}, {"id": "LDS-44", "num": 44, "title": "Observability: query / retrieval / cost", "type": "Task", "points": 5, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-11"], "status": "Done", "lane": "INF", "wave": 7, "critical": false}, {"id": "LDS-45", "num": 45, "title": "Embedding / answer caching + dedup", "type": "Task", "points": 3, "epic": "E6", "phase": 6, "sprint": "", "deps": ["LDS-9"], "status": "Done", "lane": "INF", "wave": 5, "critical": false}, {"id": "LDS-46", "num": 46, "title": "Star-chart design system (tokens + components)", "type": "Task", "points": 5, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-20"], "status": "Done", "lane": "UI", "wave": 1, "critical": false}, {"id": "LDS-47", "num": 47, "title": "Sources screen \u2014 redraw in star-chart style", "type": "Story", "points": 3, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-46"], "status": "Done", "lane": "UI", "wave": 2, "critical": false}, {"id": "LDS-48", "num": 48, "title": "Portal screen \u2014 redraw in star-chart style", "type": "Story", "points": 3, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-46"], "status": "Done", "lane": "UI", "wave": 2, "critical": false}, {"id": "LDS-49", "num": 49, "title": "Index screen \u2014 redraw in star-chart style", "type": "Story", "points": 3, "epic": "E3", "phase": 3, "sprint": "", "deps": ["LDS-46"], "status": "Done", "lane": "UI", "wave": 2, "critical": false}];
const MAXW = 8;
const META = {"wave0": 5, "critN": 9, "critPts": 36, "totalPts": 206};
const SEEDED = ["LDS-1", "LDS-2", "LDS-3", "LDS-4", "LDS-5", "LDS-6", "LDS-7", "LDS-8", "LDS-9", "LDS-10", "LDS-11", "LDS-12", "LDS-13", "LDS-14", "LDS-15", "LDS-16", "LDS-17", "LDS-18", "LDS-19", "LDS-20", "LDS-21", "LDS-22", "LDS-23", "LDS-24", "LDS-25", "LDS-26", "LDS-27", "LDS-28", "LDS-29", "LDS-30", "LDS-31", "LDS-32", "LDS-33", "LDS-34", "LDS-35", "LDS-36", "LDS-37", "LDS-38", "LDS-39", "LDS-40", "LDS-41", "LDS-42", "LDS-43", "LDS-44", "LDS-45", "LDS-46", "LDS-47", "LDS-48", "LDS-49"];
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
.o-grid{display:grid;grid-template-columns:128px repeat(9, minmax(96px,1fr));min-width:760px}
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
