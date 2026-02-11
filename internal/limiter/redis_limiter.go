package limiter

import (
	"fmt"
	"time"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/storage"
)

// RedisLimiter implements rate limiting using Redis
type RedisLimiter struct {
	storage    *storage.RedisStorage
	limit      int64
	windowSize time.Duration
}

// NewRedisLimiter creates a new Redis-based rate limiter
func NewRedisLimiter(storage *storage.RedisStorage, limit int64, windowSize time.Duration) *RedisLimiter {
	return &RedisLimiter{
		storage:    storage,
		limit:      limit,
		windowSize: windowSize,
	}
}

// Allow checks if a request should be allowed
func (rl *RedisLimiter) Allow(key string) bool {
	redisKey := fmt.Sprintf("ratelimit:%s", key)
	
	count, err := rl.storage.Increment(redisKey, rl.windowSize)
	if err != nil {
		// On error, fail open (allow request)
		return true
	}

	return count <= rl.limit
}

// GetStatus returns current rate limit status
func (rl *RedisLimiter) GetStatus(key string) Status {
	redisKey := fmt.Sprintf("ratelimit:%s", key)
	
	val, err := rl.storage.Get(redisKey)
	if err != nil || val == nil {
		return Status{
			Allowed:   true,
			Remaining: rl.limit,
			Total:     rl.limit,
			ResetAt:   time.Now().Add(rl.windowSize).Unix(),
		}
	}

	var count int64
	fmt.Sscanf(val.(string), "%d", &count)

	remaining := rl.limit - count
	if remaining < 0 {
		remaining = 0
	}

	return Status{
		Allowed:   count <= rl.limit,
		Remaining: remaining,
		Total:     rl.limit,
		ResetAt:   time.Now().Add(rl.windowSize).Unix(),
	}
}

// Reset clears the rate limit for a key
func (rl *RedisLimiter) Reset(key string) {
	redisKey := fmt.Sprintf("ratelimit:%s", key)
	rl.storage.Delete(redisKey)
}