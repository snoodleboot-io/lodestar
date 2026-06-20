//go:build gitclone

// GitHub content extraction (LDS-6) over the shared clone path. A GitHub App /
// PAT token authenticates as the x-access-token Basic user.

package provider

import (
	"context"

	"github.com/yourorg/lodestar/internal/core"
)

func (g *GitHub) FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error) {
	url := "https://github.com/" + repo.Owner + "/" + repo.Name + ".git"
	return cloneMarkdownDocs(ctx, url, tokenAuth("x-access-token", g.cred.Secret), repo)
}
