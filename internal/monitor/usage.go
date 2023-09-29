package monitor

import (
	"sync"
)

type UsageMonitor struct {
	usage map[string]int
	mutex sync.RWMutex
}

func NewUsageMonitor() *UsageMonitor {
	return &UsageMonitor{
		usage: make(map[string]int),
	}
}

func (u *UsageMonitor) RecordAccess(key string) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.usage[key]++
}

func (u *UsageMonitor) GetUsage(key string) int {
	u.mutex.RLock()
	defer u.mutex.RUnlock()
	return u.usage[key]
}

func (u *UsageMonitor) ResetUsage(key string) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	delete(u.usage, key)
}
