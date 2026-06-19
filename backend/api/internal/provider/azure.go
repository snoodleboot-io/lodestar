package provider

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/yourorg/lodestar/internal/core"
)

// AzureDevOps discovers repos in an org/project (scope = "org/project") (LDS-34).
// PAT auth uses HTTP Basic with an empty username, per Azure DevOps.
type AzureDevOps struct {
	BaseURL string
	Client  *http.Client
	cred    Credential
}

func NewAzureDevOps() *AzureDevOps { return &AzureDevOps{} }

func (a *AzureDevOps) Kind() core.ProviderKind                            { return core.AzureDevOps }
func (a *AzureDevOps) Authenticate(_ context.Context, c Credential) error { a.cred = c; return nil }

func (a *AzureDevOps) base() string {
	if a.BaseURL != "" {
		return a.BaseURL
	}
	return "https://dev.azure.com"
}

func (a *AzureDevOps) ListRepos(ctx context.Context, scope string) ([]core.Repo, error) {
	org, project, _ := strings.Cut(scope, "/")
	u := a.base() + "/" + org + "/" + project + "/_apis/git/repositories?api-version=7.1"
	h := map[string]string{}
	if a.cred.Secret != "" {
		h["Authorization"] = "Basic " + base64.StdEncoding.EncodeToString([]byte(":"+a.cred.Secret))
	}
	var raw struct {
		Value []struct {
			Name          string `json:"name"`
			DefaultBranch string `json:"defaultBranch"`
			Project       struct {
				Visibility string `json:"visibility"`
			} `json:"project"`
		} `json:"value"`
	}
	if err := getJSON(ctx, a.Client, u, h, &raw); err != nil {
		return nil, err
	}
	var out []core.Repo
	for _, r := range raw.Value {
		vis := core.Private
		if strings.EqualFold(r.Project.Visibility, "public") {
			vis = core.Public
		}
		out = append(out, core.Repo{
			Provider: core.AzureDevOps, Owner: org + "/" + project, Name: r.Name,
			Visibility: vis, DefaultBranch: strings.TrimPrefix(r.DefaultBranch, "refs/heads/"),
		})
	}
	return out, nil
}

func (a *AzureDevOps) FetchDocs(context.Context, core.Repo) ([]core.Document, error) {
	return nil, errCloneNotImpl
}
