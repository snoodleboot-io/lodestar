package provider

import (
	"context"
	"net/http"

	"github.com/yourorg/lodestar/internal/core"
)

// Gitea discovers repos in an org; supports self-hosted instances via BaseURL (LDS-33).
type Gitea struct {
	BaseURL string
	Client  *http.Client
	cred    Credential
}

func NewGitea() *Gitea { return &Gitea{} }

func (g *Gitea) Kind() core.ProviderKind                            { return core.Gitea }
func (g *Gitea) Authenticate(_ context.Context, c Credential) error { g.cred = c; return nil }

func (g *Gitea) base() string {
	if g.BaseURL != "" {
		return g.BaseURL
	}
	return "https://gitea.com"
}

func (g *Gitea) ListRepos(ctx context.Context, org string) ([]core.Repo, error) {
	u := g.base() + "/api/v1/orgs/" + org + "/repos?limit=50"
	h := map[string]string{}
	if g.cred.Secret != "" {
		h["Authorization"] = "token " + g.cred.Secret
	}
	var raw []struct {
		Name          string `json:"name"`
		Private       bool   `json:"private"`
		DefaultBranch string `json:"default_branch"`
		Owner         struct {
			Login string `json:"login"`
		} `json:"owner"`
	}
	if err := getJSON(ctx, g.Client, u, h, &raw); err != nil {
		return nil, err
	}
	var out []core.Repo
	for _, r := range raw {
		vis := core.Public
		if r.Private {
			vis = core.Private
		}
		out = append(out, core.Repo{
			Provider: core.Gitea, Owner: r.Owner.Login, Name: r.Name,
			Visibility: vis, DefaultBranch: r.DefaultBranch,
		})
	}
	return out, nil
}

func (g *Gitea) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}
