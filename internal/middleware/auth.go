package middleware

import (
	"net/http"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/auth"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates API keys
func AuthMiddleware(validator *auth.APIKeyValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to get API key from header
		apiKey := c.GetHeader("X-API-Key")

		// Also check Authorization header
		if apiKey == "" {
			apiKey = c.GetHeader("Authorization")
			if len(apiKey) > 7 && apiKey[:7] == "Bearer " {
				apiKey = apiKey[7:]
			}
		}

		// Validate API key
		userInfo, err := validator.Validate(apiKey)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": err.Error(),
			})
			c.Abort()
			return
		}

		// Store user info in context
		c.Set("user_id", userInfo.UserID)
		c.Set("username", userInfo.Username)
		c.Set("tier", userInfo.Tier)
		c.Set("user_info", userInfo)

		c.Next()
	}
}

// OptionalAuthMiddleware makes auth optional
func OptionalAuthMiddleware(validator *auth.APIKeyValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = c.GetHeader("Authorization")
			if len(apiKey) > 7 && apiKey[:7] == "Bearer " {
				apiKey = apiKey[7:]
			}
		}

		if apiKey != "" {
			userInfo, err := validator.Validate(apiKey)
			if err == nil {
				c.Set("user_id", userInfo.UserID)
				c.Set("username", userInfo.Username)
				c.Set("tier", userInfo.Tier)
				c.Set("user_info", userInfo)
			}
		}

		c.Next()
	}
}