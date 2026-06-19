package obs

import "testing"

func TestMemRecords(t *testing.T) {
	m := NewMem()
	m.Inc("queries")
	m.Inc("queries")
	Time(m, "query_latency", func() {})
	if m.Count("queries") != 2 {
		t.Fatalf("counter wrong: %d", m.Count("queries"))
	}
	if m.MeanSeconds("query_latency") < 0 {
		t.Fatal("latency should record")
	}
}
