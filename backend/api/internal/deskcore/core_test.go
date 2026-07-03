package deskcore

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestExerciseEveryScreen drives the exact methods the five desktop screens call
// (Ask, Catalog, Doc, Status, Chart) against a real ingested index, asserts the
// substantive facts, and logs the JSON each screen renders — run with `-v` to see
// the app exercised end to end without a display.
func TestExerciseEveryScreen(t *testing.T) {
	c := New(context.Background())

	// --- Ask: grounded answer with citations ---
	askJSON, err := c.Ask("how do we rotate service tokens")
	if err != nil {
		t.Fatalf("Ask: %v", err)
	}
	t.Logf("Ask     -> %s", askJSON)
	var ask AskResult
	mustJSON(t, askJSON, &ask)
	if !ask.Grounded || len(ask.Citations) == 0 {
		t.Errorf("Ask should be grounded with citations, got %+v", ask)
	}

	// --- Catalog: repos + doc paths (Sources list / Portal tree) ---
	catJSON, err := c.Catalog()
	if err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	t.Logf("Catalog -> %s", catJSON)
	var cat struct {
		Repos []struct {
			Slug  string   `json:"slug"`
			Name  string   `json:"name"`
			Docs  int      `json:"docs"`
			Paths []string `json:"paths"`
		} `json:"repos"`
	}
	mustJSON(t, catJSON, &cat)
	if len(cat.Repos) < 2 {
		t.Fatalf("Catalog repos = %d, want >= 2", len(cat.Repos))
	}
	var firstSlug, firstPath string
	for _, r := range cat.Repos {
		if len(r.Paths) == 0 {
			t.Errorf("repo %s has no doc paths", r.Slug)
		}
		if firstPath == "" && len(r.Paths) > 0 {
			firstSlug, firstPath = r.Slug, r.Paths[0]
		}
	}

	// --- Doc: rendered sections for a real doc ---
	docJSON, err := c.Doc(firstSlug, firstPath)
	if err != nil {
		t.Fatalf("Doc: %v", err)
	}
	t.Logf("Doc     -> %s", docJSON)
	var doc struct {
		Sections []struct{ Content string } `json:"sections"`
	}
	mustJSON(t, docJSON, &doc)
	if len(doc.Sections) == 0 || doc.Sections[0].Content == "" {
		t.Errorf("Doc(%s,%s) returned no content", firstSlug, firstPath)
	}

	// --- Status: corpus counts + quarantine (Index screen) ---
	statJSON, err := c.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	t.Logf("Status  -> %s", statJSON)
	var stat struct {
		Repos       int `json:"repos"`
		Chunks      int `json:"chunks"`
		Quarantined []struct {
			Repo, Rule string
		} `json:"quarantined"`
	}
	mustJSON(t, statJSON, &stat)
	if stat.Chunks == 0 {
		t.Error("Status chunks should be > 0")
	}
	hasOps := false
	for _, qn := range stat.Quarantined {
		if strings.Contains(qn.Repo, "ops-notes") {
			hasOps = true
		}
	}
	if !hasOps {
		t.Errorf("Status quarantine = %+v, want an ops-notes entry", stat.Quarantined)
	}

	// --- Sky: the Ask star chart — stars (brightness=freshness, occluded) + edges ---
	skyJSON, err := c.Sky()
	if err != nil {
		t.Fatalf("Sky: %v", err)
	}
	t.Logf("Sky     -> %s", skyJSON)
	var sky struct {
		Stars []struct {
			ID        string `json:"id"`
			Freshness string `json:"freshness"`
			Occluded  bool   `json:"occluded"`
		} `json:"stars"`
		Edges []struct {
			From, To, Kind string
		} `json:"edges"`
	}
	mustJSON(t, skyJSON, &sky)

	var fresh, stale, occluded int
	for _, s := range sky.Stars {
		switch {
		case s.Occluded:
			occluded++
		case s.Freshness == "fresh":
			fresh++
		case s.Freshness == "stale":
			stale++
		}
	}
	if fresh == 0 || stale == 0 || occluded == 0 {
		t.Errorf("Sky should show fresh+stale+occluded stars, got fresh=%d stale=%d occluded=%d", fresh, stale, occluded)
	}
	// The graph must have real relations: at least one markdown cross-reference edge.
	links := 0
	for _, e := range sky.Edges {
		if e.Kind == "link" {
			links++
		}
	}
	if links == 0 {
		t.Errorf("Sky should have >=1 link edge (cross-reference), got edges=%d", len(sky.Edges))
	}
}

func mustJSON(t *testing.T, s string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(s), v); err != nil {
		t.Fatalf("decode %q: %v", s, err)
	}
}
