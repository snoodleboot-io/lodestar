import React, { useState } from 'react'
import { api } from '../bridge.js'

const SAMPLES = [
  'how do we rotate service tokens',
  'what does the billing client do',
  'force an early token rotation',
]

export default function Ask() {
  const [q, setQ] = useState('')
  const [res, setRes] = useState(null)
  const [busy, setBusy] = useState(false)

  async function onAsk(question) {
    const text = (question ?? q).trim()
    if (!text) return
    setQ(text)
    setBusy(true)
    try {
      setRes(await api.ask(text))
    } catch (e) {
      setRes({ answer: String(e), grounded: false, citations: [] })
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="ask">
      <div className="hero">
        <div className="eye">Sight a bearing</div>
        <h1>Ask the federated docs</h1>
        <p className="sub">Grounded answers with provenance — across every connected source.</p>
      </div>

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
    </section>
  )
}
