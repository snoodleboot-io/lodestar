// Package obs is lightweight in-process metrics (LDS-44): counters + latency
// summaries for queries and MCP calls. An OpenTelemetry exporter is the external-
// module follow-up; this is the stdlib core everything records into.
package obs

import (
	"sync"
	"time"
)

type Metrics interface {
	Inc(name string)
	Observe(name string, seconds float64)
}

type Mem struct {
	mu       sync.Mutex
	counters map[string]int64
	sumSec   map[string]float64
	n        map[string]int64
}

func NewMem() *Mem {
	return &Mem{counters: map[string]int64{}, sumSec: map[string]float64{}, n: map[string]int64{}}
}

func (m *Mem) Inc(name string) {
	m.mu.Lock()
	m.counters[name]++
	m.mu.Unlock()
}

func (m *Mem) Observe(name string, seconds float64) {
	m.mu.Lock()
	m.sumSec[name] += seconds
	m.n[name]++
	m.mu.Unlock()
}

// Count returns a counter value.
func (m *Mem) Count(name string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.counters[name]
}

// MeanSeconds returns the mean of an observed latency, or 0.
func (m *Mem) MeanSeconds(name string) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.n[name] == 0 {
		return 0
	}
	return m.sumSec[name] / float64(m.n[name])
}

// Time records the duration of f under name.
func Time(m Metrics, name string, f func()) {
	if m == nil {
		f()
		return
	}
	start := time.Now()
	f()
	m.Observe(name, time.Since(start).Seconds())
}
