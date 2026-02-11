package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/geo"
	"github.com/gin-gonic/gin"
)

// GeoBlockMiddleware blocks requests from specific countries
func GeoBlockMiddleware(geoService *geo.GeoIPService, blockedCountries []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := getClientIP(c)

		if geoService.IsBlocked(ip, blockedCountries) {
			loc, _ := geoService.Lookup(ip)
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "Geographic restriction",
				"message": "Access from your country is not allowed",
				"country": loc.Country,
			})
			c.Abort()
			return
		}

		// Add geo info to context
		loc, _ := geoService.Lookup(ip)
		if loc != nil {
			c.Set("country", loc.Country)
			c.Set("country_code", loc.CountryCode)
			c.Set("city", loc.City)
		}

		c.Next()
	}
}

// GeoRateLimitMiddleware applies country-specific rate limits
func GeoRateLimitMiddleware(geoService *geo.GeoIPService, countryLimits map[string]int64) gin.HandlerFunc {
	limiters := make(map[string]*PerIPRateLimiter)

	return func(c *gin.Context) {
		ip := getClientIP(c)
		loc, _ := geoService.Lookup(ip)

		if loc != nil && loc.CountryCode != "XX" {
			limit, exists := countryLimits[loc.CountryCode]
			if !exists {
				limit = 1000 // Default limit
			}

			// Get or create limiter for this country
			key := "geo:" + loc.CountryCode
			if _, exists := limiters[key]; !exists {
				limiters[key] = NewPerIPRateLimiter(limit, 60*time.Second)
			}

			// Apply rate limit
			limiter := limiters[key]
			ipKey := fmt.Sprintf("%s:%s", loc.CountryCode, ip)
			
			if !limiter.limiter.Allow(ipKey) {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "Rate limit exceeded",
					"message": "Country rate limit exceeded",
					"country": loc.Country,
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}