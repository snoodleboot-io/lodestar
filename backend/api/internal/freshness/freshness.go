// Package freshness labels chunks and answers by age (LDS-19). An answer is only
// as fresh as the oldest doc it cites, so drift is visible at the point of use.
package freshness

import (
	"time"

	"github.com/yourorg/lodestar/internal/core"
)

type State string

const (
	Fresh State = "fresh" // <= 7 days
	Aging State = "aging" // <= 30 days
	Stale State = "stale" // > 30 days (drift)
)

const (
	freshMax = 7 * 24 * time.Hour
	agingMax = 30 * 24 * time.Hour
)

func Classify(modifiedAt, now time.Time) State {
	age := now.Sub(modifiedAt)
	switch {
	case age <= freshMax:
		return Fresh
	case age <= agingMax:
		return Aging
	default:
		return Stale
	}
}

// OfAnswer is governed by the oldest cited chunk.
func OfAnswer(citations []core.Chunk, now time.Time) State {
	worst := Fresh
	rank := map[State]int{Fresh: 0, Aging: 1, Stale: 2}
	for _, c := range citations {
		if s := Classify(c.ModifiedAt, now); rank[s] > rank[worst] {
			worst = s
		}
	}
	return worst
}
