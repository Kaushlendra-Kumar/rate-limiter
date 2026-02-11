package limiter

import (
	"sync"
	"time"
)

// TokenBucket implements the token bucket rate limiting algorithm
type TokenBucket struct {
	capacity   int64
	tokens     int64
	refillRate int64
	lastRefill time.Time
	mu         sync.Mutex
	buckets    map[string]*bucket
}

type bucket struct {
	tokens     int64
	lastRefill time.Time
}

// NewTokenBucket creates a new token bucket rate limiter
func NewTokenBucket(capacity, refillRate int64) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
		buckets:    make(map[string]*bucket),
	}
}

// Allow checks if a request should be allowed (with key for interface compatibility)
func (tb *TokenBucket) Allow(key string) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Get or create bucket for this key
	b, exists := tb.buckets[key]
	if !exists {
		b = &bucket{
			tokens:     tb.capacity,
			lastRefill: time.Now(),
		}
		tb.buckets[key] = b
	}

	// Refill tokens based on time elapsed
	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()

	// Add tokens based on elapsed time
	tokensToAdd := int64(elapsed * float64(tb.refillRate))
	b.tokens += tokensToAdd

	// Cap at maximum capacity
	if b.tokens > tb.capacity {
		b.tokens = tb.capacity
	}

	b.lastRefill = now

	// Check if we have tokens available
	if b.tokens >= 1 {
		b.tokens--
		return true
	}

	return false
}

// GetStatus returns current rate limit status
func (tb *TokenBucket) GetStatus(key string) Status {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	b, exists := tb.buckets[key]
	if !exists {
		return Status{
			Allowed:   true,
			Remaining: tb.capacity,
			Total:     tb.capacity,
			ResetAt:   time.Now().Add(1 * time.Second).Unix(),
		}
	}

	return Status{
		Allowed:   b.tokens >= 1,
		Remaining: b.tokens,
		Total:     tb.capacity,
		ResetAt:   time.Now().Add(1 * time.Second).Unix(),
	}
}

// Reset clears the bucket for a key
func (tb *TokenBucket) Reset(key string) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	delete(tb.buckets, key)
}

// GetAvailableTokens returns the current number of available tokens for default bucket
func (tb *TokenBucket) GetAvailableTokens() int64 {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return tb.tokens
}