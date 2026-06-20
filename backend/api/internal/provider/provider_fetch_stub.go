//go:build !gitclone

// Default build: non-GitHub FetchDocs is stubbed. Build with -tags gitclone for
// the real shared clone path (LDS-6). GitHub's stub is in github_fetch_stub.go.

package provider

import (
	"context"

	"github.com/yourorg/lodestar/internal/core"
)

func (g *GitLab) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}

func (b *Bitbucket) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}

func (g *Gitea) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}

func (a *AzureDevOps) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}
