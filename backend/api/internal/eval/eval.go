// Package eval is the retrieval eval harness (LDS-12): golden question -> expected
// source repos, scored by recall@k and hit-rate. It is the arbiter of every
// retrieval change (model, chunking, hybrid, rerank) — not a leaderboard.
package eval

import (
	"context"
	"math"

	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

// Case is one golden question and the repo slugs a good answer must draw from.
type Case struct {
	Q         string
	WantRepos []string
}

type CaseResult struct {
	Case   Case
	GotTop []string // repo slugs retrieved, best-first
	Recall float64  // fraction of WantRepos found in top-k
	NDCG   float64  // rank-discounted gain vs. the ideal ordering (binary relevance)
	Hit    bool     // at least one wanted repo retrieved
}

type Report struct {
	K          int
	Cases      []CaseResult
	MeanRecall float64
	MeanNDCG   float64
	HitRate    float64
}

// Run retrieves top-k for each case and scores it. rt+st are the same seams the
// real query path uses, so the harness measures the real retrieval stack.
func Run(ctx context.Context, rt model.Runtime, st storage.Store, k int, cases []Case) (Report, error) {
	rep := Report{K: k}
	var sumRecall, sumNDCG float64
	var hits int
	for _, c := range cases {
		qv, err := rt.Embed(ctx, []string{c.Q})
		if err != nil {
			return rep, err
		}
		scored, err := st.Search(ctx, qv[0], k, storage.Filter{})
		if err != nil {
			return rep, err
		}
		got := make([]string, 0, len(scored))
		seen := map[string]bool{}
		for _, s := range scored {
			slug := s.Chunk.Repo.Slug()
			if !seen[slug] {
				seen[slug] = true
				got = append(got, slug)
			}
		}
		found := 0
		for _, want := range c.WantRepos {
			if seen[want] {
				found++
			}
		}
		recall := 0.0
		if len(c.WantRepos) > 0 {
			recall = float64(found) / float64(len(c.WantRepos))
		}
		hit := found > 0
		if hit {
			hits++
		}
		nd := ndcg(got, c.WantRepos)
		sumRecall += recall
		sumNDCG += nd
		rep.Cases = append(rep.Cases, CaseResult{Case: c, GotTop: got, Recall: recall, NDCG: nd, Hit: hit})
	}
	if n := len(cases); n > 0 {
		rep.MeanRecall = sumRecall / float64(n)
		rep.MeanNDCG = sumNDCG / float64(n)
		rep.HitRate = float64(hits) / float64(n)
	}
	return rep, nil
}

// ndcg is nDCG@k over the deduped repo ranking with binary relevance (a wanted
// repo scores 1). The ideal ordering places every wanted repo first.
func ndcg(ranked, want []string) float64 {
	rel := make(map[string]bool, len(want))
	for _, w := range want {
		rel[w] = true
	}
	var dcg float64
	for i, slug := range ranked {
		if rel[slug] {
			dcg += 1.0 / math.Log2(float64(i)+2.0)
		}
	}
	var idcg float64
	for i := 0; i < len(want); i++ {
		idcg += 1.0 / math.Log2(float64(i)+2.0)
	}
	if idcg == 0 {
		return 0
	}
	return dcg / idcg
}

// Golden is the seed set. Grow it as real docs land — adding a case is one line.
func Golden() []Case {
	return []Case{
		{Q: "how do we rotate service tokens", WantRepos: []string{"github:acme/platform-core"}},
		{Q: "what does the billing client do", WantRepos: []string{"github:acme/billing-service"}},
		{Q: "force an early token rotation command", WantRepos: []string{"github:acme/platform-core"}},
	}
}
