package middleware

import (
	"net/http"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/limiter"
	"github.com/gin-gonic/gin"
)

// RateLimitMiddleware creates a middleware that applies rate limiting
func RateLimitMiddleware(lim limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use client IP as the key for rate limiting
		key := c.ClientIP()
		
		if !lim.Allow(key) {
			status := lim.GetStatus(key)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":     "Rate limit exceeded",
				"message":   "Too many requests. Please try again later.",
				"remaining": status.Remaining,
				"reset_at":  status.ResetAt,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}