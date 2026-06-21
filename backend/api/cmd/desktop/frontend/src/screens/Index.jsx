import React, { useEffect, useState } from 'react'
import { api } from '../bridge.js'

function Stat({ n, label }) {
  return (
    <div className="stat">
      <div className="statn">{n}</div>
      <div className="statl">{label}</div>
    </div>
  )
}

export default function IndexStatus() {
  const [s, setS] = useState(null)
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.status().then(setS).catch((e) => setErr(String(e)))
  }, [])

  if (err) return <p className="err">{err}</p>
  if (!s) return <p className="muted">Loading…</p>

  const quarantined = s.quarantined || []

  return (
    <div className="index">
      <h2 className="screen-h">Index &amp; sync status</h2>
      <p className="screen-sub">What the last ingest charted, and what the secret scan held back.</p>

      <div className="stats">
        <Stat n={s.repos} label="repos" />
        <Stat n={s.docs} label="docs" />
        <Stat n={s.chunks} label="chunks" />
        <Stat n={quarantined.length} label="quarantined" />
      </div>

      {quarantined.length > 0 && (
        <div className="quar">
          <div className="quar-h">Quarantined by secret scan</div>
          {quarantined.map((q, i) => (
            <div key={i} className="quarrow">
              <span className="quarrepo">{q.repo}</span>
              <span className="quarpath">{q.path}</span>
              <span className="quarrule">{q.rule}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
