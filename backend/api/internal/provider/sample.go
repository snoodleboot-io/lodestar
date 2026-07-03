package provider

import (
	"context"
	"time"

	"github.com/yourorg/lodestar/internal/core"
)

// Sample is an in-memory provider that returns canned markdown so the walking
// skeleton runs fully offline. Tests and `lodestar demo` use it.
type Sample struct{}

func NewSample() *Sample { return &Sample{} }

func (s *Sample) Kind() core.ProviderKind                        { return core.GitHub }
func (s *Sample) Authenticate(context.Context, Credential) error { return nil }
func (s *Sample) ListRepos(context.Context, string) ([]core.Repo, error) {
	return []core.Repo{platformCore.Repo, billing.Repo, leaky.Repo}, nil
}
func (s *Sample) FetchDocs(_ context.Context, r core.Repo) ([]core.Document, error) {
	switch r.Name {
	case "platform-core":
		return []core.Document{platformCore}, nil
	case "billing-service":
		return []core.Document{billing}, nil
	case "ops-notes":
		return []core.Document{leaky}, nil
	}
	return nil, nil
}

var leaky = core.Document{
	Repo:       core.Repo{Provider: core.GitHub, Owner: "acme", Name: "ops-notes", Visibility: core.Internal, DefaultBranch: "main"},
	Path:       "docs/legacy-setup.md",
	Commit:     "9f2a1d00",
	ModifiedAt: t0,
	Content:    "# Legacy setup\n\nUse the bootstrap key below.\n\n    AWS_KEY = \"AKIAIOSFODNN7EXAMPLE\"\n",
}

// Fixture timestamps span the freshness bands so the star-chart's brightness
// encoding is exercised (fresh = bright, stale = dim), relative to now so it holds
// whenever the demo runs. The leaked doc is quarantined regardless of age.
var (
	t0     = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	tFresh = time.Now().AddDate(0, 0, -2)  // <= 7d -> fresh
	tStale = time.Now().AddDate(0, 0, -75) // > 30d -> stale
)

var platformCore = core.Document{
	Repo:       core.Repo{Provider: core.GitHub, Owner: "acme", Name: "platform-core", Visibility: core.Internal, DefaultBranch: "main"},
	Path:       "docs/architecture/tokens.md",
	Commit:     "3a91f0c9",
	ModifiedAt: tFresh,
	Content: "---\ntitle: Token rotation\ntags: [auth, security]\n---\n" +
		"# Token rotation\n\n" +
		"Service tokens are minted by the auth-broker and rotate automatically on a rolling 24-hour window. " +
		"Callers exchange a workload identity for a short-lived token at startup.\n\n" +
		"## Rotation policy\n\n" +
		"Rotation is automatic. To force an early rotation run `brokerctl rotate <service>`.\n\n" +
		"```sh\n# this hash is not a heading\nbrokerctl rotate billing\n```\n\n" +
		"## See also\n\nHow a client consumes the broker: [usage](github:acme/billing-service/docs/USAGE.md).\n",
}

var billing = core.Document{
	Repo:       core.Repo{Provider: core.GitHub, Owner: "acme", Name: "billing-service", Visibility: core.Private, DefaultBranch: "main"},
	Path:       "docs/USAGE.md",
	Commit:     "e2c7bb1a",
	ModifiedAt: tStale,
	Content: "# Billing client usage\n\n" +
		"The billing service consumes the auth-broker through its generated client. " +
		"It calls broker.Token(ctx) on each outbound request and lets the client cache and refresh the token transparently.\n\n" +
		"Rotation policy lives in [token rotation](github:acme/platform-core/docs/architecture/tokens.md).\n",
}
