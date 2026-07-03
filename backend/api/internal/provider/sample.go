package provider

import (
	"context"
	"time"

	"github.com/yourorg/lodestar/internal/core"
)

// Sample is an in-memory provider that returns a canned, mockup-scale corpus so
// the walking skeleton runs fully offline: five charted constellations across two
// providers, with real cross-repo markdown links (edges), freshness spread across
// the bands (brightness), and two secret-bearing docs (occluded). Tests and
// `lodestar demo` use it.
type Sample struct{}

func NewSample() *Sample { return &Sample{} }

func (s *Sample) Kind() core.ProviderKind                        { return core.GitHub }
func (s *Sample) Authenticate(context.Context, Credential) error { return nil }

func (s *Sample) ListRepos(context.Context, string) ([]core.Repo, error) {
	return []core.Repo{platformCore, billing, designSystem, runbooks, terraform, opsNotes}, nil
}

func (s *Sample) FetchDocs(_ context.Context, r core.Repo) ([]core.Document, error) {
	var out []core.Document
	for _, d := range sampleDocs {
		if d.Repo.Slug() == r.Slug() {
			out = append(out, d)
		}
	}
	return out, nil
}

// Freshness spans the bands, relative to now so the encoding holds whenever the
// demo runs: fresh (<=7d), aging (<=30d), stale/drift (>30d).
var (
	tFresh = time.Now().AddDate(0, 0, -2)
	tAging = time.Now().AddDate(0, 0, -16)
	tStale = time.Now().AddDate(0, 0, -75)
)

func gh(owner, name string, vis core.Visibility) core.Repo {
	return core.Repo{Provider: core.GitHub, Owner: owner, Name: name, Visibility: vis, DefaultBranch: "main"}
}
func gl(owner, name string, vis core.Visibility) core.Repo {
	return core.Repo{Provider: core.GitLab, Owner: owner, Name: name, Visibility: vis, DefaultBranch: "main"}
}

var (
	platformCore = gh("acme", "platform-core", core.Internal)
	billing      = gh("acme", "billing-service", core.Private)
	designSystem = gh("acme", "design-system", core.Internal)
	opsNotes     = gh("acme", "ops-notes", core.Internal)
	runbooks     = gl("acme-infra", "runbooks", core.Internal)
	terraform    = gl("acme-infra", "terraform-modules", core.Internal)
)

func doc(repo core.Repo, path, commit string, mod time.Time, content string) core.Document {
	return core.Document{Repo: repo, Path: path, Commit: commit, ModifiedAt: mod, Content: content}
}

