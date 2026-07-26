// Dual-target bridge (LDS-55). In the Wails desktop shell the UI calls the bound Go
// methods (window.go.main.App.*); in a browser served by `lodestar serve` it falls
// back to the matching /api/* HTTP endpoints. Both return the same JSON shape.

async function httpGet(url) {
  const r = await fetch(url)
  if (!r.ok) throw new Error(`${url}: ${r.status}`)
  return r.json()
}
async function httpPost(url, body) {
  const r = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!r.ok) throw new Error(`${url}: ${r.status}`)
  return r.json()
}

// call the Wails binding if present, else the HTTP fallback.
async function call(method, httpFn, ...args) {
  const fn = globalThis.go?.main?.App?.[method]
  if (fn) return JSON.parse(await fn(...args))
  return httpFn(...args)
}

export const hasBridge = () => Boolean(globalThis.go?.main?.App)

export const api = {
  ask: (q) => call('Ask', () => httpPost('/api/ask', { q }), q),
  catalog: () => call('Catalog', () => httpGet('/api/catalog')),
  doc: (repo, path) =>
    call('Doc', () => httpGet(`/api/doc?repo=${encodeURIComponent(repo)}&path=${encodeURIComponent(path)}`), repo, path),
  status: () => call('Status', () => httpGet('/api/status')),
  health: () => call('Health', () => httpGet('/api/health')),
  sky: () => call('Sky', () => httpGet('/api/sky')),
}
