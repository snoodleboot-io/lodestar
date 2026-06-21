import React, { useState } from 'react'
import Chart from './screens/Chart.jsx'
import Ask from './screens/Ask.jsx'
import Portal from './screens/Portal.jsx'
import Sources from './screens/Sources.jsx'
import IndexStatus from './screens/Index.jsx'

const TABS = [
  ['chart', 'Star Chart', Chart],
  ['ask', 'Ask', Ask],
  ['portal', 'Portal', Portal],
  ['sources', 'Sources', Sources],
  ['index', 'Index', IndexStatus],
]

export default function App() {
  const [tab, setTab] = useState('chart')
  const Active = TABS.find(([id]) => id === tab)[2]
  return (
    <div className="root">
      <header className="top">
        <span className="sigil" aria-hidden><i /></span>
        <span className="wm">Lode<em>star</em></span>
        <nav className="nav">
          {TABS.map(([id, label]) => (
            <button
              key={id}
              type="button"
              className={`navtab ${tab === id ? 'on' : ''}`}
              onClick={() => setTab(id)}
            >
              {label}
            </button>
          ))}
        </nav>
      </header>
      <main className="screen">
        <Active />
      </main>
    </div>
  )
}
