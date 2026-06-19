// Package acl turns an authenticated identity into a storage.Filter (ADR-0014 /
// LDS-38). Authorise by repo; fail closed. The resolver that populates a
// Principal from provider membership is a later ticket; this is the enforcement
// boundary the web app and the MCP server both build their Filter from.
package acl

import (
	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/storage"
)

// Principal is a resolved identity. AllowRepos is the complete set of repo slugs
// it may read (resolved from the provider's own permissions).
type Principal struct {
	ID         string
	AllowRepos []string
}

// Anonymous sees public chunks only.
func Anonymous() Principal { return Principal{ID: "anonymous"} }

// Filter is the single source of truth for what this principal may retrieve.
// Fail closed: with no resolved repos, restrict to public visibility only.
func (p Principal) Filter() storage.Filter {
	if len(p.AllowRepos) > 0 {
		return storage.Filter{Repos: p.AllowRepos}
	}
	return storage.Filter{Visibilities: []core.Visibility{core.Public}}
}
