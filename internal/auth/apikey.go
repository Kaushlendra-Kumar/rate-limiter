package auth

import (
	"crypto/subtle"
	"errors"
)

var (
	ErrInvalidAPIKey = errors.New("invalid API key")
	ErrMissingAPIKey = errors.New("missing API key")
)

// APIKeyValidator validates API keys
type APIKeyValidator struct {
	keys map[string]UserInfo
}

// UserInfo contains user information
type UserInfo struct {
	UserID   string
	Username string
	Tier     string // "free", "pro", "enterprise"
}

// NewAPIKeyValidator creates a new API key validator
func NewAPIKeyValidator() *APIKeyValidator {
	return &APIKeyValidator{
		keys: make(map[string]UserInfo),
	}
}

// AddKey adds an API key
func (v *APIKeyValidator) AddKey(apiKey string, info UserInfo) {
	v.keys[apiKey] = info
}

// Validate validates an API key
func (v *APIKeyValidator) Validate(apiKey string) (UserInfo, error) {
	if apiKey == "" {
		return UserInfo{}, ErrMissingAPIKey
	}

	for key, info := range v.keys {
		if subtle.ConstantTimeCompare([]byte(key), []byte(apiKey)) == 1 {
			return info, nil
		}
	}

	return UserInfo{}, ErrInvalidAPIKey
}

// LoadDefaultKeys loads some default API keys for testing
func (v *APIKeyValidator) LoadDefaultKeys() {
	v.AddKey("test-key-free-tier", UserInfo{
		UserID:   "user1",
		Username: "free_user",
		Tier:     "free",
	})
	v.AddKey("test-key-pro-tier", UserInfo{
		UserID:   "user2",
		Username: "pro_user",
		Tier:     "pro",
	})
	v.AddKey("test-key-enterprise", UserInfo{
		UserID:   "user3",
		Username: "enterprise_user",
		Tier:     "enterprise",
	})
}