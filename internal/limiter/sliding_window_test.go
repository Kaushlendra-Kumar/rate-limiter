package limiter

import (
	"testing"
	"time"
)

func TestSlidingWindow_Allow(t *testing.T) {
	sw := NewSlidingWindow(5, 1*time.Second)

	// Should allow first 5 requests
	for i := 0; i < 5; i++ {
		if !sw.Allow("test-key") {
			t.Errorf("Request %d should be allowed", i+1)
		}
	}

	// Should deny 6th request
	if sw.Allow("test-key") {
		t.Error("Request 6 should be denied")
	}

	// Wait for window to slide
	time.Sleep(1100 * time.Millisecond)

	// Should allow requests again
	if !sw.Allow("test-key") {
		t.Error("Request should be allowed after window slides")
	}
}

func TestSlidingWindow_GetStatus(t *testing.T) {
	sw := NewSlidingWindow(10, 1*time.Second)

	// Initially should have full capacity
	status := sw.GetStatus("test-key")
	if status.Remaining != 10 {
		t.Errorf("Expected 10 remaining, got %d", status.Remaining)
	}

	// After 3 requests
	for i := 0; i < 3; i++ {
		sw.Allow("test-key")
	}

	status = sw.GetStatus("test-key")
	if status.Remaining != 7 {
		t.Errorf("Expected 7 remaining, got %d", status.Remaining)
	}
}

func TestSlidingWindow_MultipleKeys(t *testing.T) {
	sw := NewSlidingWindow(5, 1*time.Second)

	// Different keys should have independent limits
	for i := 0; i < 5; i++ {
		if !sw.Allow("key1") {
			t.Error("key1 requests should be allowed")
		}
		if !sw.Allow("key2") {
			t.Error("key2 requests should be allowed")
		}
	}

	// Both should be at limit
	if sw.Allow("key1") {
		t.Error("key1 should be at limit")
	}
	if sw.Allow("key2") {
		t.Error("key2 should be at limit")
	}
}

func BenchmarkSlidingWindow_Allow(b *testing.B) {
	sw := NewSlidingWindow(1000000, 1*time.Minute)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		sw.Allow("bench-key")
	}
}