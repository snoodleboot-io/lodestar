import React, { useEffect, useState } from 'react'
import { api } from '../bridge.js'

// freshness -> star class + health-bar width/colour (LDS-19 brightness encoding).
function look(freshness, ageDays) {
  if (freshness === 'fresh') return { star: 'lode', width: 100, drift: false }
  if (freshness === 'aging') return { star: '', width: Math.max(40, 100 - ageDays * 2), drift: false }
  return { star: 'drift', width: Math.max(12, 100 - ageDays), drift: true }
}

function when(freshness, ageDays) {
  if (freshness === 'stale') return `${ageDays}d behind · drift`
  if (ageDays <= 0) return 'today'
  return `${ageDays}d ago`
}

export default function IndexStatus() {
  const [h, setH] = useState(null)
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.health().then(setH).catch((e) => setErr(String(e)))
  }, [])

  if (err) return <div className="wrap"><p className="err">{err}</p></div>
  if (!h) return <div className="wrap"><p className="muted">Reading sky health…</p></div>

  const quarantined = h.quarantined || []

  return (
    <div className="wrap">
      <div className="eyebrow">Operations</div>
      <h1 className="title">Sky health</h1>
      <p className="lede">The state of the chart at a glance. Freshness is brightness, drift is dimming,
        and a quarantined secret is an occluded star — flagged, never indexed.</p>

      <div className="kpis">
        <div className="panel kpi"><div className="n">{h.stars}</div><div className="l">stars charted</div></div>
        <div className="panel kpi"><div className="n">{h.constellations}</div><div className="l">constellations · {h.providers} providers</div></div>
        <div className="panel kpi"><div className="n">{h.freshPct}%</div><div className="l">fresh ≤ 7d</div></div>
        <div className="panel kpi"><div className="n">{quarantined.length}</div><div className="l">occluded (quarantined)</div></div>
      </div>

      <div className="sect">Constellations</div>
      <div className="panel skypanel">
        {(h.health || []).map((row) => {
          const lk = look(row.freshness, row.ageDays)
          return (
            <div key={row.name} className="health">
              <div className="glyph"><span className={`star tw ${lk.star}`} style={{ '--s': '8px' }} /></div>
              <div className="n">{row.name}</div>
              <div className="commit">{row.commit || '—'}</div>
              <div className="hbar"><i style={{ width: `${lk.width}%`, background: lk.drift ? 'var(--drift)' : 'var(--gold)' }} /></div>
              <div className="when" style={lk.drift ? { color: 'var(--drift)' } : undefined}>{when(row.freshness, row.ageDays)}</div>
            </div>
          )
        })}
      </div>

      {quarantined.length > 0 && (
        <div className="panel quar">
          <div className="h">Occluded · excluded from the chart</div>
          {quarantined.map((q, i) => (
            <div key={i} className="row">
              <span className="star occ" style={{ '--s': '8px' }} /> {q.repo} {q.path} — {q.rule}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
