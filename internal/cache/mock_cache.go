package cache

type MockCache struct {
	name  string
	size  int
	usage int
}

func NewMockCache(name string, size int) *MockCache {
	return &MockCache{
		name:  name,
		size:  size,
		usage: 0,
	}
}

func (m *MockCache) Use(amount int) {
	if amount > 0 {
		m.usage += amount
	}
}

func (m *MockCache) Usage() int {
	return m.usage
}

func (m *MockCache) Name() string {
	return m.name
}