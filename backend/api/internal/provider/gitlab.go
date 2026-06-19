package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/yourorg/lodestar/internal/core"
)

// GitLab discovers projects in a group (LDS-31). Content via the shared clone path.
type GitLab struct {
	BaseURL string
	Client  *http.Client
	cred    Credential
}

func NewGitLab() *GitLab { return &GitLab{} }

func (g *GitLab) Kind() core.ProviderKind                            { return core.GitLab }
func (g *GitLab) Authenticate(_ context.Context, c Credential) error { g.cred = c; return nil }

func (g *GitLab) base() string {
	if g.BaseURL != "" {
		return g.BaseURL
	}
	return "https://gitlab.com"
}

func (g *GitLab) ListRepos(ctx context.Context, group string) ([]core.Repo, error) {
	u := g.base() + "/api/v4/groups/" + url.PathEscape(group) + "/projects?per_page=100&include_subgroups=true"
	h := map[string]string{}
	if g.cred.Secret != "" {
		h["PRIVATE-TOKEN"] = g.cred.Secret
	}
	var raw []struct {
		Path          string `json:"path"`
		Visibility    string `json:"visibility"`
		DefaultBranch string `json:"default_branch"`
		Namespace     struct {
			FullPath string `json:"full_path"`
		} `json:"namespace"`
	}
	if err := getJSON(ctx, g.Client, u, h, &raw); err != nil {
		return nil, err
	}
	var out []core.Repo
	for _, r := range raw {
		out = append(out, core.Repo{
			Provider: core.GitLab, Owner: r.Namespace.FullPath, Name: r.Path,
			Visibility: glVis(r.Visibility), DefaultBranch: r.DefaultBranch,
		})
	}
	return out, nil
}

func (g *GitLab) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}

func glVis(v string) core.Visibility {
	switch v {
	case "public":
		return core.Public
	case "internal":
		return core.Internal
	default:
		return core.Private
	}
}
