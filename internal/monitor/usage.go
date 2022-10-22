package monitor

import (
	"sync"
)

type CacheUsage struct {
	mutex       sync.Mutex
	hitCount    int
	missCount   int
	purgeCount  int
}

func NewCacheUsage() *CacheUsage {
	return &CacheUsage{}
}

func (u *CacheUsage) IncrementHit() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.hitCount++
}

func (u *CacheUsage) IncrementMiss() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.missCount++
}

func (u *CacheUsage) IncrementPurge() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.purgeCount++
}

func (u *CacheUsage) GetUsageStats() (int, int, int) {
	u.mutex.Lock()
	defer u.mutex.Unlock()

	return u.hitCount, u.missCount, u.purgeCount
}