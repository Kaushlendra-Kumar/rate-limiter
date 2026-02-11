package limiter

// Limiter is the common interface for all rate limiting algorithms
type Limiter interface {
	Allow(key string) bool
	GetStatus(key string) Status
	Reset(key string)
}

// Status represents the current rate limit status
type Status struct {
	Allowed    bool
	Remaining  int64
	Total      int64
	ResetAt    int64 // Unix timestamp
	RetryAfter int64 // Seconds until next allowed request
}

// Algorithm represents the rate limiting algorithm type
type Algorithm string

const (
	TokenBucketAlgo   Algorithm = "token_bucket"
	LeakyBucketAlgo   Algorithm = "leaky_bucket"
	SlidingWindowAlgo Algorithm = "sliding_window"
)