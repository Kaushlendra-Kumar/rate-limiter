package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Event types
const (
	EventRateLimitExceeded = "rate_limit.exceeded"
	EventRateLimitWarning  = "rate_limit.warning"
	EventAuthFailure       = "auth.failure"
)

// WebhookEvent represents a webhook event
type WebhookEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// WebhookConfig represents webhook configuration
type WebhookConfig struct {
	URL         string
	Secret      string
	Events      []string
	MaxRetries  int
	RetryDelay  time.Duration
}

// WebhookDispatcher handles webhook delivery
type WebhookDispatcher struct {
	config  WebhookConfig
	client  *http.Client
	queue   chan WebhookEvent
}

// NewWebhookDispatcher creates a new webhook dispatcher
func NewWebhookDispatcher(config WebhookConfig) *WebhookDispatcher {
	return &WebhookDispatcher{
		config: config,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		queue: make(chan WebhookEvent, 100),
	}
}

// Start begins processing webhook events
func (wd *WebhookDispatcher) Start() {
	go func() {
		for event := range wd.queue {
			wd.sendWebhook(event)
		}
	}()
}

// Dispatch queues a webhook event for delivery
func (wd *WebhookDispatcher) Dispatch(eventType string, data map[string]interface{}) {
	// Check if this event type is enabled
	if !wd.isEventEnabled(eventType) {
		return
	}

	event := WebhookEvent{
		ID:        generateEventID(),
		Type:      eventType,
		Timestamp: time.Now().Unix(),
		Data:      data,
	}

	select {
	case wd.queue <- event:
		log.Printf("📤 Webhook queued: %s", eventType)
	default:
		log.Printf("⚠️  Webhook queue full, dropping event: %s", eventType)
	}
}

// sendWebhook delivers the webhook with retry logic
func (wd *WebhookDispatcher) sendWebhook(event WebhookEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("❌ Failed to marshal webhook: %v", err)
		return
	}

	signature := wd.generateSignature(payload)

	for attempt := 0; attempt <= wd.config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := wd.config.RetryDelay * time.Duration(1<<uint(attempt-1))
			log.Printf("🔄 Retrying webhook (attempt %d/%d) after %v", attempt, wd.config.MaxRetries, delay)
			time.Sleep(delay)
		}

		req, err := http.NewRequest("POST", wd.config.URL, bytes.NewBuffer(payload))
		if err != nil {
			log.Printf("❌ Failed to create webhook request: %v", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Webhook-Signature", signature)
		req.Header.Set("X-Webhook-Event", event.Type)
		req.Header.Set("X-Webhook-ID", event.ID)

		resp, err := wd.client.Do(req)
		if err != nil {
			log.Printf("❌ Webhook delivery failed: %v", err)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			log.Printf("✅ Webhook delivered successfully: %s (attempt %d)", event.Type, attempt+1)
			return
		}

		log.Printf("⚠️  Webhook returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("❌ Webhook delivery failed after %d attempts: %s", wd.config.MaxRetries+1, event.Type)
}

// generateSignature creates HMAC signature for webhook
func (wd *WebhookDispatcher) generateSignature(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(wd.config.Secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// isEventEnabled checks if event type is enabled
func (wd *WebhookDispatcher) isEventEnabled(eventType string) bool {
	if len(wd.config.Events) == 0 {
		return true // All events enabled if none specified
	}

	for _, e := range wd.config.Events {
		if e == eventType {
			return true
		}
	}
	return false
}

// generateEventID generates a unique event ID
func generateEventID() string {
	return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}

// VerifySignature verifies webhook signature
func VerifySignature(payload []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}