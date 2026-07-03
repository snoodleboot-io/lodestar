import React, { useEffect, useState } from 'react'
import { api } from './bridge.js'
import Starfield from './Starfield.jsx'
import Ask from './screens/Ask.jsx'
import Portal from './screens/Portal.jsx'
import Sources from './screens/Sources.jsx'
import IndexStatus from './screens/Index.jsx'

// Nav order matches the mockups: Sources · Portal · Ask · Index. Ask is the
// interactive star chart and the default landing.
const TABS = [
  ['sources', 'Sources', Sources],
  ['portal', 'Portal', Portal],
  ['ask', 'Ask', Ask],
  ['index', 'Index', IndexStatus],
]

export default function App() {
  const [tab, setTab] = useState('ask')
  const [fov, setFov] = useState(null)
  const Active = TABS.find(([id]) => id === tab)[2]

  // "FIELD OF VIEW" readout — real counts from the index.
  useEffect(() => {
    api.catalog().then((c) => {
      const repos = c.repos || []
      const stars = repos.reduce((n, r) => n + (r.paths?.length || 0), 0)
      const providers = new Set(repos.map((r) => r.provider)).size
      setFov({ constellations: repos.length, stars, providers })
    }).catch(() => {})
  }, [])

  // The decorative starfield is the background for every screen in stage 1; stage 2
  // replaces it on Ask with the interactive sky.
  return (
    <>
      <Starfield />
      <div className="topbar">
        <div className="mark"><span className="sigil"><i /></span><span className="wordmark">Lode<em>star</em></span></div>
        <nav className="nav">
          {TABS.map(([id, label]) => (
            <button key={id} className={tab === id ? 'on' : ''} onClick={() => setTab(id)}>{label}</button>
          ))}
        </nav>
        <div className="spacer" />
        {fov && (
          <div className="readout">FIELD OF VIEW&nbsp;&nbsp;
            <b>{fov.constellations} constellations · {fov.stars} stars · {fov.providers} providers</b>
          </div>
        )}
      </div>
      <Active />
    </>
  )
}
