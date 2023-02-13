package monitor

import (
	"fmt"
	"sync"
)

type UsageMonitor struct {
	cache   Cache
	mu      sync.Mutex
	enabled bool
}

type Cache interface {
	GetUsage() (int, error)
}

func NewUsageMonitor(c Cache) (*UsageMonitor, error) {
	if c == nil {
		return nil, fmt.Errorf("cache reference cannot be nil")
	}
	return &UsageMonitor{
		cache:   c,
		enabled: true,
	}, nil
}

func (m *UsageMonitor) TrackUsage() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.enabled {
		return fmt.Errorf("usage monitoring is disabled")
	}

	if m.cache == nil {
		return fmt.Errorf("cache reference is nil")
	}

	usage, err := m.cache.GetUsage()
	if err != nil {
		return fmt.Errorf("error retrieving cache usage: %w", err)
	}

	fmt.Printf("Current cache usage: %d\n", usage)
	return nil
}
