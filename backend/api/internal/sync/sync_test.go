package sync

import (
	"context"
	"testing"

	"github.com/yourorg/lodestar/internal/core"
	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

func doc(path, commit, body string) core.Document {
	return core.Document{Repo: core.Repo{Provider: core.GitHub, Owner: "acme", Name: "platform-core"},
		Path: path, Commit: commit, Content: "# " + path + "\n\n" + body}
}

func TestDiffClassifiesChangedNewRemoved(t *testing.T) {
	indexed := map[string]string{"a.md": "c1", "b.md": "c1"}
	fetched := []core.Document{doc("a.md", "c1", "same"), doc("b.md", "c2", "edited"), doc("c.md", "c9", "new")}
	changed, removed := Diff(indexed, fetched)
	if len(changed) != 2 { // b (commit change) + c (new); a unchanged
		t.Fatalf("expected 2 changed, got %d", len(changed))
	}
	if len(removed) != 0 {
		t.Fatalf("expected 0 removed, got %v", removed)
	}
	// now drop b.md from the fetch -> it should be removed
	_, removed2 := Diff(indexed, []core.Document{doc("a.md", "c1", "same")})
	if len(removed2) != 1 || removed2[0] != "b.md" {
		t.Fatalf("expected b.md removed, got %v", removed2)
	}
}

func TestRunReindexesOnlyChangedAndDeletesGone(t *testing.T) {
	ctx := context.Background()
	rt := model.NewStub()
	st := storage.NewMemory()
	slug := "github:acme/platform-core"

	// initial state: two docs at commit c1
	first := []core.Document{doc("a.md", "c1", "alpha"), doc("b.md", "c1", "beta")}
	if _, err := Run(ctx, st, rt, slug, first); err != nil {
		t.Fatal(err)
	}
	n0, _ := st.Count(ctx)
	if n0 == 0 {
		t.Fatal("first sync indexed nothing")
	}

	// next sync: a unchanged, b edited (c2), b's old path gone? no — c.md added, b.md removed
	second := []core.Document{doc("a.md", "c1", "alpha"), doc("c.md", "c2", "gamma")}
	res, err := Run(ctx, st, rt, slug, second)
	if err != nil {
		t.Fatal(err)
	}
	if res.Changed != 1 || res.Removed != 1 {
		t.Fatalf("expected 1 changed (c.md) + 1 removed (b.md), got %+v", res)
	}
	commits := st.DocCommits(slug)
	if _, gone := commits["b.md"]; gone {
		t.Fatal("b.md should have been deleted")
	}
	if _, ok := commits["c.md"]; !ok {
		t.Fatal("c.md should now be indexed")
	}
	if commits["a.md"] != "c1" {
		t.Fatal("a.md should remain at c1")
	}
}
