package cache

// MockCache provides a mock implementation of the Cache.
type MockCache struct {
	Data map[string]interface{}
}

func NewMockCache() *MockCache {
	return &MockCache{
		Data: make(map[string]interface{}),
	}
}

func (mc *MockCache) Set(key string, value interface{}) {
	mc.Data[key] = value
}

func (mc *MockCache) Get(key string) (interface{}, bool) {
	value, exists := mc.Data[key]
	return value, exists
}

func (mc *MockCache) Delete(key string) {
	delete(mc.Data, key)
}

// Reset clears all mock data.
func (mc *MockCache) Reset() {
	mc.Data = make(map[string]interface{})
}