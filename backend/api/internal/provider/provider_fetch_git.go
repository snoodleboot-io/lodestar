//go:build gitclone

// Content extraction for the non-GitHub providers (LDS-6). Discovery and auth
// live in each provider's untagged file; only content extraction is build-tagged.
// Clone URLs and auth usernames follow each host's documented HTTPS-token scheme.
// STATUS: INTERMEDIATE — import-complete; not runtime-verified in the dev sandbox
// (needs a real repo + read-only token per provider).

package provider

import (
	"context"
	"strings"

	"github.com/yourorg/lodestar/internal/core"
)

// GitLab: https://<host>/<group/full/path>/<repo>.git; token as the "oauth2" user.
func (g *GitLab) FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error) {
	url := strings.TrimSuffix(g.base(), "/") + "/" + repo.Owner + "/" + repo.Name + ".git"
	return cloneMarkdownDocs(ctx, url, tokenAuth("oauth2", g.cred.Secret), repo)
}

// Bitbucket: clone host is bitbucket.org (base() is the API host); token as the
// "x-token-auth" user (Bitbucket access-token convention).
func (b *Bitbucket) FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error) {
	url := bitbucketCloneHost(b.base()) + "/" + repo.Owner + "/" + repo.Name + ".git"
	return cloneMarkdownDocs(ctx, url, tokenAuth("x-token-auth", b.cred.Secret), repo)
}

// Gitea: https://<host>/<owner>/<repo>.git; token as the "oauth2" user.
func (g *Gitea) FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error) {
	url := strings.TrimSuffix(g.base(), "/") + "/" + repo.Owner + "/" + repo.Name + ".git"
	return cloneMarkdownDocs(ctx, url, tokenAuth("oauth2", g.cred.Secret), repo)
}

// AzureDevOps: https://<host>/<org>/<project>/_git/<repo>; PAT as the Basic
// password under a non-empty placeholder user. repo.Owner is "org/project".
func (a *AzureDevOps) FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error) {
	url := strings.TrimSuffix(a.base(), "/") + "/" + repo.Owner + "/_git/" + repo.Name
	return cloneMarkdownDocs(ctx, url, tokenAuth("pat", a.cred.Secret), repo)
}

// bitbucketCloneHost maps the Bitbucket API base (api.bitbucket.org) to the git
// clone host (bitbucket.org); a self-hosted base is used as-is.
func bitbucketCloneHost(apiBase string) string {
	b := strings.TrimSuffix(apiBase, "/")
	return strings.Replace(b, "//api.bitbucket.org", "//bitbucket.org", 1)
}
