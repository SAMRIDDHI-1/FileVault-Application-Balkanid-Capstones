package middleware

import (
	"context"
	"filevault/internal/config"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

func init() {
	redisClient = redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})
}

// RateLimitMiddleware implements rate limiting
func RateLimitMiddleware(cfg *config.Config) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		userID := c.GetString("user_id")
		if userID == "" {
			// Rate limit by IP for unauthenticated requests
			userID = c.ClientIP()
		}

		key := fmt.Sprintf("rate_limit:%s", userID)
		ctx := context.Background()

		// Get current count
		count, err := redisClient.Get(ctx, key).Int()
		if err != nil && err != redis.Nil {
			// If Redis is down, allow the request
			c.Next()
			return
		}

		if count >= cfg.RateLimitRequests {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
				"retry_after": cfg.RateLimitWindow.Seconds(),
			})
			c.Abort()
			return
		}

		// Increment counter
		pipe := redisClient.Pipeline()
		pipe.Incr(ctx, key)
		pipe.Expire(ctx, key, cfg.RateLimitWindow)
		_, err = pipe.Exec(ctx)
		
		if err != nil {
			// If Redis is down, allow the request
			c.Next()
			return
		}

		c.Next()
	})
}