// Package core holds the shared data model. Every lane depends on these types,
// so changes here are a coordination event — discuss before editing. (Frozen contract.)
package core

import (
	"fmt"
	"time"
)

type ProviderKind string

const (
	GitHub      ProviderKind = "github"
	GitLab      ProviderKind = "gitlab"
	Bitbucket   ProviderKind = "bitbucket"
	Gitea       ProviderKind = "gitea"
	AzureDevOps ProviderKind = "azure"
)

type Visibility string

const (
	Public   Visibility = "public"
	Internal Visibility = "internal"
	Private  Visibility = "private"
)

type DocType string

const (
	DocReadme DocType = "readme"
	DocUsage  DocType = "usage"
	DocADR    DocType = "adr"
	DocGuide  DocType = "guide"
	DocAPI    DocType = "api"
	DocOther  DocType = "other"
)

// Repo identifies a source repository across any provider.
type Repo struct {
	Provider      ProviderKind
	Owner         string
	Name          string
	Visibility    Visibility
	DefaultBranch string
}

func (r Repo) Slug() string { return fmt.Sprintf("%s:%s/%s", r.Provider, r.Owner, r.Name) }

// Document is one markdown file pulled from a repo, with git provenance.
type Document struct {
	Repo       Repo
	Path       string
	Commit     string
	ModifiedAt time.Time
	Content    string
}

// Chunk is one retrievable unit. It carries enough provenance to cite it,
// filter it by permission (Visibility), and judge whether it is stale.
type Chunk struct {
	ID          string
	Repo        Repo
	Path        string
	Commit      string
	HeadingPath []string
	Content     string
	DocType     DocType
	Tags        []string
	Visibility  Visibility
	ModifiedAt  time.Time
	Embedding   []float32
}

// Cite renders the provenance string shown next to an answer.
func (c Chunk) Cite() string {
	commit := c.Commit
	if len(commit) > 7 {
		commit = commit[:7]
	}
	return fmt.Sprintf("%s · %s · %s", c.Repo.Slug(), c.Path, commit)
}

type ScoredChunk struct {
	Chunk Chunk
	Score float64
}

// Answer is the result of a grounded query. Grounded=false means retrieval was
// too weak to answer — return that rather than guessing. (LDS-11)
type Answer struct {
	Text      string
	Citations []Chunk
	Grounded  bool
}
