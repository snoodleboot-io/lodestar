//go:build gitclone

// STATUS: INTERMEDIATE (LDS-6). Real, import-complete code; NOT build-verified in
// the dev sandbox (the Go module proxy is unavailable here).
// To complete & verify:
//   1) go get github.com/go-git/go-git/v5 github.com/go-git/go-billy/v5
//   2) go build -tags gitclone ./...
//   3) supply a real repo + read-only token (LDS-5 / credstore)
// NOTE: go-git lacks full partial/sparse clone; for a true
//   `--filter=blob:none --sparse` shell out to the git CLI. This shallow clone +
//   markdown walk is the functional equivalent to optimise once measured.

package provider

import (
	"context"
	"strings"
	"time"

	"github.com/go-git/go-billy/v5/memfs"
	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/go-git/go-git/v5/storage/memory"

	"github.com/yourorg/lodestar/internal/core"
)

func (g *GitHub) FetchDocs(ctx context.Context, repo core.Repo) ([]core.Document, error) {
	url := "https://github.com/" + repo.Owner + "/" + repo.Name + ".git"

	var auth transport.AuthMethod
	if g.cred.Secret != "" {
		auth = &githttp.BasicAuth{Username: "x-access-token", Password: g.cred.Secret}
	}

	r, err := git.CloneContext(ctx, memory.NewStorage(), memfs.New(), &git.CloneOptions{
		URL:          url,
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

func isMarkdown(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".md") || strings.HasSuffix(n, ".mdx")
}

var _ = time.Now
