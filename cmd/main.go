package main

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"

	"github.com/ivandersr/ratelimiter/config"
	"github.com/ivandersr/ratelimiter/internal/storage"
	"github.com/ivandersr/ratelimiter/internal/storage/rediscache"
	"github.com/ivandersr/ratelimiter/pkg/limiter"
	"github.com/ivandersr/ratelimiter/pkg/middleware"
)

func main() {
	configs, err := config.LoadConfig("../")
	if err != nil {
		panic(err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: configs.RedisHost,
	})

	redisStrategy := rediscache.NewRedisCacheStrategy(rdb)
	cache := storage.NewCacheContext(redisStrategy)
	rateLimiter := limiter.NewRateLimiter(
		cache,
		configs.LimitByIP,
		configs.LimitByToken,
		time.Duration(configs.LimitByIPTimeframe)*time.Second,
		time.Duration(configs.LimitByTokenTimeframe)*time.Second,
	)
	limiterMiddleware := middleware.Middleware(rateLimiter, limiter.LimitMode(configs.LimitConfiguration))

	r := gin.Default()
	r.Use(limiterMiddleware)
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.Run(":8080")
}
