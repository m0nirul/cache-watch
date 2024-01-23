package cache

type MockCache struct {
	data map[string]interface{}
}

func NewMockCache() *MockCache {
	return &MockCache{
		data: make(map[string]interface{}),
	}
}

func (m *MockCache) Get(key string) (interface{}, bool) {
	value, exists := m.data[key]
	return value, exists
}

func (m *MockCache) Set(key string, value interface{}) {
	m.data[key] = value
}

func (m *MockCache) Delete(key string) {
	delete(m.data, key)
}

func (m *MockCache) Reset() {
	m.data = make(map[string]interface{})
}
