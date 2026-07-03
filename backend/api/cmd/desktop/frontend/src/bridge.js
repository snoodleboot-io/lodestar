// Thin wrapper over the Wails-bound Go methods (window.go.main.App.*). Each bound
// method returns a JSON string; we parse it. Throws a clear error when run outside
// the Wails shell (e.g. `vite dev` in a browser), so screens can surface it.

async function call(method, ...args) {
  const fn = window?.go?.main?.App?.[method]
  if (!fn) {
    throw new Error(`bridge unavailable: App.${method} — run inside the desktop shell`)
  }
  return JSON.parse(await fn(...args))
}

export const hasBridge = () => Boolean(window?.go?.main?.App)

export const api = {
  ask: (q) => call('Ask', q),
  catalog: () => call('Catalog'),
  doc: (repo, path) => call('Doc', repo, path),
  status: () => call('Status'),
  health: () => call('Health'),
  chart: () => call('Chart'),
}
