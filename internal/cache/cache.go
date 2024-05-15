package cache

import (
	"errors"
	"sync"
)

type Cache struct {
	data      map[string]interface{}
	capacity  int
	lock      sync.Mutex
}

func NewCache(capacity int) *Cache {
	return &Cache{
		data:     make(map[string]interface{}),
		capacity: capacity,
	}
}

func (c *Cache) Add(key string, value interface{}) error {
	c.lock.Lock()
	defer c.lock.Unlock()

	if len(c.data) >= c.capacity {
		return errors.New("cache is full, cannot add new item")
	}

	c.data[key] = value
	return nil
}

func (c *Cache) Get(key string) (interface{}, error) {
	c.lock.Lock()
	defer c.lock.Unlock()

	if value, found := c.data[key]; found {
		return value, nil
	}
	return nil, errors.New("item not found in cache")
}

func (c *Cache) Purge() {
	c.lock.Lock()
	defer c.lock.Unlock()

	for key := range c.data {
		delete(c.data, key)
	}
}

// Fix: Correct handling of purge logic to avoid potential race conditions.
func (c *Cache) SafePurge() error {
	c.lock.Lock()
	defer c.lock.Unlock()

	if c.data == nil {
		return errors.New("cannot purge cache, internal data structure is nil")
	}

	for key := range c.data {
		delete(c.data, key)
	}
	return nil
}