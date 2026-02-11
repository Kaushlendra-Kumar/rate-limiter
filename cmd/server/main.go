package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Kaushlendra-Kumar/rate-limiter/internal/auth"
	"github.com/Kaushlendra-Kumar/rate-limiter/internal/limiter"
	"github.com/Kaushlendra-Kumar/rate-limiter/internal/metrics"
	"github.com/Kaushlendra-Kumar/rate-limiter/internal/middleware"
	"github.com/Kaushlendra-Kumar/rate-limiter/internal/storage"
	"github.com/Kaushlendra-Kumar/rate-limiter/internal/webhook"
	"github.com/Kaushlendra-Kumar/rate-limiter/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func initializeStorage(cfg *config.Config) (interface{}, error) {
	if cfg.Redis.Enabled {
		log.Println("🔴 Initializing Redis storage...")
		redisStorage, err := storage.NewRedisStorage(
			cfg.Redis.Host,
			cfg.Redis.Port,
			cfg.Redis.Password,
			cfg.Redis.DB,
		)
		if err != nil {
			log.Printf("⚠️  Failed to connect to Redis: %v\n", err)
			log.Println("💾 Falling back to in-memory storage")
			return storage.NewMemoryStorage(), nil
		}
		log.Println("✅ Redis connected successfully")
		return redisStorage, nil
	}

	log.Println("💾 Using in-memory storage")
	return storage.NewMemoryStorage(), nil
}

func main() {
	// Load configuration
	configManager, err := config.NewConfigManager("configs/config.yaml")
	if err != nil {
		log.Printf("⚠️  Failed to load config file: %v, using defaults\n", err)
		configManager, _ = config.NewConfigManager("")
	}

	cfg := configManager.Get()

	// Watch for config changes (hot reload every 5 seconds)
	configManager.WatchForChanges(5 * time.Second)

	// Set Gin mode
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize storage
	storageBackend, err := initializeStorage(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// Initialize webhook dispatcher
	webhookConfig := webhook.WebhookConfig{
		URL:        "http://localhost:9000/webhook", // Configure this
		Secret:     "your-webhook-secret",
		Events:     []string{webhook.EventRateLimitExceeded},
		MaxRetries: 3,
		RetryDelay: 2 * time.Second,
	}
	webhookDispatcher := webhook.NewWebhookDispatcher(webhookConfig)
	webhookDispatcher.Start()
	log.Println("📤 Webhook dispatcher started")

	// Initialize components
	metricsCollector := metrics.NewMetrics()
	apiKeyValidator := auth.NewAPIKeyValidator()
	apiKeyValidator.LoadDefaultKeys()

	// Create rate limiters based on storage type
	var perIPLimiter *middleware.PerIPRateLimiter
	var perUserLimiter *middleware.PerUserRateLimiter

	if redisStorage, ok := storageBackend.(*storage.RedisStorage); ok {
		// Use Redis-based rate limiter for IP limiting
		log.Println("📊 Using Redis-based rate limiters")
		redisIPLimiter := limiter.NewRedisLimiter(
			redisStorage,
			cfg.RateLimit.IPLimit,
			time.Duration(cfg.RateLimit.IPWindow)*time.Second,
		)
		perIPLimiter = middleware.NewPerIPRateLimiterWithCustom(redisIPLimiter)
		perUserLimiter = middleware.NewPerUserRateLimiter(webhookDispatcher)
	} else {
		// Use in-memory rate limiters
		log.Println("📊 Using in-memory rate limiters")
		perIPLimiter = middleware.NewPerIPRateLimiter(
			cfg.RateLimit.IPLimit,
			time.Duration(cfg.RateLimit.IPWindow)*time.Second,
		)
		perUserLimiter = middleware.NewPerUserRateLimiter(webhookDispatcher)
	}

	// Setup router
	r := gin.Default()

	// Apply global IP rate limiting (optional)
	if cfg.RateLimit.EnablePerIP {
		r.Use(middleware.PerIPRateLimitMiddleware(perIPLimiter))
	}

	// Metrics middleware
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()

		userID, _ := c.Get("user_id")
		userIDStr, _ := userID.(string)
		ip := c.ClientIP()
		allowed := c.Writer.Status() != http.StatusTooManyRequests

		metricsCollector.RecordRequest(allowed, c.FullPath(), userIDStr, ip)

		// Log request
		log.Printf("[%s] %s %s - %d (%v)",
			c.Request.Method,
			c.FullPath(),
			ip,
			c.Writer.Status(),
			time.Since(start),
		)
	})

	// Public endpoints (no auth required)
	public := r.Group("/")
	{
		public.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "pong",
				"status":  "success",
			})
		})

		public.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "healthy",
				"service": "rate-limiter",
				"uptime":  time.Since(metricsCollector.StartTime).String(),
			})
		})

		public.GET("/metrics", func(c *gin.Context) {
			c.JSON(http.StatusOK, metricsCollector.GetStats())
		})

		public.GET("/metrics-prometheus", gin.WrapH(promhttp.Handler()))
	}

	// Protected endpoints (require API key)
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(apiKeyValidator))

	if cfg.RateLimit.EnablePerUser {
		protected.Use(middleware.PerUserRateLimitMiddleware(perUserLimiter))
	}

	{
		protected.GET("/data", func(c *gin.Context) {
			userInfo, _ := c.Get("user_info")
			c.JSON(http.StatusOK, gin.H{
				"message":   "Protected data",
				"user_info": userInfo,
				"timestamp": time.Now().Unix(),
			})
		})

		protected.GET("/profile", func(c *gin.Context) {
			username, _ := c.Get("username")
			tier, _ := c.Get("tier")
			c.JSON(http.StatusOK, gin.H{
				"username": username,
				"tier":     tier,
			})
		})
	}

	// Admin endpoints
	admin := r.Group("/admin")
	{
		admin.POST("/config/reload", func(c *gin.Context) {
			if err := configManager.Load(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to reload config",
				})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"message": "Config reloaded successfully",
			})
		})

		admin.GET("/config", func(c *gin.Context) {
			c.JSON(http.StatusOK, configManager.Get())
		})
	}

	// Print startup info
	printStartupBanner(cfg)

	log.Fatal(r.Run(fmt.Sprintf(":%s", cfg.Server.Port)))
}

