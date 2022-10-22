package cache

import (
	"sync"
	"cache-watch/internal/monitor"
)

type Cache struct {
	data    map[string]interface{}
	mutex   sync.Mutex
	monitor *monitor.CacheUsage
}

func NewCache() *Cache {
	return &Cache{
		data:    make(map[string]interface{}),
		monitor: monitor.NewCacheUsage(),
	}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	value, exists := c.data[key]
	if exists {
		c.monitor.IncrementHit()
	} else {
		c.monitor.IncrementMiss()
	}
	return value, exists
}

func (c *Cache) Set(key string, value interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data[key] = value
}

func (c *Cache) Purge() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data = make(map[string]interface{})
	c.monitor.IncrementPurge()
}

func (c *Cache) Stats() (int, int, int) {
	return c.monitor.GetUsageStats()
}