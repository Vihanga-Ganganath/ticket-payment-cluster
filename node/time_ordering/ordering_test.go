package time_ordering

import (
	"sync"
	"testing"
)
// Test 3 core behaviours of the LamportClock
func TestLamportRules(t *testing.T) {
	c := NewLamportClock()
	if got := c.NextTimestamp(; got != 1) {
		t.Fatalf("tick = %d, want 1", got)
	}
	if got := c.UpdateClock(10); got != 11{
		t.Fatalf("receive newer = %d, want 11", got)
	}
	if got := c.UpdateClock(3); got != 12{
		t.Fatalf("receive older = %d, want 12", got)
	}
}

// Stress test by running NextTimestamp 1000 times
func TestConcurrentTicks(t *testing.T) {
	c := NewLamportClock()
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() { defer wg.Done(); c.NextTimestamp() }()
	}
	wg.Wait()
	if got := c.GetCurrentTime(); got != 1000 {
		t.Fatalf("got %d, want 1000", got)
	}
}