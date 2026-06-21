import React, { useEffect, useState } from 'react'
import { api } from '../bridge.js'

export default function Sources() {
  const [repos, setRepos] = useState([])
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.catalog().then((c) => setRepos(c.repos || [])).catch((e) => setErr(String(e)))
  }, [])

  if (err) return <p className="err">{err}</p>

  const byProvider = {}
  repos.forEach((r) => { (byProvider[r.provider] ||= []).push(r) })

  return (
    <div className="sources">
      <h2 className="screen-h">Connected sources</h2>
      <p className="screen-sub">Repositories charted into the index, scoped to your grants.</p>
      {Object.entries(byProvider).map(([prov, list]) => (
        <div key={prov} className="provgroup">
          <div className="provname">{prov} <span className="provcount">{list.length}</span></div>
          <div className="repogrid">
            {list.map((r) => (
              <div key={r.slug} className="repocard">
                <div className="repocard-name">{r.owner}/{r.name}</div>
                <div className="repocard-meta">
                  <span className={`badge ${r.visibility}`}>{r.visibility}</span>
                  <span className="docs">{r.docs} docs</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      ))}
      {repos.length === 0 && <p className="muted">No sources visible to this principal.</p>}
    </div>
  )
}
