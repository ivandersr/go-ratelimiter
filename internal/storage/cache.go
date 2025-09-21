package storage

import "time"

type CacheStrategy interface {
	Get(key string) (uint64, error)
	Set(key string, value uint64, expiration time.Duration) error
	Increment(key string) error
	Delete(key string) error
}
