#!/usr/bin/env bash
#
# Local launcher for Lodestar.
#
#   scripts/dev.sh [desktop|serve|demo|eval|mcp|build]
#
#   desktop  (default)  build the React UI + the Wails app and run it
#   web                 build the UI, embed it, serve UI + API on :8080 (browser)
#   serve               run the HTTP backend (API only) on :8080
#   demo                run the offline end-to-end demo
#   eval                run the retrieval eval harness
#   mcp                 run the MCP stdio server (JSON-RPC on stdin/stdout)
#   build               build everything, run nothing
#
# Env passthrough: LODESTAR_RUNTIME_URL / LODESTAR_MODEL select a real model
# runtime (otherwise an offline stub is used).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
API="$ROOT/backend/api"
DESKTOP_BIN="$API/lodestar-desktop"
export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"

log() { printf '\033[36m▸ %s\033[0m\n' "$*"; }
die() { printf '\033[31m✗ %s\033[0m\n' "$*" >&2; exit 1; }

# Load nvm's node if npm isn't already on PATH (non-interactive shells miss it).
ensure_node() {
  command -v npm >/dev/null 2>&1 && return
  # shellcheck disable=SC1090
  [ -s "$HOME/.nvm/nvm.sh" ] && . "$HOME/.nvm/nvm.sh"
  command -v npm >/dev/null 2>&1 || die "npm not found (install Node, or load nvm)"
}

build_frontend() {
  ensure_node
  log "building frontend → cmd/desktop/frontend/dist"
  ( cd "$API/cmd/desktop/frontend"
    [ -d node_modules ] || npm install
    npm run build >/dev/null )
}

build_desktop() {
  command -v go >/dev/null 2>&1 || die "go not found on PATH"
  pkg-config --exists webkit2gtk-4.1 2>/dev/null \
    || die "libwebkit2gtk-4.1-dev missing — sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev"
  build_frontend
  log "building desktop binary (tags: desktop production wails webkit2_41)"
  ( cd "$API" && CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" \
      -tags "desktop production wails webkit2_41" -o "$DESKTOP_BIN" ./cmd/desktop )
}

# Run a GTK app outside any snap confinement: a snap-provided shell (e.g. the
# VS Code snap terminal) injects GTK/glibc paths that crash the webview. We scrub
# the environment to system defaults, keeping only display + LODESTAR_* vars.
run_clean() {
  local bin="$1"; shift
  local keep=(HOME="$HOME" PATH=/usr/bin:/bin
    DISPLAY="${DISPLAY:-}" WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-}"
    XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-}" XAUTHORITY="${XAUTHORITY:-}"
    DBUS_SESSION_BUS_ADDRESS="${DBUS_SESSION_BUS_ADDRESS:-}")
  while IFS= read -r kv; do keep+=("$kv"); done < <(env | grep '^LODESTAR_' || true)
  if env | grep -q '^SNAP'; then
    log "snap-confined shell detected — launching with a scrubbed environment"
  fi
  exec env -i "${keep[@]}" "$bin" "$@"
}

cmd="${1:-desktop}"
case "$cmd" in
  desktop)
    build_desktop
    log "launching Lodestar desktop"
    run_clean "$DESKTOP_BIN"
    ;;
  serve)
    log "HTTP backend on http://localhost:8080  (API only; use 'web' for the UI)"
    exec go -C "$API" run ./cmd/lodestar serve
    ;;
  web)
    # Same UI as the desktop app, in the browser: build the frontend, embed it, and
    # serve it + the /api endpoints from one binary (LDS-55).
    build_frontend
    log "embedding UI → internal/webui/dist"
    rm -rf "$API/internal/webui/dist"
    cp -r "$API/cmd/desktop/frontend/dist" "$API/internal/webui/dist"
    log "building serve binary (-tags webui)"
    ( cd "$API" && go build -tags webui -o lodestar-web ./cmd/lodestar )
    log "http://localhost:8080  —  star-chart UI + API"
    exec "$API/lodestar-web" serve
    ;;
  demo) exec go -C "$API" run ./cmd/lodestar demo ;;
  eval) exec go -C "$API" run ./cmd/lodestar eval ;;
  mcp)  exec go -C "$API" run ./cmd/lodestar mcp-serve ;;
  build)
    build_desktop
    ( cd "$API" && go build ./... )
    log "built: $DESKTOP_BIN  (+ default packages)"
    ;;
  *) die "unknown command: $cmd  (desktop|web|serve|demo|eval|mcp|build)" ;;
esac
