package eval

import (
	"context"

	"github.com/yourorg/lodestar/internal/model"
	"github.com/yourorg/lodestar/internal/storage"
)

// Candidate is one model option with its own pre-built index (each embedding
// model produces a different vector space, so each needs its own store).
type Candidate struct {
	Name  string
	RT    model.Runtime
	Store storage.Store
}

// ComparisonRow is one candidate's score on the golden set.
type ComparisonRow struct {
	Name       string
	MeanRecall float64
	MeanNDCG   float64
	HitRate    float64
}

// Compare runs the golden set against each candidate (LDS-13). The harness is
// real; a meaningful bake-off (BGE-M3 vs Qwen3-Embedding vs voyage-code) requires
// running those models — the one piece that needs real model endpoints, not the
// offline stub. Wire candidates from configured HTTP runtimes to execute it.
func Compare(ctx context.Context, cands []Candidate, k int, cases []Case) ([]ComparisonRow, error) {
	rows := make([]ComparisonRow, 0, len(cands))
	for _, c := range cands {
		rep, err := Run(ctx, c.RT, c.Store, k, cases)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ComparisonRow{Name: c.Name, MeanRecall: rep.MeanRecall, MeanNDCG: rep.MeanNDCG, HitRate: rep.HitRate})
	}
	return rows, nil
}
