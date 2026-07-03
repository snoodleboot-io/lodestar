import React, { useEffect, useState } from 'react'
import { api } from '../bridge.js'

const OBSERVATORIES = [
  ['github', 'GitHub'],
  ['gitlab', 'GitLab'],
  ['bitbucket', 'Bitbucket'],
  ['gitea', 'Gitea'],
  ['azure', 'Azure DevOps'],
]

// A few fixed dots so each observatory card carries a small cluster glyph.
const CLUSTER = [[6, 8], [20, 4], [28, 18], [14, 24]]

export default function Sources() {
  const [repos, setRepos] = useState([])
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.catalog().then((c) => setRepos(c.repos || [])).catch((e) => setErr(String(e)))
  }, [])

  if (err) return <div className="wrap"><p className="err">{err}</p></div>

  const present = new Set(repos.map((r) => r.provider))

  return (
    <div className="wrap">
      <div className="eyebrow">Step 01 · Charting</div>
      <h1 className="title">Chart new constellations</h1>
      <p className="lede">Point an observatory at a provider, then choose the repositories to chart.
        Each one becomes a constellation in your sky — Lodestar pulls only the documentation.</p>

      <div className="sect">Observatories</div>
      <div className="obs">
        {OBSERVATORIES.map(([id, name]) => {
          const on = present.has(id)
          return (
            <div key={id} className={`panel obscard${on ? ' on' : ''}`}>
              <div className="cluster">
                {CLUSTER.map(([l, t], i) => <span key={i} className="s" style={{ left: l, top: t }} />)}
              </div>
              <div className="nm">{name}</div>
              <div className={`st${on ? '' : ' off'}`}>{on ? '● charting' : '+ connect'}</div>
            </div>
          )
        })}
      </div>

      <div className="catbar">
        <div className="mono" style={{ fontSize: 12, color: 'var(--haze)' }}>
          {repos.length} constellations charted
        </div>
        <button className="btn">Chart selected →</button>
      </div>

      {repos.map((r) => (
        <div key={r.slug} className="panel repo">
          <div className="glyph">
            <span className={`star tw${r.visibility === 'private' ? '' : ' lode'}`}
              style={{ '--s': '8px', position: 'absolute', left: 11, top: 11 }} />
          </div>
          <div className="meta">
            <div className="n">{r.owner}/{r.name}</div>
            <div className="p">{(r.paths || []).join(' · ') || '—'}</div>
          </div>
          <div className="mag">{r.docs} {r.docs === 1 ? 'star' : 'stars'}</div>
          <span className={`chip ${r.visibility === 'private' ? 'dim' : 'gold'}`}>charted</span>
        </div>
      ))}
      {repos.length === 0 && <p className="muted">No sources visible to this principal.</p>}
    </div>
  )
}