// Cross-repo links use the "provider:owner/name/path" form resolved by
// portal.LinkTargets — these become the chart's cross-reference edges (LDS-23).
var sampleDocs = []core.Document{
	// ---- platform-core (github · acme) ----
	doc(platformCore, "docs/architecture/tokens.md", "3a91f0c9", tFresh,
		"---\ntitle: Token rotation\ntags: [auth, security]\n---\n"+
			"# Token rotation\n\n"+
			"Service tokens are minted by the auth-broker and rotate automatically on a rolling 24-hour window. "+
			"Callers exchange a workload identity for a short-lived token at startup.\n\n"+
			"## Rotation policy\n\n"+
			"Rotation is automatic. To force an early rotation run `brokerctl rotate <service>`.\n\n"+
			"```sh\nbrokerctl rotate billing\n```\n\n"+
			"## See also\n\nHow a client consumes the broker: [usage](github:acme/billing-service/docs/USAGE.md). "+
			"The on-call procedure is the [rotation runbook](gitlab:acme-infra/runbooks/token-rotation.md).\n"),
	doc(platformCore, "docs/architecture/overview.md", "3a91f0c9", tAging,
		"# Architecture\n\nplatform-core is the service mesh's control plane. It owns the "+
			"[token rotation](github:acme/platform-core/docs/architecture/tokens.md) path and renders UI with the "+
			"[design system](github:acme/design-system/README.md).\n"),
	doc(platformCore, "docs/auth-broker.md", "3a91f0c9", tFresh,
		"# Auth broker\n\nThe broker mints and refreshes service tokens. See "+
			"[token rotation](github:acme/platform-core/docs/architecture/tokens.md) for the policy.\n"),
	doc(platformCore, "docs/deployment.md", "1c84aa2b", tAging,
		"# Deployment\n\nplatform-core deploys as a rolling update behind the mesh gateway.\n"),
	doc(platformCore, "README.md", "77be01d3", tStale,
		"# platform-core\n\nControl plane for the acme service mesh.\n"),
	doc(platformCore, "docs/onboarding.md", "77be01d3", tAging,
		"# Onboarding\n\nBootstrap a local broker with:\n\n```\ntoken = \"ghp_abcdefghijklmnopqrstuvwxyz0123456789\"\n```\n"),

	// ---- billing-service (github · acme) ----
	doc(billing, "docs/USAGE.md", "e2c7bb1a", tStale,
		"# Billing client usage\n\n"+
			"The billing service consumes the auth-broker through its generated client. "+
			"It calls broker.Token(ctx) on each outbound request and lets the client cache and refresh the token transparently.\n\n"+
			"Rotation policy lives in [token rotation](github:acme/platform-core/docs/architecture/tokens.md).\n"),
	doc(billing, "docs/api.md", "e2c7bb1a", tAging,
		"# API reference\n\nThe billing API. Auth uses a broker token — see "+
			"[usage](github:acme/billing-service/docs/USAGE.md).\n"),
	doc(billing, "docs/webhooks.md", "b4490ff1", tFresh,
		"# Webhooks\n\nBilling emits invoice.paid and invoice.failed webhooks.\n"),

	// ---- design-system (github · acme) ----
	doc(designSystem, "README.md", "55aa1cd0", tAging,
		"# Design system\n\nThe acme design system. See the [components](github:acme/design-system/docs/components.md) index.\n"),
	doc(designSystem, "docs/design-tokens.md", "55aa1cd0", tFresh,
		"# Design tokens\n\nColour, spacing and type scales as CSS custom properties. Not to be confused with auth.\n"),
	doc(designSystem, "docs/components.md", "0fe2a90b", tStale,
		"# Components\n\nButtons, panels, chips and the star glyph.\n"),

	// ---- runbooks (gitlab · acme-infra) ----
	doc(runbooks, "token-rotation.md", "9f2a1d00", tStale,
		"# Token rotation runbook\n\nSteps for the on-call when a rotation is stuck. The source of truth is "+
			"[token rotation](github:acme/platform-core/docs/architecture/tokens.md); this runbook only covers recovery.\n"),
	doc(runbooks, "incident.md", "a1b2c334", tAging,
		"# Incident response\n\nDeclare, mitigate, review. Escalate via [on-call](gitlab:acme-infra/runbooks/oncall.md).\n"),
	doc(runbooks, "oncall.md", "a1b2c334", tStale,
		"# On-call\n\nRotation schedule and paging policy.\n"),

	// ---- terraform-modules (gitlab · acme-infra) ----
	doc(terraform, "README.md", "6c7d1ab2", tStale,
		"# terraform-modules\n\nReusable infra modules. See [modules](gitlab:acme-infra/terraform-modules/docs/modules.md).\n"),
	doc(terraform, "docs/modules.md", "2d9e10a4", tAging,
		"# Modules\n\nvpc, cluster, and dns modules.\n"),
	doc(terraform, "vpc/README.md", "2d9e10a4", tStale,
		"# VPC module\n\nProvisions the VPC, subnets and NAT.\n"),

	// ---- ops-notes (github · acme) — occluded: an AWS key in an example ----
	doc(opsNotes, "docs/legacy-setup.md", "9f2a1d00", tStale,
		"# Legacy setup\n\nUse the bootstrap key below.\n\n    AWS_KEY = \"AKIAIOSFODNN7EXAMPLE\"\n"),
}
