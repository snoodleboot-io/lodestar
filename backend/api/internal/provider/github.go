package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/yourorg/lodestar/internal/core"
)

// GitHub discovers repos via the REST API (LDS-4). Auth is a read-only PAT for
// now (LDS-5); a GitHub App is LDS-35. Content extraction (FetchDocs) is the
// blobless sparse checkout in LDS-6 and is still stubbed.
type GitHub struct {
	BaseURL string // defaults to https://api.github.com; overridable for tests
	Client  *http.Client
	cred    Credential
}

func NewGitHub() *GitHub { return &GitHub{} }

func (g *GitHub) Kind() core.ProviderKind { return core.GitHub }

func (g *GitHub) Authenticate(_ context.Context, c Credential) error {
	g.cred = c // stored, never logged
	return nil
}

func (g *GitHub) base() string {
	if g.BaseURL != "" {
		return g.BaseURL
	}
	return "https://api.github.com"
}

func (g *GitHub) client() *http.Client {
	if g.Client != nil {
		return g.Client
	}
	return &http.Client{Timeout: 20 * time.Second}
}

// ListRepos lists repositories for an org (scope = org login).
func (g *GitHub) ListRepos(ctx context.Context, scope string) ([]core.Repo, error) {
	url := fmt.Sprintf("%s/orgs/%s/repos?per_page=100&type=all", g.base(), scope)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if g.cred.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+g.cred.Secret)
	}
	resp, err := g.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github list repos: status %d", resp.StatusCode)
	}
	var raw []struct {
		Name          string `json:"name"`
		Private       bool   `json:"private"`
		DefaultBranch string `json:"default_branch"`
		Archived      bool   `json:"archived"`
		Owner         struct {
			Login string `json:"login"`
		} `json:"owner"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	var out []core.Repo
	for _, r := range raw {
		if r.Archived {
			continue
		}
		vis := core.Public
		if r.Private {
			vis = core.Private
		}
		out = append(out, core.Repo{
			Provider:      core.GitHub,
			Owner:         strings.ToLower(r.Owner.Login),
			Name:          r.Name,
			Visibility:    vis,
			DefaultBranch: r.DefaultBranch,
		})
	}
	return out, nil
}

// Validate confirms a credential works by fetching the authenticated user (LDS-5).
func (g *GitHub) Validate(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.base()+"/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if g.cred.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+g.cred.Secret)
	}
	resp, err := g.client().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("github validate: status %d", resp.StatusCode)
	}
	var u struct {
		Login string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return "", err
	}
	return u.Login, nil
}
