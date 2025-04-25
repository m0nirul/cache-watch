package cache

import (
	"sync"
)

type Cache struct {
	data        map[string]interface{}
	mutex       sync.RWMutex
	evictionPolicy string // Defines the policy for cache eviction
}

func NewCache(evictionPolicy string) *Cache {
	return &Cache{
		data: make(map[string]interface{}),
		evictionPolicy: evictionPolicy,
	}
}

// Get retrieves an item from the cache by its key.
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	value, exists := c.data[key]
	return value, exists
}

// Set adds an item to the cache. If the key already exists, it updates the value.
func (c *Cache) Set(key string, value interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data[key] = value
}

// Purge removes all items from the cache.
func (c *Cache) Purge() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.data = make(map[string]interface{})
}

// ApplyEvictionPolicy triggers the eviction process based on the set policy.
func (c *Cache) ApplyEvictionPolicy() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.evictionPolicy == "lru" {
		// Simulated LRU eviction logic placeholder - to be implemented.
	}
}