package limiter

import (
	"sync"
	"time"
)

// SlidingWindow implements sliding window rate limiting algorithm
type SlidingWindow struct {
	windows      map[string]*window
	limit        int64
	windowSize   time.Duration
	mu           sync.RWMutex
	cleanupTimer *time.Ticker
}

type window struct {
	timestamps []time.Time
	mu         sync.Mutex
}

// NewSlidingWindow creates a new sliding window rate limiter
func NewSlidingWindow(limit int64, windowSize time.Duration) *SlidingWindow {
	sw := &SlidingWindow{
		windows:    make(map[string]*window),
		limit:      limit,
		windowSize: windowSize,
	}

	// Start cleanup goroutine
	sw.startCleanup()
	return sw
}

// Allow checks if a request should be allowed
func (sw *SlidingWindow) Allow(key string) bool {
	sw.mu.Lock()
	w, exists := sw.windows[key]
	if !exists {
		w = &window{timestamps: make([]time.Time, 0)}
		sw.windows[key] = w
	}
	sw.mu.Unlock()

	w.mu.Lock()
	defer w.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-sw.windowSize)

	// Remove old timestamps outside the window
	validTimestamps := make([]time.Time, 0)
	for _, ts := range w.timestamps {
		if ts.After(cutoff) {
			validTimestamps = append(validTimestamps, ts)
		}
	}
	w.timestamps = validTimestamps

	// Check if under limit
	if int64(len(w.timestamps)) < sw.limit {
		w.timestamps = append(w.timestamps, now)
		return true
	}

	return false
}

// GetStatus returns current rate limit status
func (sw *SlidingWindow) GetStatus(key string) Status {
	sw.mu.RLock()
	w, exists := sw.windows[key]
	sw.mu.RUnlock()

	if !exists {
		return Status{
			Allowed:   true,
			Remaining: sw.limit,
			Total:     sw.limit,
			ResetAt:   time.Now().Add(sw.windowSize).Unix(),
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-sw.windowSize)

	count := int64(0)
	var oldestTimestamp time.Time
	for _, ts := range w.timestamps {
		if ts.After(cutoff) {
			count++
			if oldestTimestamp.IsZero() || ts.Before(oldestTimestamp) {
				oldestTimestamp = ts
			}
		}
	}

	remaining := sw.limit - count
	if remaining < 0 {
		remaining = 0
	}

	resetAt := now.Add(sw.windowSize)
	if !oldestTimestamp.IsZero() {
		resetAt = oldestTimestamp.Add(sw.windowSize)
	}

	retryAfter := int64(0)
	if remaining == 0 && !oldestTimestamp.IsZero() {
		retryAfter = int64(resetAt.Sub(now).Seconds())
	}

	return Status{
		Allowed:    count < sw.limit,
		Remaining:  remaining,
		Total:      sw.limit,
		ResetAt:    resetAt.Unix(),
		RetryAfter: retryAfter,
	}
}

// Reset clears the window for a key
func (sw *SlidingWindow) Reset(key string) {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	delete(sw.windows, key)
}

// startCleanup periodically removes old windows
func (sw *SlidingWindow) startCleanup() {
	ticker := time.NewTicker(sw.windowSize)
	go func() {
		for range ticker.C {
			sw.cleanup()
		}
	}()
}

func (sw *SlidingWindow) cleanup() {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-sw.windowSize * 2)

	for key, w := range sw.windows {
		w.mu.Lock()
		if len(w.timestamps) == 0 || w.timestamps[len(w.timestamps)-1].Before(cutoff) {
			delete(sw.windows, key)
		}
		w.mu.Unlock()
	}
}