package limiter

import (
	"sync"
	"time"
)

// LeakyBucket implements the leaky bucket rate limiting algorithm
type LeakyBucket struct {
	capacity int64      // Maximum queue size
	queue    int64      // Current queue size
	leakRate int64      // Requests processed per second
	lastLeak time.Time  // Last time the bucket leaked
	mu       sync.Mutex // Mutex for thread safety
}

// NewLeakyBucket creates a new leaky bucket rate limiter
func NewLeakyBucket(capacity, leakRate int64) *LeakyBucket {
	return &LeakyBucket{
		capacity: capacity,
		queue:    0,
		leakRate: leakRate,
		lastLeak: time.Now(),
	}
}

// Allow checks if a request should be allowed
func (lb *LeakyBucket) Allow() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Leak requests based on time elapsed
	now := time.Now()
	elapsed := now.Sub(lb.lastLeak).Seconds()

	// Remove requests that have leaked out
	leaked := int64(elapsed * float64(lb.leakRate))
	lb.queue -= leaked

	// Queue can't be negative
	if lb.queue < 0 {
		lb.queue = 0
	}

	lb.lastLeak = now

	// Check if there's room in the bucket
	if lb.queue < lb.capacity {
		lb.queue++
		return true
	}

	return false
}

// GetQueueSize returns the current queue size
func (lb *LeakyBucket) GetQueueSize() int64 {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	return lb.queue
}