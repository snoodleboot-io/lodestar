import React, { useEffect, useState } from 'react'
import { api } from '../bridge.js'
import Markdown from '../md.jsx'

function ago(unix) {
  if (!unix) return '—'
  const secs = Math.max(0, Math.floor(Date.now() / 1000) - unix)
  const d = Math.floor(secs / 86400)
  if (d > 0) return `${d}d ago`
  const h = Math.floor(secs / 3600)
  if (h > 0) return `${h}h ago`
  return `${Math.floor(secs / 60)}m ago`
}

// base filename without extension, title-cased, as a doc's star name.
function docTitle(path) {
  const base = path.split('/').pop().replace(/\.mdx?$/, '')
  return base.replace(/[-_]/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

export default function Portal() {
  const [repos, setRepos] = useState([])
  const [sel, setSel] = useState(null) // { repo, path }
  const [doc, setDoc] = useState(null)
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.catalog().then((c) => {
      const rs = c.repos || []
      setRepos(rs)
      const first = rs.find((r) => r.paths?.length)
      if (first) open(first.slug, first.paths[0])
    }).catch((e) => setErr(String(e)))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  async function open(repo, path) {
    setSel({ repo, path }); setDoc(null)
    try { setDoc(await api.doc(repo, path)) } catch (e) { setErr(String(e)) }
  }

  if (err) return <div className="wrap"><p className="err">{err}</p></div>

  // group repos by "provider · owner" for the navi headers
  const groups = {}
  repos.forEach((r) => { (groups[`${r.provider} · ${r.owner}`] ||= []).push(r) })

  const headings = (doc?.sections || []).map((s) => s.heading?.[s.heading.length - 1]).filter(Boolean)

  return (
    <div className="wrap">
      <div className="eyebrow">Constellation · {sel?.repo?.split('/').pop() || ''}</div>
      <h1 className="title">Fly into a constellation</h1>
      <p className="lede">Reading a doc is approaching one star up close. The whole corpus stays navigable
        around it; provenance and cross-references travel with the page.</p>

      <div className="pgrid">
        <div className="panel navi">
          {Object.entries(groups).map(([grp, list]) => (
            <div key={grp}>
              <div className="grp">{grp}</div>
              {list.map((r) => (
                <div key={r.slug}>
                  <button className={sel?.repo === r.slug ? 'on' : ''} onClick={() => r.paths?.[0] && open(r.slug, r.paths[0])}>
                    <span className="star lode" style={{ '--s': '7px' }} /> {r.name}
                  </button>
                  {sel?.repo === r.slug && (r.paths || []).map((p) => (
                    <button key={p} style={{ paddingLeft: 26 }} className={sel?.path === p ? 'on' : ''} onClick={() => open(r.slug, p)}>
                      <span className={`star${sel?.path === p ? ' lode' : ''}`} style={{ '--s': '5px' }} /> {docTitle(p)}
                    </button>
                  ))}
                </div>
              ))}
            </div>
          ))}
        </div>

        <div className="panel plate">
          {sel && <div className="crumb">{sel.repo} / {sel.path}</div>}
          {!doc && <p className="muted">Select a document…</p>}
          {doc && (
            <>
              <h2>{docTitle(sel.path)}</h2>
              {doc.sections.map((s, i) => <Markdown key={i} text={s.content} />)}
            </>
          )}
        </div>

        <div className="panel aside">
          <div className="h">On this page</div>
          {headings.length === 0 && <div className="muted" style={{ padding: '4px 0' }}>—</div>}
          {headings.map((hd, i) => <div key={i} style={{ color: 'var(--astral-dim)', fontSize: 13, padding: '3px 0' }}>{hd}</div>)}
          {doc && (
            <div className="prov">
              repo · {sel.repo}<br />
              path · {sel.path}<br />
              commit · {doc.commit || '—'}<br />
              updated · {ago(doc.updated)}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
