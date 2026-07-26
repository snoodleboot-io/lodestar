//go:build webui

// Package webui embeds the built star-chart frontend so a single binary serves the
// UI (ADR-001). Behind the `webui` build tag: the default build stays UI-free (CI
// needs no frontend build), and the tagged build embeds dist/. Populate the embed
// dir with the frontend build before compiling — `make serve-web` / `dev.sh web` do
// this by building the React app and copying its dist/ into internal/webui/dist.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// Embedded reports whether the UI is compiled into this binary.
const Embedded = true

// Handler serves the embedded SPA: static assets by path, with a fallback to
// index.html for client-side routes.
func Handler() http.Handler {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(sub, p); err != nil {
			r.URL.Path = "/" // unknown path -> SPA index
		}
		files.ServeHTTP(w, r)
	})
}
