package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/limiter"
	"github.com/gin-gonic/gin"
)

// PerIPRateLimiter manages rate limits per IP address
type PerIPRateLimiter struct {
	limiter limiter.Limiter
	limit   int64
}

// NewPerIPRateLimiter creates a new per-IP rate limiter
func NewPerIPRateLimiter(limit int64, windowSize time.Duration) *PerIPRateLimiter {
	return &PerIPRateLimiter{
		limiter: limiter.NewSlidingWindow(limit, windowSize),
		limit:   limit,
	}
}

// PerIPRateLimitMiddleware applies rate limiting per IP address
func PerIPRateLimitMiddleware(ipLimiter *PerIPRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := getClientIP(c)
		key := fmt.Sprintf("ip:%s", ip)

		if !ipLimiter.limiter.Allow(key) {
			status := ipLimiter.limiter.GetStatus(key)

			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", status.Total))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", status.ResetAt))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "IP rate limit exceeded",
				"ip":      ip,
			})
			c.Abort()
			return
		}

		// Add headers
		status := ipLimiter.limiter.GetStatus(key)
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", status.Total))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", status.Remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", status.ResetAt))

		c.Next()
	}
}

func NewPerIPRateLimiterWithCustom(customLimiter limiter.Limiter) *PerIPRateLimiter {
	return &PerIPRateLimiter{
		limiter: customLimiter,
		limit:   1000, // Default, will be overridden by custom limiter
	}
}

// getClientIP extracts the real client IP
func getClientIP(c *gin.Context) string {
	// Check X-Forwarded-For header
	forwarded := c.GetHeader("X-Forwarded-For")
	if forwarded != "" {
		ips := strings.Split(forwarded, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	realIP := c.GetHeader("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}

	return ip
}
