package monitor

import (
	"sync"
)

// UsageTracker monitors cache usage in real-time.
type UsageTracker struct {
	mu     sync.Mutex
	counts map[string]int
}

// NewUsageTracker initializes a new UsageTracker.
func NewUsageTracker() *UsageTracker {
	return &UsageTracker{
		counts: make(map[string]int),
	}
}

// IncrementUsage increments the usage count for a given key.
func (ut *UsageTracker) IncrementUsage(key string) {
	ut.mu.Lock()
	defer ut.mu.Unlock()
	ut.counts[key]++
}

// GetUsage retrieves the usage count for a given key.
func (ut *UsageTracker) GetUsage(key string) int {
	ut.mu.Lock()
	defer ut.mu.Unlock()
	return ut.counts[key]
}
