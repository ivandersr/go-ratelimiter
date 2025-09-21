package rediscache

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisCacheStrategy struct {
	client *redis.Client
}

func NewRedisCacheStrategy(client *redis.Client) *RedisCacheStrategy {
	return &RedisCacheStrategy{client: client}
}

func (r *RedisCacheStrategy) Get(key string) (uint64, error) {
	value, err := r.client.Get(context.Background(), key).Uint64()
	if err == redis.Nil {
		return 0, nil
	}
	return value, err
}

func (r *RedisCacheStrategy) Set(key string, value uint64, expiration time.Duration) error {
	return r.client.Set(context.Background(), key, value, expiration).Err()
}

func (r *RedisCacheStrategy) Increment(key string) error {
	return r.client.Incr(context.Background(), key).Err()
}

func (r *RedisCacheStrategy) Delete(key string) error {
	return r.client.Del(context.Background(), key).Err()
}