func printStartupBanner(cfg *config.Config) {
	separator := "============================================================"

	fmt.Println("\n" + separator)
	fmt.Println("🚀 Advanced High-Performance Rate Limiter")
	fmt.Println(separator)
	fmt.Printf("📍 Server:            http://%s:%s\n", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("📊 Algorithm:         %s\n", cfg.RateLimit.Algorithm)
	fmt.Printf("🔐 Auth Enabled:      %v\n", cfg.Auth.Enabled)
	fmt.Printf("👤 Per-User Limits:   %v\n", cfg.RateLimit.EnablePerUser)
	fmt.Printf("🌐 Per-IP Limits:     %v (Limit: %d req/%ds)\n",
		cfg.RateLimit.EnablePerIP,
		cfg.RateLimit.IPLimit,
		cfg.RateLimit.IPWindow)

	fmt.Println("\n📍 Public Endpoints:")
	fmt.Println("   GET  /ping                - Test endpoint")
	fmt.Println("   GET  /health              - Health check")
	fmt.Println("   GET  /metrics             - Metrics & statistics")
	fmt.Println("   GET  /metrics-prometheus  - Prometheus metrics")

	fmt.Println("\n🔐 Protected Endpoints (require API key):")
	fmt.Println("   GET  /api/data      - Get protected data")
	fmt.Println("   GET  /api/profile   - Get user profile")

	fmt.Println("\n⚙️  Admin Endpoints:")
	fmt.Println("   POST /admin/config/reload - Hot reload configuration")
	fmt.Println("   GET  /admin/config        - View current config")

	fmt.Println("\n🔑 Test API Keys:")
	fmt.Println("   Free tier:       test-key-free-tier       (10 req/min)")
	fmt.Println("   Pro tier:        test-key-pro-tier        (100 req/min)")
	fmt.Println("   Enterprise tier: test-key-enterprise      (1000 req/min)")

	fmt.Println("\n💡 Usage Examples:")
	fmt.Println("   curl http://localhost:8080/ping")
	fmt.Println("   curl -H \"X-API-Key: test-key-pro-tier\" http://localhost:8080/api/data")
	fmt.Println(separator + "\n")
}