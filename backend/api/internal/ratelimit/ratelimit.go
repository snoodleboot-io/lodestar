// Package ratelimit is a per-key token bucket for the MCP surface (LDS-29).
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	max     float64
	perSec  float64
	now     func() time.Time
}

// New allows bursts up to max, refilling perSec tokens per second (perSec=0 => no refill).
func New(max, perSec float64) *Limiter {
	return &Limiter{buckets: map[string]*bucket{}, max: max, perSec: perSec, now: time.Now}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := l.now()
	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: l.max, last: t}
		l.buckets[key] = b
	}
	b.tokens += t.Sub(b.last).Seconds() * l.perSec
	if b.tokens > l.max {
		b.tokens = l.max
	}
	b.last = t
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}
