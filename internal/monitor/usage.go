package monitor

import (
	"sync"
	"time"
)

type UsageTracker struct {
	mutex      sync.RWMutex
	cacheStats map[string]int
	lastUpdate time.Time
}

func NewUsageTracker() *UsageTracker {
	return &UsageTracker{
		cacheStats: make(map[string]int),
		lastUpdate: time.Now(),
	}
}

func (u *UsageTracker) RecordUsage(cacheName string, usage int) {
	u.mutex.Lock()
	defer u.mutex.Unlock()

	if _, exists := u.cacheStats[cacheName]; !exists {
		u.cacheStats[cacheName] = 0
	}

	u.cacheStats[cacheName] += usage
	u.lastUpdate = time.Now()
}

func (u *UsageTracker) GetUsage(cacheName string) (int, bool) {
	u.mutex.RLock()
	defer u.mutex.RUnlock()

	usage, exists := u.cacheStats[cacheName]
	return usage, exists
}

func (u *UsageTracker) LastUpdate() time.Time {
	u.mutex.RLock()
	defer u.mutex.RUnlock()
	return u.lastUpdate
}