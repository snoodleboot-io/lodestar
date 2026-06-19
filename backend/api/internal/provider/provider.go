// Package provider is the source seam (ADR-002 / LDS-4). Discovery and auth are
// the only per-provider code; content extraction (FetchDocs) is a blobless sparse
// git checkout in real impls. The PROV lane adds GitLab/Bitbucket/Gitea/Azure
// behind this interface and a shared conformance suite (LDS-30). (Frozen contract.)
package provider

import (
	"context"

	"github.com/yourorg/lodestar/internal/core"
)

// Credential carries a secret. NEVER log it. (LDS-5)
type Credential struct {
	Kind   string // "pat" | "app" | "oauth" | "none"
	Secret string
}

type Provider interface {
	Kind() core.ProviderKind
	Authenticate(ctx context.Context, c Credential) error
	ListRepos(ctx context.Context, scope string) ([]core.Repo, error)
	FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error)
}
