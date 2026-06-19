package storage

import (
	"context"
	"sort"

	"github.com/yourorg/lodestar/internal/core"
)

// RepoInfo summarises a charted repo for the portal.
type RepoInfo struct {
	Slug       string          `json:"slug"`
	Provider   string          `json:"provider"`
	Owner      string          `json:"owner"`
	Name       string          `json:"name"`
	Visibility core.Visibility `json:"visibility"`
	Docs       int             `json:"docs"`
}

// Lister is an optional Store capability backing the portal (LDS-21).
type Lister interface {
	Repos(ctx context.Context, f Filter) ([]RepoInfo, error)
	Doc(ctx context.Context, slug, path string, f Filter) ([]core.Chunk, error)
}

func (m *Memory) Repos(_ context.Context, f Filter) ([]RepoInfo, error) {
	type agg struct {
		info  RepoInfo
		paths map[string]bool
	}
	by := map[string]*agg{}
	for _, c := range m.chunks {
		if !f.allowVis(c.Visibility) || !f.allowRepo(c.Repo.Slug()) {
			continue
		}
		slug := c.Repo.Slug()
		a := by[slug]
		if a == nil {
			a = &agg{info: RepoInfo{Slug: slug, Provider: string(c.Repo.Provider), Owner: c.Repo.Owner, Name: c.Repo.Name, Visibility: c.Visibility}, paths: map[string]bool{}}
			by[slug] = a
		}
		a.paths[c.Path] = true
	}
	out := make([]RepoInfo, 0, len(by))
	for _, a := range by {
		a.info.Docs = len(a.paths)
		out = append(out, a.info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out, nil
}

func (m *Memory) Doc(_ context.Context, slug, path string, f Filter) ([]core.Chunk, error) {
	var out []core.Chunk
	for _, c := range m.chunks {
		if !f.allowVis(c.Visibility) || !f.allowRepo(c.Repo.Slug()) {
			continue
		}
		if c.Repo.Slug() == slug && c.Path == path {
			out = append(out, c)
		}
	}
	return out, nil
}
