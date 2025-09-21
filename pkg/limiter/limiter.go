package limiter

import (
	"fmt"
	"time"

	"github.com/ivandersr/ratelimiter/internal/storage"
)

type RateLimiter struct {
	cache         *storage.CacheContext
	limit         uint64
	tokenLimit    uint64
	duration      time.Duration
	tokenDuration time.Duration
}

type LimitMode int

const (
	IPLimit LimitMode = iota
	TokenLimit
)

func NewRateLimiter(
	cache *storage.CacheContext,
	limit uint64,
	tokenLimit uint64,
	duration time.Duration,
	tokenDuration time.Duration,
) *RateLimiter {
	return &RateLimiter{
		cache:         cache,
		limit:         limit,
		tokenLimit:    tokenLimit,
		duration:      duration,
		tokenDuration: tokenDuration,
	}
}

func (rl *RateLimiter) Check(token string, mode LimitMode) bool {
	fmt.Println(token, mode)
	count, err := rl.cache.Get(token)
	if err != nil {
		fmt.Printf("Cache error for request from %s: %v\n", token, err)
		return false
	}

	limit := rl.limit
	if mode == TokenLimit {
		limit = rl.tokenLimit
	}

	duration := rl.duration
	if mode == TokenLimit {
		duration = rl.tokenDuration
	}

	if count >= uint64(limit) {
		return false
	}

	if count == 0 {
		err = rl.cache.Set(token, 1, duration)
		if err != nil {
			fmt.Printf("Cache error for request from %s: %v\n", token, err)
			return false
		}
		return true
	}

	err = rl.cache.Increment(token)

	if err != nil {
		fmt.Printf("Cache error for request from %s: %v\n", token, err)
		return false
	}

	return true
}
