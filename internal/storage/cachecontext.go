package storage

import "time"

type CacheContext struct {
	strategy CacheStrategy
}

func NewCacheContext(strategy CacheStrategy) *CacheContext {
	return &CacheContext{strategy: strategy}
}

func (c *CacheContext) Get(key string) (uint64, error) {
	return c.strategy.Get(key)
}

func (c *CacheContext) Set(key string, value uint64, expiration time.Duration) error {
	return c.strategy.Set(key, value, expiration)
}

func (c *CacheContext) Increment(key string) error {
	return c.strategy.Increment(key)
}

func (c *CacheContext) Delete(key string) error {
	return c.strategy.Delete(key)
}

func (c *CacheContext) SetStrategy(strategy CacheStrategy) {
	c.strategy = strategy
}
