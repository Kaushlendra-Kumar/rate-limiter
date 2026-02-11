package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

// Metrics collects rate limiter metrics
type Metrics struct {
	TotalRequests      int64
	AllowedRequests    int64
	BlockedRequests    int64
	RequestsByEndpoint map[string]int64
	RequestsByUser     map[string]int64
	RequestsByIP       map[string]int64
	mu                 sync.RWMutex
	StartTime          time.Time
}

// NewMetrics creates a new metrics collector
func NewMetrics() *Metrics {
	return &Metrics{
		RequestsByEndpoint: make(map[string]int64),
		RequestsByUser:     make(map[string]int64),
		RequestsByIP:       make(map[string]int64),
		StartTime:          time.Now(),
	}
}

// RecordRequest records a request
func (m *Metrics) RecordRequest(allowed bool, endpoint, userID, ip string) {
	atomic.AddInt64(&m.TotalRequests, 1)

	if allowed {
		atomic.AddInt64(&m.AllowedRequests, 1)
	} else {
		atomic.AddInt64(&m.BlockedRequests, 1)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.RequestsByEndpoint[endpoint]++
	if userID != "" {
		m.RequestsByUser[userID]++
	}
	if ip != "" {
		m.RequestsByIP[ip]++
	}
}

// GetStats returns current statistics
func (m *Metrics) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	uptime := time.Since(m.StartTime).Seconds()
	total := atomic.LoadInt64(&m.TotalRequests)
	allowed := atomic.LoadInt64(&m.AllowedRequests)
	blocked := atomic.LoadInt64(&m.BlockedRequests)

	blockRate := float64(0)
	if total > 0 {
		blockRate = float64(blocked) / float64(total) * 100
	}

	return map[string]interface{}{
		"total_requests":   total,
		"allowed_requests": allowed,
		"blocked_requests": blocked,
		"block_rate":       blockRate,
		"requests_per_sec": float64(total) / uptime,
		"uptime_seconds":   uptime,
		"top_endpoints":    getTop(m.RequestsByEndpoint, 5),
		"top_users":        getTop(m.RequestsByUser, 5),
		"top_ips":          getTop(m.RequestsByIP, 5),
	}
}

func getTop(m map[string]int64, n int) []map[string]interface{} {
	type kv struct {
		Key   string
		Value int64
	}

	var pairs []kv
	for k, v := range m {
		pairs = append(pairs, kv{k, v})
	}

	// Simple bubble sort
	for i := 0; i < len(pairs)-1; i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[j].Value > pairs[i].Value {
				pairs[i], pairs[j] = pairs[j], pairs[i]
			}
		}
	}

	result := make([]map[string]interface{}, 0)
	for i := 0; i < n && i < len(pairs); i++ {
		result = append(result, map[string]interface{}{
			"key":   pairs[i].Key,
			"count": pairs[i].Value,
		})
	}

	return result
}