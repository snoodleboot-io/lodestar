package chunk

import (
	"strings"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
)

const sample = `---
title: Token rotation
tags: [auth, security]
---
# Token rotation

Tokens rotate on a 24-hour window.

## Rotation policy

Run the command below.

` + "```sh\n# this hash is not a heading\nbrokerctl rotate billing\n```" + `
`

func TestChunkSplitsOnHeadingsKeepsCodeFences(t *testing.T) {
	doc := core.Document{
		Repo: core.Repo{Provider: core.GitHub, Owner: "acme", Name: "platform-core", Visibility: core.Internal},
		Path: "docs/architecture/tokens.md", Commit: "3a91f0c9",
		Content: sample,
	}
	chunks := Chunk(doc)

	if len(chunks) != 2 {
		t.Fatalf("want 2 chunks (one per heading), got %d", len(chunks))
	}
	// frontmatter parsed, not embedded
	if chunks[0].DocType != core.DocGuide {
		t.Errorf("docType: want guide, got %s", chunks[0].DocType)
	}
	if len(chunks[0].Tags) != 2 || chunks[0].Tags[0] != "auth" {
		t.Errorf("tags not parsed from frontmatter: %v", chunks[0].Tags)
	}
	for _, c := range chunks {
		if strings.Contains(c.Content, "title: Token rotation") {
			t.Error("frontmatter leaked into chunk content")
		}
	}
	// breadcrumb present on the nested section
	if got := strings.Join(chunks[1].HeadingPath, " > "); got != "Token rotation > Rotation policy" {
		t.Errorf("breadcrumb: got %q", got)
	}
	// the '#' inside the code fence must NOT have created a third chunk
	if !strings.Contains(chunks[1].Content, "this hash is not a heading") {
		t.Error("code fence content lost or split")
	}
}

func TestFrontmatterTypeAndDate(t *testing.T) {
	doc := core.Document{
		Repo: core.Repo{Provider: core.GitHub, Owner: "acme", Name: "platform-core"},
		Path: "docs/whatever.md", Commit: "abc1234",
		Content: "---\ntype: adr\nupdated: 2026-03-01\n---\n# Decision\n\nWe chose X.\n",
	}
	c := Chunk(doc)
	if len(c) != 1 || c[0].DocType != core.DocADR {
		t.Fatalf("want DocADR from frontmatter type, got %v", c[0].DocType)
	}
	if c[0].ModifiedAt.Format("2006-01-02") != "2026-03-01" {
		t.Fatalf("want frontmatter date, got %v", c[0].ModifiedAt)
	}
}
