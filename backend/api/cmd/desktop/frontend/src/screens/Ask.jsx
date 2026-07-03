import React, { useState } from 'react'
import { api } from '../bridge.js'

// Stage 1: the query dock + bearing report (faithful ask-v2 components). Stage 2
// adds the interactive star-chart sky behind this, with sighting lines + zoom/pan.
function citeParts(cite) {
  // "github:acme/platform-core · docs/architecture/tokens.md · 3a91f0c"
  const [repo, path, commit] = cite.split(' · ')
  return { repo: repo || cite, path: path || '', commit: commit || '' }
}

export default function Ask() {
  const [q, setQ] = useState('How do we rotate service tokens, and what does the billing client do?')
  const [res, setRes] = useState(null)
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)

  async function sight() {
    const text = q.trim()
    if (!text) return
    setBusy(true)
    try {
      const r = await api.ask(text)
      setRes(r); setOpen(true)
    } catch (e) {
      setRes({ answer: String(e), grounded: false, citations: [] }); setOpen(true)
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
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

      <div className="stagenote">Interactive star-chart sky (sighting lines · cross-reference edges · zoom/pan) — next build.</div>

      <aside className={`report${open ? ' on' : ''}`}>
        <button className="close" onClick={() => setOpen(false)}>✕</button>
        <div className="label">Bearing report</div>
        <h2>{res?.grounded ? 'Bearing' : 'No bearing'}</h2>
        <div className="q">{res ? `“${q}”` : ''}</div>
        <div className={`ans${res && !res.grounded ? ' ungrounded' : ''}`}>{res?.answer}</div>
        {res?.citations?.length > 0 && (
          <>
            <div className="divider" />
            <div className="sect" style={{ margin: '0 0 11px' }}>Stars sighted · {res.citations.length}</div>
            {res.citations.map((c, i) => {
              const p = citeParts(c)
              return (
                <div key={i} className="cite">
                  <div className="gl"><span className={`star${i === 0 ? ' lode' : ''}`} /><span className="n">{i + 1}</span></div>
                  <div>
                    <div className="nm">{p.repo}</div>
                    <div className="pth">{p.path}{p.commit ? ` · ${p.commit}` : ''}</div>
                  </div>
                </div>
              )
            })}
          </>
        )}
      </aside>
    </>
  )
}
