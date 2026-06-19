package provider_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourorg/lodestar/internal/provider"
	"github.com/yourorg/lodestar/internal/provider/providertest"
)

func serve(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
}

func TestGitLabConforms(t *testing.T) {
	s := serve(`[{"path":"platform-core","visibility":"internal","default_branch":"main","namespace":{"full_path":"acme"}}]`)
	defer s.Close()
	g := provider.NewGitLab()
	g.BaseURL = s.URL
	providertest.RunConformance(t, g, "acme")
}

func TestBitbucketConforms(t *testing.T) {
	s := serve(`{"values":[{"slug":"platform-core","is_private":true,"mainbranch":{"name":"main"},"workspace":{"slug":"acme"}}]}`)
	defer s.Close()
	b := provider.NewBitbucket()
	b.BaseURL = s.URL
	providertest.RunConformance(t, b, "acme")
}

func TestGiteaConforms(t *testing.T) {
	s := serve(`[{"name":"platform-core","private":false,"default_branch":"main","owner":{"login":"acme"}}]`)
	defer s.Close()
	g := provider.NewGitea()
	g.BaseURL = s.URL
	providertest.RunConformance(t, g, "acme")
}

func TestAzureConforms(t *testing.T) {
	s := serve(`{"value":[{"name":"platform-core","defaultBranch":"refs/heads/main","project":{"visibility":"private"}}]}`)
	defer s.Close()
	a := provider.NewAzureDevOps()
	a.BaseURL = s.URL
	providertest.RunConformance(t, a, "acme/platform")
}
