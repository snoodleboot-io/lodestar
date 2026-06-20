import React, { useState } from 'react'

const SAMPLES = [
  'how do we rotate service tokens',
  'what does the billing client do',
  'force an early token rotation',
]

// ask calls the Wails-bound Go method (window.go.main.App.Ask) in the desktop
// shell, and degrades to a clear message in a plain browser (vite dev) where the
// bridge is absent.
async function ask(question) {
  const bridge = window?.go?.main?.App?.Ask
  if (!bridge) {
    return { answer: 'Desktop bridge unavailable (running outside Wails).', grounded: false, citations: [] }
  }
  return JSON.parse(await bridge(question))
}

export default function App() {
  const [q, setQ] = useState('')
  const [res, setRes] = useState(null)
  const [busy, setBusy] = useState(false)

  async function onAsk(question) {
    const text = (question ?? q).trim()
    if (!text) return
    setQ(text)
    setBusy(true)
    try {
      setRes(await ask(text))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="root">
      <header className="top">
        <span className="sigil" aria-hidden><i /></span>
        <span className="wm">Lode<em>star</em></span>
      </header>

      <section className="hero">
        <div className="eye">Sight a bearing</div>
        <h1>Ask the federated docs</h1>
        <p className="sub">Grounded answers with provenance — across every connected source.</p>
      </section>

      <form className="form" onSubmit={(e) => { e.preventDefault(); onAsk() }}>
        <input
          className="input"
          value={q}
          placeholder="Ask a question…"
          onChange={(e) => setQ(e.target.value)}
        />
        <button className="btn" disabled={busy}>{busy ? '…' : 'Ask'}</button>
      </form>

      <div className="chips">
        {SAMPLES.map((s) => (
          <button key={s} type="button" className="chip" onClick={() => onAsk(s)}>{s}</button>
        ))}
      </div>

      {res && (
        <article className={`answer ${res.grounded ? '' : 'ungrounded'}`}>
          <p className="atext">{res.answer}</p>
          {res.citations?.length > 0 && (
            <ol className="cites">
              {res.citations.map((c, i) => <li key={i}>{c}</li>)}
            </ol>
          )}
        </article>
      )}
    </div>
  )
}
