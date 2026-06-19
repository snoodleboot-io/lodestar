package freshness

import (
	"testing"
	"time"

	"github.com/yourorg/lodestar/internal/core"
)

func TestClassifyAndAnswerTakesOldest(t *testing.T) {
	now := time.Now()
	if Classify(now.Add(-2*24*time.Hour), now) != Fresh {
		t.Fatal("2d should be fresh")
	}
	if Classify(now.Add(-40*24*time.Hour), now) != Stale {
		t.Fatal("40d should be stale")
	}
	cites := []core.Chunk{
		{ModifiedAt: now.Add(-1 * 24 * time.Hour)},  // fresh
		{ModifiedAt: now.Add(-45 * 24 * time.Hour)}, // stale
	}
	if OfAnswer(cites, now) != Stale {
		t.Fatal("answer freshness must take the oldest (stale) citation")
	}
}
