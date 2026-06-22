import React, { useEffect, useState } from 'react'
import { api } from '../bridge.js'
import Markdown from '../md.jsx'

export default function Portal() {
  const [repos, setRepos] = useState([])
  const [sel, setSel] = useState(null) // { repo, path }
  const [doc, setDoc] = useState(null)
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.catalog()
      .then((c) => {
        const rs = c.repos || []
        setRepos(rs)
        const first = rs.find((r) => r.paths?.length)
        if (first) open(first.slug, first.paths[0])
      })
      .catch((e) => setErr(String(e)))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  async function open(repo, path) {
    setSel({ repo, path })
    setDoc(null)
    try {
      setDoc(await api.doc(repo, path))
    } catch (e) {
      setErr(String(e))
    }
  }

  if (err) return <p className="err">{err}</p>

  return (
    <div className="portal">
      <aside className="tree">
        {repos.map((r) => (
          <div key={r.slug} className="treerepo">
            <div className="treerepo-h">
              {r.name} <span className={`vis ${r.visibility}`}>{r.visibility}</span>
            </div>
            {(r.paths || []).map((p) => (
              <button
                key={p}
                type="button"
                className={`treedoc ${sel?.repo === r.slug && sel?.path === p ? 'on' : ''}`}
                onClick={() => open(r.slug, p)}
              >
                {p}
              </button>
            ))}
          </div>
        ))}
      </aside>

      <article className="docpane">
        {sel && <div className="docpath">{sel.repo} · {sel.path}</div>}
        {!doc && <p className="muted">Select a document…</p>}
        {doc && doc.sections.map((s, i) => (
          <div key={i} className="docsection">
            {s.heading?.length > 0 && <div className="breadcrumb">{s.heading.join(' › ')}</div>}
            <Markdown text={s.content} />
          </div>
        ))}
      </article>
    </div>
  )
}
