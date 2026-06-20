//go:build gitclone

// Shared content-extraction path (LDS-6). Every git-over-HTTPS provider clones
// through cloneMarkdownDocs; only the clone URL and auth username differ per host.
// go-git lacks a true partial/sparse clone, so this depth-1 single-branch clone +
// markdown walk is the functional equivalent to optimise (shell out to
// `git clone --filter=blob:none --sparse`) once measured.
// STATUS: INTERMEDIATE — import-complete; not runtime-verified in the dev sandbox
// (needs a real repo + read-only token, LDS-5 / credstore).

package provider

import (
	"context"
	"strings"

	"github.com/go-git/go-billy/v5/memfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/yourorg/lodestar/internal/core"
)

// cloneMarkdownDocs shallow-clones cloneURL over HTTPS and returns every markdown
// file on the default branch as a core.Document stamped with repo and HEAD commit.
func cloneMarkdownDocs(ctx context.Context, cloneURL string, auth transport.AuthMethod, repo core.Repo) ([]core.Document, error) {
	r, err := git.CloneContext(ctx, memory.NewStorage(), memfs.New(), &git.CloneOptions{
		URL:          cloneURL,
		Auth:         auth,
		Depth:        1,
		SingleBranch: true,
		Tags:         git.NoTags,
	})
	if err != nil {
		return nil, err
	}
	head, err := r.Head()
	if err != nil {
		return nil, err
	}
	commit, err := r.CommitObject(head.Hash())
	if err != nil {
		return nil, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}

	var docs []core.Document
	err = tree.Files().ForEach(func(f *object.File) error {
		if !isMarkdown(f.Name) {
			return nil
		}
		content, err := f.Contents()
		if err != nil {
			return err
		}
		docs = append(docs, core.Document{
			Repo:       repo,
			Path:       f.Name,
			Commit:     head.Hash().String(),
			ModifiedAt: commit.Author.When,
			Content:    content,
		})
		return nil
	})
	return docs, err
}

// tokenAuth builds HTTP Basic auth from a token, or nil when no secret is set
// (public clone). The username carries the host's documented token convention.
func tokenAuth(username, secret string) transport.AuthMethod {
	if secret == "" {
		return nil
	}
	return &githttp.BasicAuth{Username: username, Password: secret}
}

func isMarkdown(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".md") || strings.HasSuffix(n, ".mdx")
}
