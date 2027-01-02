package time_ordering

import (
	"sync"
	"ticket-payment-cluster/node/core"
)

var _ core.ClockManager = (*LamportClock)(nil)

// LamportClock is used to have the correct order of events
type LamportClock struct {
	mu sync.Mutex
	counter int64
}

func NewLamportClock() *LamportClock {
	return &LamportClock{}
}

// NextTimestamp is used to tick the clock for a local event or a send
func (c *LamportClock) NextTimestamp() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counter++
	return c.counter
}

// UpdateClock is used to apply the accurate receive rule
func (c *LamportClock) UpdateClock(received int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counter = max(c.counter, received) + 1
	return c.counter
}

func (c *LamportClock) GetCurrentTime() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counter
}

// Stamp is used here to sort order
type Stamp struct {
	Lamport int64
	NodeID string
}

func (a Stamp) Before(b Stamp) bool {
	if a.Lamport != b.Lamport {
		return a.Lamport < b.Lamport
	}
	return a.NodeID < b.NodeID
}