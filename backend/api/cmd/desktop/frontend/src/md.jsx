import React from 'react'

// Minimal markdown renderer — headings, fenced code, bullet lists, paragraphs, and
// inline code / bold / links. No dependency; enough for the doc corpus. Not full
// CommonMark (no tables, nested lists, images) — a richer renderer is a follow-up.

function inline(text, kp) {
  const nodes = []
  let rest = text
  let k = 0
  const re = /(`[^`]+`)|(\*\*[^*]+\*\*)|(\[[^\]]+\]\([^)]+\))/
  while (rest.length) {
    const m = re.exec(rest)
    if (!m) {
      nodes.push(rest)
      break
    }
    if (m.index > 0) nodes.push(rest.slice(0, m.index))
    const tok = m[0]
    if (tok.startsWith('`')) {
      nodes.push(<code key={`${kp}-${k++}`} className="md-code">{tok.slice(1, -1)}</code>)
    } else if (tok.startsWith('**')) {
      nodes.push(<strong key={`${kp}-${k++}`}>{tok.slice(2, -2)}</strong>)
    } else {
      const lm = /\[([^\]]+)\]\(([^)]+)\)/.exec(tok)
      // Links are rendered as styled, non-navigating spans (a desktop webview
      // should not follow them); the target is shown on hover.
      nodes.push(<span key={`${kp}-${k++}`} className="md-link" title={lm[2]}>{lm[1]}</span>)
    }
    rest = rest.slice(m.index + tok.length)
  }
  return nodes
}

export default function Markdown({ text }) {
  const lines = (text || '').split('\n')
  const blocks = []
  let i = 0
  let key = 0

  while (i < lines.length) {
    const line = lines[i]

    if (line.trimStart().startsWith('```')) {
      const buf = []
      i++
      while (i < lines.length && !lines[i].trimStart().startsWith('```')) {
        buf.push(lines[i])
        i++
      }
      i++ // closing fence
      blocks.push(<pre key={key++} className="md-pre"><code>{buf.join('\n')}</code></pre>)
      continue
    }

    const h = /^(#{1,4})\s+(.*)$/.exec(line)
    if (h) {
      const Tag = `h${Math.min(h[1].length + 2, 6)}`
      blocks.push(<Tag key={key++} className="md-h">{inline(h[2], `h${key}`)}</Tag>)
      i++
      continue
    }

    if (/^\s*[-*]\s+/.test(line)) {
      const items = []
      while (i < lines.length && /^\s*[-*]\s+/.test(lines[i])) {
        items.push(<li key={items.length}>{inline(lines[i].replace(/^\s*[-*]\s+/, ''), `li${key}-${items.length}`)}</li>)
        i++
      }
      blocks.push(<ul key={key++} className="md-ul">{items}</ul>)
      continue
    }

    if (line.trim() === '') {
      i++
      continue
    }

    const buf = []
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !/^#{1,4}\s/.test(lines[i]) &&
      !lines[i].trimStart().startsWith('```') &&
      !/^\s*[-*]\s+/.test(lines[i])
    ) {
      buf.push(lines[i])
      i++
    }
    blocks.push(<p key={key++} className="md-p">{inline(buf.join(' '), `p${key}`)}</p>)
  }

  return <div className="md">{blocks}</div>
}
