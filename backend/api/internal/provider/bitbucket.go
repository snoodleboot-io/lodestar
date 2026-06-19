package provider

import (
	"context"
	"net/http"

	"github.com/yourorg/lodestar/internal/core"
)

// Bitbucket discovers repos in a workspace (LDS-32).
type Bitbucket struct {
	BaseURL string
	Client  *http.Client
	cred    Credential
}

func NewBitbucket() *Bitbucket { return &Bitbucket{} }

func (b *Bitbucket) Kind() core.ProviderKind                            { return core.Bitbucket }
func (b *Bitbucket) Authenticate(_ context.Context, c Credential) error { b.cred = c; return nil }

func (b *Bitbucket) base() string {
	if b.BaseURL != "" {
		return b.BaseURL
	}
	return "https://api.bitbucket.org"
}

func (b *Bitbucket) ListRepos(ctx context.Context, workspace string) ([]core.Repo, error) {
	u := b.base() + "/2.0/repositories/" + workspace + "?pagelen=100"
	h := map[string]string{}
	if b.cred.Secret != "" {
		h["Authorization"] = "Bearer " + b.cred.Secret
	}
	var raw struct {
		Values []struct {
			Slug       string `json:"slug"`
			IsPrivate  bool   `json:"is_private"`
			Mainbranch struct {
				Name string `json:"name"`
			} `json:"mainbranch"`
			Workspace struct {
				Slug string `json:"slug"`
			} `json:"workspace"`
		} `json:"values"`
	}
	if err := getJSON(ctx, b.Client, u, h, &raw); err != nil {
		return nil, err
	}
	var out []core.Repo
	for _, r := range raw.Values {
		vis := core.Public
		if r.IsPrivate {
			vis = core.Private
		}
		out = append(out, core.Repo{
			Provider: core.Bitbucket, Owner: r.Workspace.Slug, Name: r.Slug,
			Visibility: vis, DefaultBranch: r.Mainbranch.Name,
		})
	}
	return out, nil
}

func (b *Bitbucket) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}
