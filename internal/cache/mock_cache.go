package cache

type MockCache struct {
	usage int
}

func NewMockCache(usage int) *MockCache {
	return &MockCache{
		usage: usage,
	}
}

func (m *MockCache) GetUsage() (int, error) {
	return m.usage, nil
}
