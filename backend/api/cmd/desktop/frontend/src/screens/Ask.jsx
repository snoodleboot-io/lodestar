import React, { useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../bridge.js'

const W = 1100
const H = 680

function hash(str) {
  let h = 2166136261
  for (let i = 0; i < str.length; i++) { h ^= str.charCodeAt(i); h = Math.imul(h, 16777619) }
  return h >>> 0
}
function rand01(seed) {
  let t = (seed + 0x6d2b79f5) | 0
  t = Math.imul(t ^ (t >>> 15), t | 1)
  t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296
}
const clamp = (v, lo, hi) => Math.max(lo, Math.min(hi, v))

// "repo · path · commit" citation -> star id "repo|path"
function citeId(cite) {
  const [repo, path] = cite.split(' · ')
  return `${repo}|${path}`
}

// Deterministic layout: constellations (repos) on a grid, stars around each centre.
function useLayout(stars) {
  return useMemo(() => {
    const byRepo = {}
    stars.forEach((s) => { (byRepo[s.repo] ||= []).push(s) })
    const repos = Object.keys(byRepo)
    const cols = Math.ceil(Math.sqrt(repos.length || 1))
    const cellW = W / cols
    const cellH = (H - 150) / Math.ceil((repos.length || 1) / cols)
    const pos = {}
    const labels = []
    repos.forEach((repo, ri) => {
      const cx = (ri % cols) * cellW + cellW / 2
      const cy = 110 + Math.floor(ri / cols) * cellH + cellH / 2
      const arr = byRepo[repo]
      const R = Math.min(cellW, cellH) * 0.3
      arr.forEach((s, si) => {
        const seed = hash(s.id)
        const ang = (si / Math.max(arr.length, 1)) * Math.PI * 2 + (rand01(seed) - 0.5) * 0.6
        const rad = arr.length === 1 ? 0 : R * (0.5 + rand01(seed >> 3) * 0.6)
        pos[s.id] = { x: cx + Math.cos(ang) * rad, y: cy + Math.sin(ang) * rad }
      })
      labels.push({ repo, name: arr[0].repoName, provider: arr[0].provider, x: cx, y: cy - R - 16 })
    })
    return { pos, byRepo, labels }
  }, [stars])
}

export default function Ask() {
  const [q, setQ] = useState('How do we rotate service tokens, and what does the billing client do?')
  const [sky, setSky] = useState(null)
  const [err, setErr] = useState(null)
  const [res, setRes] = useState(null)
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [cited, setCited] = useState(new Set())
  const [seq, setSeq] = useState(0)
  const [view, setView] = useState({ k: 1, x: 0, y: 0 })
  const svgRef = useRef(null)
  const drag = useRef(null)

  useEffect(() => { api.sky().then(setSky).catch((e) => setErr(String(e))) }, [])

  const stars = sky?.stars || []
  const edges = sky?.edges || []
  const { pos, byRepo, labels } = useLayout(stars)
  const observer = { x: W / 2, y: H - 26 }

  async function sight() {
    const text = q.trim()
    if (!text) return
    setBusy(true)
    try {
      const r = await api.ask(text)
      setRes(r); setOpen(true)
      setCited(new Set((r.citations || []).map(citeId)))
      setSeq((s) => s + 1)
    } catch (e) {
      setRes({ answer: String(e), grounded: false, citations: [] }); setOpen(true)
    } finally {
      setBusy(false)
    }
  }

  // client px -> viewBox coords
  function toVB(clientX, clientY) {
    const r = svgRef.current.getBoundingClientRect()
    return { x: ((clientX - r.left) / r.width) * W, y: ((clientY - r.top) / r.height) * H }
  }
  function onWheel(e) {
    e.preventDefault()
    const p = toVB(e.clientX, e.clientY)
    const factor = e.deltaY < 0 ? 1.12 : 1 / 1.12
    setView((v) => {
      const k = clamp(v.k * factor, 0.5, 6)
      const wx = (p.x - v.x) / v.k
      const wy = (p.y - v.y) / v.k
      return { k, x: p.x - wx * k, y: p.y - wy * k }
    })
  }
  function onDown(e) { drag.current = { sx: e.clientX, sy: e.clientY, x: view.x, y: view.y } }
  function onMove(e) {
    if (!drag.current) return
    const r = svgRef.current.getBoundingClientRect()
    const dx = ((e.clientX - drag.current.sx) / r.width) * W
    const dy = ((e.clientY - drag.current.sy) / r.height) * H
    setView((v) => ({ ...v, x: drag.current.x + dx, y: drag.current.y + dy }))
  }
  function onUp() { drag.current = null }

  if (err) return <div className="wrap"><p className="err">{err}</p></div>

  const active = cited.size > 0

  return (
    <>
      <svg
        ref={svgRef} className="asksky" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMidYMid slice"
        onWheel={onWheel} onMouseDown={onDown} onMouseMove={onMove} onMouseUp={onUp} onMouseLeave={onUp}
      >
        <g transform={`translate(${view.x},${view.y}) scale(${view.k})`}>
          {/* edges: real cross-references (link) + similarity neighbours (sim) */}
          {edges.map((e, i) => {
            const a = pos[e.from]; const b = pos[e.to]
            if (!a || !b) return null
            return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y}
              className={e.kind === 'link' ? 'edge link' : 'edge sim'} />
          })}

          {/* constellation lines within each repo */}
          {Object.values(byRepo).map((arr, i) => arr.length > 1 && (
            <polyline key={i} className="constline"
              points={arr.map((s) => pos[s.id]).filter(Boolean).map((p) => `${p.x},${p.y}`).join(' ')} />
          ))}

          {/* labels */}
          {labels.map((l) => (
            <text key={l.repo} className="conlabel" x={l.x} y={l.y} textAnchor="middle">{l.name}</text>
          ))}

          {/* stars */}
          {stars.map((s) => {
            const p = pos[s.id]; if (!p) return null
            const isCited = cited.has(s.id)
            const r = 2.6 + Math.min(s.mag, 5) * 1.5 + (isCited ? 2 : 0)
            const cls = s.occluded ? 'occ' : isCited ? 'lode' : s.freshness === 'stale' ? 'drift' : 'norm'
            const dim = active && !isCited && !s.occluded
            return (
              <g key={s.id} className="starnode" opacity={dim ? 0.28 : 1}>
                <title>{s.repoName} · {s.title}{s.occluded ? ` · occluded (${s.rule})` : ` · ${s.freshness}`}</title>
                {!s.occluded && <circle cx={p.x} cy={p.y} r={r * 2.6} className={`halo ${cls}`} />}
                <circle cx={p.x} cy={p.y} r={r} className={`starc ${cls}`} />
                {isCited && <circle key={seq} cx={p.x} cy={p.y} r={r} className="pulse" />}
              </g>
            )
          })}

          {/* sighting lines from the observer to each cited star */}
          {active && [...cited].map((id) => pos[id] && (
            <line key={`sl-${seq}-${id}`} className="sightline"
              x1={observer.x} y1={observer.y} x2={pos[id].x} y2={pos[id].y} />
          ))}

          {/* observer reticle */}
          <g className="observer">
            <circle cx={observer.x} cy={observer.y} r={10} />
            <circle cx={observer.x} cy={observer.y} r={2.4} className="dot" />
            <text x={observer.x} y={observer.y + 24} textAnchor="middle">OBSERVER</text>
          </g>
        </g>
      </svg>

      <div className="dock">
        <div className="eye">Sight a bearing</div>
        <div className="sub">Ask your documentation in plain language. The chart swings to the sources that answer it.</div>
        <div className="field">
          <input value={q} onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') sight() }} autoComplete="off" />
          <button className="sight" onClick={sight} disabled={busy}>
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="2.2">
              <circle cx="12" cy="12" r="7" /><line x1="12" y1="2" x2="12" y2="5" />
              <line x1="12" y1="19" x2="12" y2="22" /><line x1="2" y1="12" x2="5" y2="12" /><line x1="19" y1="12" x2="22" y2="12" />
            </svg>
            {busy ? '…' : 'Sight'}
          </button>
        </div>
      </div>

      <div className="legend">
        <div className="row"><span className="dotk lode" /> lodestar — sighted source</div>
        <div className="row"><span className="dotk norm" /> doc · size = cross-references</div>
        <div className="row"><span className="dotk drift" /> drift — stale source</div>
        <div className="row"><span className="k link" /> cross-reference · <span className="k sim" /> similar</div>
        <div className="row hint">scroll to zoom · drag to pan</div>
      </div>

      <aside className={`report${open ? ' on' : ''}`}>
        <button className="close" onClick={() => { setOpen(false); setCited(new Set()) }}>✕</button>
        <div className="label">Bearing report</div>
        <h2>{res?.grounded ? 'Bearing' : 'No bearing'}</h2>
        <div className="q">{res ? `“${q}”` : ''}</div>
        <div className={`ans${res && !res.grounded ? ' ungrounded' : ''}`}>{res?.answer}</div>
        {res?.citations?.length > 0 && (
          <>
            <div className="divider" />
            <div className="sect" style={{ margin: '0 0 11px' }}>Stars sighted · {res.citations.length}</div>
            {res.citations.map((c, i) => {
              const [repo, path, commit] = c.split(' · ')
              return (
                <div key={i} className="cite">
                  <div className="gl"><span className={`star${i === 0 ? ' lode' : ''}`} /><span className="n">{i + 1}</span></div>
                  <div><div className="nm">{repo}</div><div className="pth">{path}{commit ? ` · ${commit}` : ''}</div></div>
                </div>
              )
            })}
          </>
        )}
      </aside>
    </>
  )
}
