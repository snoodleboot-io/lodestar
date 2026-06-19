package ratelimit

import "testing"

func TestBurstThenDeny(t *testing.T) {
	l := New(2, 0) // burst 2, no refill
	if !l.Allow("a") || !l.Allow("a") {
		t.Fatal("first two should pass")
	}
	if l.Allow("a") {
		t.Fatal("third should be denied")
	}
	if !l.Allow("b") {
		t.Fatal("different key has its own bucket")
	}
}
