package cache

// Cache handles in-app data storage and retrieval.
type Cache struct {
	data map[string]interface{}
}

// NewCache creates a new Cache instance.
func NewCache() *Cache {
	return &Cache{
		data: make(map[string]interface{}),
	}
}

// Set stores a value in the cache.
func (c *Cache) Set(key string, value interface{}) {
	c.data[key] = value
}

// Get retrieves a value from the cache.
func (c *Cache) Get(key string) (interface{}, bool) {
	value, exists := c.data[key]
	return value, exists
}

// Delete removes a value from the cache.
func (c *Cache) Delete(key string) {
	delete(c.data, key)
}
