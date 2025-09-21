package limiter

import (
	"testing"
	"time"

	"github.com/ivandersr/ratelimiter/internal/storage"
)

type MockCacheStrategy struct {
	data map[string]uint64
}

func NewMockCacheStrategy() *MockCacheStrategy {
	return &MockCacheStrategy{
		data: make(map[string]uint64),
	}
}

func (m *MockCacheStrategy) Get(key string) (uint64, error) {
	if val, ok := m.data[key]; ok {
		return val, nil
	}
	return 0, nil
}

func (m *MockCacheStrategy) Set(key string, value uint64, expiration time.Duration) error {
	m.data[key] = value
	return nil
}

func (m *MockCacheStrategy) Increment(key string) error {
	m.data[key] += 1
	return nil
}

func (c *MockCacheStrategy) Delete(key string) error {
	delete(c.data, key)
	return nil
}

func TestRateLimiter_Allow_IPMode(t *testing.T) {
	mockCacheStrategy := NewMockCacheStrategy()
	mockCache := storage.NewCacheContext(mockCacheStrategy)
	mockCache.SetStrategy(mockCacheStrategy)
	limit := uint64(5)
	limitByToken := uint64(10)

	rl := NewRateLimiter(mockCache, limit, limitByToken, 1*time.Minute, 1*time.Minute)

	for range limit {
		if !rl.Check("test", IPLimit) {
			t.Errorf("Expected request to be allowed, was denied.")
		}
	}
}

func TestRateLimiter_Deny_IPMode(t *testing.T) {
	mockCacheStrategy := NewMockCacheStrategy()
	mockCache := storage.NewCacheContext(mockCacheStrategy)
	mockCache.SetStrategy(mockCacheStrategy)
	limit := uint64(5)
	limitByToken := uint64(10)

	rl := NewRateLimiter(mockCache, limit, limitByToken, 1*time.Minute, 1*time.Minute)

	for range limit {
		rl.Check("test", IPLimit)
	}

	if rl.Check("test", IPLimit) {
		t.Errorf("Expected request to be denied, was allowed.")
	}
}

func TestRateLimiter_Allow_TokenMode(t *testing.T) {
	mockCacheStrategy := NewMockCacheStrategy()
	mockCache := storage.NewCacheContext(mockCacheStrategy)
	mockCache.SetStrategy(mockCacheStrategy)
	limit := uint64(5)
	limitByToken := uint64(10)

	rl := NewRateLimiter(mockCache, limit, limitByToken, 1*time.Minute, 1*time.Minute)

	for range limitByToken {
		if !rl.Check("test", TokenLimit) {
			t.Errorf("Expected request to be allowed, was denied.")
		}
	}
}

func TestRateLimiter_Deny_TokenMode(t *testing.T) {
	mockCacheStrategy := NewMockCacheStrategy()
	mockCache := storage.NewCacheContext(mockCacheStrategy)
	mockCache.SetStrategy(mockCacheStrategy)
	limit := uint64(5)
	limitByToken := uint64(10)

	rl := NewRateLimiter(mockCache, limit, limitByToken, 1*time.Minute, 1*time.Minute)

	for range limitByToken {
		rl.Check("test", TokenLimit)
	}

	if rl.Check("test", TokenLimit) {
		t.Errorf("Expected request to be denied, was allowed.")
	}
}
