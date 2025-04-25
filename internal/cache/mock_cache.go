package cache

type MockCache struct {
	Items map[string]interface{}
}

func NewMockCache() *MockCache {
	return &MockCache{
		Items: make(map[string]interface{}),
	}
}

func (m *MockCache) GetItem(key string) (interface{}, bool) {
	value, exists := m.Items[key]
	return value, exists
}

func (m *MockCache) SetItem(key string, value interface{}) {
	m.Items[key] = value
}

func (m *MockCache) Clear() {
	m.Items = make(map[string]interface{})
}