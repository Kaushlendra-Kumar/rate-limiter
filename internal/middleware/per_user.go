package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/limiter"
	"github.com/Kaushlendra-Kumar/rate-limiter/internal/webhook"
	"github.com/gin-gonic/gin"
)

// PerUserRateLimiter manages rate limits per user
type PerUserRateLimiter struct {
	limiters map[string]limiter.Limiter
	defaults map[string]RateLimit
	webhook  *webhook.WebhookDispatcher
}

// RateLimit configuration
type RateLimit struct {
	Limit      int64
	WindowSize int64 // seconds
	Algorithm  limiter.Algorithm
}

// NewPerUserRateLimiter creates a new per-user rate limiter
func NewPerUserRateLimiter(webhookDispatcher *webhook.WebhookDispatcher) *PerUserRateLimiter {
	return &PerUserRateLimiter{
		limiters: make(map[string]limiter.Limiter),
		defaults: map[string]RateLimit{
			"free": {
				Limit:      10,
				WindowSize: 60,
				Algorithm:  limiter.SlidingWindowAlgo,
			},
			"pro": {
				Limit:      100,
				WindowSize: 60,
				Algorithm:  limiter.SlidingWindowAlgo,
			},
			"enterprise": {
				Limit:      1000,
				WindowSize: 60,
				Algorithm:  limiter.SlidingWindowAlgo,
			},
		},
		webhook: webhookDispatcher,
	}
}

// PerUserRateLimitMiddleware applies rate limiting per user
func PerUserRateLimitMiddleware(purl *PerUserRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not authenticated",
			})
			c.Abort()
			return
		}

		tier, _ := c.Get("tier")
		tierStr, ok := tier.(string)
		if !ok {
			tierStr = "free"
		}

		// Get or create limiter for this user
		key := fmt.Sprintf("user:%s", userID)
		lim := purl.getLimiter(key, tierStr)

		// Check rate limit
		if !lim.Allow(key) {
			status := lim.GetStatus(key)

			// Send webhook notification
			if purl.webhook != nil {
				purl.webhook.Dispatch(webhook.EventRateLimitExceeded, map[string]interface{}{
					"user_id":   userID,
					"tier":      tierStr,
					"endpoint":  c.FullPath(),
					"timestamp": time.Now().Unix(),
					"limit":     status.Total,
				})
			}

			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", status.Total))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", status.ResetAt))
			c.Header("Retry-After", fmt.Sprintf("%d", status.RetryAfter))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":    "Rate limit exceeded",
				"message":  fmt.Sprintf("User rate limit exceeded. Tier: %s", tierStr),
				"limit":    status.Total,
				"reset_at": status.ResetAt,
			})
			c.Abort()
			return
		}

		// Add rate limit headers
		status := lim.GetStatus(key)
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", status.Total))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", status.Remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", status.ResetAt))

		c.Next()
	}
}

func (purl *PerUserRateLimiter) getLimiter(key, tier string) limiter.Limiter {
	if lim, exists := purl.limiters[key]; exists {
		return lim
	}

	config, exists := purl.defaults[tier]
	if !exists {
		config = purl.defaults["free"]
	}

	var lim limiter.Limiter
	switch config.Algorithm {
	case limiter.SlidingWindowAlgo:
		lim = limiter.NewSlidingWindow(config.Limit, time.Duration(config.WindowSize)*time.Second)
	default:
		lim = limiter.NewTokenBucket(config.Limit, config.Limit)
	}

	purl.limiters[key] = lim
	return lim
}