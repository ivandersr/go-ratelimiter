package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ivandersr/ratelimiter/pkg/limiter"
)

func Middleware(
	rateLimiter *limiter.RateLimiter,
	limitMode limiter.LimitMode,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.ClientIP()
		headerToken := c.Request.Header.Get("API_KEY")
		mode := limitMode

		if mode == limiter.TokenLimit && headerToken != "" {
			token = headerToken
		} else {
			mode = limiter.IPLimit
		}

		allow := rateLimiter.Check(token, mode)
		if !allow {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"message": "you have reached the maximum number of requests or actions allowed within a certain time frame",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
