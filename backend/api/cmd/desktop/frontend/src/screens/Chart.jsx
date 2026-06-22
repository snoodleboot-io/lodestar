import React, { useEffect, useMemo, useState } from 'react'
import { api } from '../bridge.js'
import Markdown from '../md.jsx'

// Deterministic hash + RNG so star positions are stable across renders.
function hash(str) {
  let h = 2166136261
  for (let i = 0; i < str.length; i++) {
    h ^= str.charCodeAt(i)
    h = Math.imul(h, 16777619)
  }
  return h >>> 0
}
function rand01(seed) {
  let t = (seed + 0x6d2b79f5) | 0
  t = Math.imul(t ^ (t >>> 15), t | 1)
  t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296
}

const W = 1000
const H = 620

// brightness encoding: freshness -> star radius / fill / halo (LDS-19).
const LOOK = {
  fresh: { r: 5.5, fill: 'var(--gold-soft)', halo: 14, op: 1 },
  aging: { r: 4.5, fill: 'var(--astral)', halo: 9, op: 0.9 },
  stale: { r: 4, fill: 'var(--haze)', halo: 0, op: 0.75 },
}

// Fixed decorative backdrop (not data) — the field the constellations sit in.
function backdrop() {
  const dots = []
  for (let i = 0; i < 90; i++) {
    const s = hash('bg' + i)
    dots.push(
      <circle key={i} cx={rand01(s) * W} cy={rand01(s >> 2) * H}
        r={rand01(s >> 5) * 1.1 + 0.2} fill="#cdd7f5" opacity={rand01(s >> 9) * 0.5 + 0.15} />,
    )
  }
  return dots
}

function useLayout(constellations) {
  return useMemo(() => {
    const n = constellations.length || 1
    const cols = Math.ceil(Math.sqrt(n))
    const cellW = W / cols
    const cellH = H / Math.ceil(n / cols)
    return constellations.map((c, ci) => {
      const cx = (ci % cols) * cellW + cellW / 2
      const cy = Math.floor(ci / cols) * cellH + cellH / 2
      const R = Math.min(cellW, cellH) * 0.27
      const k = c.stars.length
      const stars = c.stars.map((s, si) => {
        const seed = hash(c.slug + '/' + s.path)
        const ang = (si / Math.max(k, 1)) * Math.PI * 2 + (rand01(seed) - 0.5) * 0.7
        const rad = k === 1 ? 0 : R * (0.5 + rand01(seed >> 3) * 0.6)
        return { ...s, x: cx + Math.cos(ang) * rad, y: cy + Math.sin(ang) * rad }
      })
      return { ...c, cx, cy, stars }
    })
  }, [constellations])
}

export default function Chart() {
  const [data, setData] = useState(null)
  const [err, setErr] = useState(null)
  const [open, setOpen] = useState(null) // { repo, path, occluded, rule, doc }

  useEffect(() => {
    api.chart().then(setData).catch((e) => setErr(String(e)))
  }, [])

  const layout = useLayout(data?.constellations || [])

  async function onStar(slug, s) {
    if (s.quarantined) {
      setOpen({ repo: slug, path: s.path, occluded: true, rule: s.rule })
      return
    }
    setOpen({ repo: slug, path: s.path, doc: null })
    try {
      const doc = await api.doc(slug, s.path)
      setOpen({ repo: slug, path: s.path, doc })
    } catch (e) {
      setOpen({ repo: slug, path: s.path, error: String(e) })
    }
  }

  if (err) return <p className="err">{err}</p>
  if (!data) return <p className="muted">Charting…</p>

  return (
    <div className="chart">
      <div className="chart-readout">
        FIELD OF VIEW&nbsp;&nbsp;
        <b>{data.constellations.length} constellations · {data.stars} stars · {data.providers} providers</b>
      </div>

      <svg className="chart-svg" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMidYMid meet">
        <g className="bg">{backdrop()}</g>

        {layout.map((c) => (
          <g key={c.slug}>
            {/* constellation lines — link the stars into a figure */}
            {c.stars.length > 1 && (
              <polyline
                className="constline"
                points={c.stars.map((s) => `${s.x},${s.y}`).join(' ')}
              />
            )}
            {/* stars */}
            {c.stars.map((s) => {
              const look = LOOK[s.freshness] || LOOK.stale
              const active = open && open.repo === c.slug && open.path === s.path
              return (
                <g key={s.path} className="starg" onClick={() => onStar(c.slug, s)} style={{ cursor: 'pointer' }}>
                  <title>{s.path} · {s.quarantined ? `occluded (${s.rule})` : s.freshness}</title>
                  {s.quarantined ? (
                    <circle cx={s.x} cy={s.y} r={5} className="star-occluded" />
                  ) : (
                    <>
                      {look.halo > 0 && <circle cx={s.x} cy={s.y} r={look.halo} fill={look.fill} opacity={0.22} />}
                      <circle cx={s.x} cy={s.y} r={look.r} fill={look.fill} opacity={look.op} />
                    </>
                  )}
                  {active && <circle cx={s.x} cy={s.y} r={look.r + 5} className="star-sel" />}
                </g>
              )
            })}
            {/* constellation label */}
            <text className="conlabel" x={c.cx} y={c.cy - Math.min(W, H) * 0.04} textAnchor="middle">
              {c.name}
            </text>
          </g>
        ))}
      </svg>

      <div className="legend">
        <span><i className="lg fresh" /> fresh</span>
        <span><i className="lg aging" /> aging</span>
        <span><i className="lg stale" /> stale</span>
        <span><i className="lg occ" /> occluded · held by secret scan</span>
      </div>

      {open && (
        <aside className="starpanel">
          <button type="button" className="starpanel-x" onClick={() => setOpen(null)}>×</button>
          <div className="docpath">{open.repo} · {open.path}</div>
          {open.occluded && (
            <p className="occnote">Occluded — held back by the secret scan ({open.rule}). Never indexed, so there is nothing to read.</p>
          )}
          {open.error && <p className="err">{open.error}</p>}
          {!open.occluded && !open.error && !open.doc && <p className="muted">Opening…</p>}
          {open.doc && open.doc.sections.map((s, i) => (
            <div key={i} className="docsection">
              {s.heading?.length > 0 && <div className="breadcrumb">{s.heading.join(' › ')}</div>}
              <Markdown text={s.content} />
            </div>
          ))}
        </aside>
      )}
    </div>
  )
}
