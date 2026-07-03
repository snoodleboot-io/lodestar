import React, { useEffect, useRef } from 'react'

// Decorative twinkling starfield background — ported verbatim from the mockups
// (150 seeded dots). Purely cosmetic; the data lives on each screen.
export default function Starfield() {
  const ref = useRef(null)
  useEffect(() => {
    const sf = ref.current
    if (!sf) return
    const NS = 'http://www.w3.org/2000/svg'
    const W = window.innerWidth
    const H = window.innerHeight
    sf.setAttribute('viewBox', `0 0 ${W} ${H}`)
    sf.replaceChildren()
    let seed = 20260618
    const rnd = () => { seed = (seed * 1664525 + 1013904223) >>> 0; return seed / 4294967296 }
    const reduce = matchMedia('(prefers-reduced-motion:reduce)').matches
    for (let i = 0; i < 150; i++) {
      const c = document.createElementNS(NS, 'circle')
      c.setAttribute('cx', rnd() * W)
      c.setAttribute('cy', rnd() * H)
      c.setAttribute('r', rnd() * 1.3 + 0.2)
      c.setAttribute('fill', '#cdd7f5')
      c.setAttribute('opacity', rnd() * 0.6 + 0.2)
      if (!reduce && rnd() > 0.6) c.style.animation = `tw ${3 + rnd() * 4}s ease-in-out infinite alternate`
      sf.appendChild(c)
    }
  }, [])
  return <svg id="starfield" ref={ref} preserveAspectRatio="xMidYMid slice" aria-hidden="true" />
}
