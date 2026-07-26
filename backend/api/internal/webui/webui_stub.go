//go:build !webui

// Default build: no embedded UI (keeps CI's frontend-free build green). Build with
// -tags webui to embed the star-chart frontend; `lodestar serve` then serves it.
package webui

import "net/http"

// Embedded reports whether the UI is compiled into this binary.
const Embedded = false

// Handler is nil when the UI is not embedded; serve mounts the API only.
func Handler() http.Handler { return nil }
