package config

// Config holds the application configuration
type Config struct {
	Server    ServerConfig          `yaml:"server"`
	RateLimit RateLimitConfig       `yaml:"rate_limit"`
	Redis     RedisConfig           `yaml:"redis"`
	Auth      AuthConfig            `yaml:"auth"`
	Tiers     map[string]TierConfig `yaml:"tiers"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
	Mode string `yaml:"mode"` // "debug" or "release"
}

type RateLimitConfig struct {
	DefaultLimit  int64  `yaml:"default_limit"`
	DefaultWindow int64  `yaml:"default_window"` // seconds
	Algorithm     string `yaml:"algorithm"`      // "token_bucket", "leaky_bucket", "sliding_window"
	IPLimit       int64  `yaml:"ip_limit"`
	IPWindow      int64  `yaml:"ip_window"`
	EnablePerUser bool   `yaml:"enable_per_user"`
	EnablePerIP   bool   `yaml:"enable_per_ip"`
}

type RedisConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`
}

type AuthConfig struct {
	Enabled     bool     `yaml:"enabled"`
	RequireAuth bool     `yaml:"require_auth"`
	APIKeys     []string `yaml:"api_keys"`
}

type TierConfig struct {
	Limit      int64  `yaml:"limit"`
	WindowSize int64  `yaml:"window_size"`
	Algorithm  string `yaml:"algorithm"`
}

// Default returns default configuration
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Port: "8080",
			Host: "0.0.0.0",
			Mode: "debug",
		},
		RateLimit: RateLimitConfig{
			DefaultLimit:  100,
			DefaultWindow: 60,
			Algorithm:     "sliding_window",
			IPLimit:       1000,
			IPWindow:      60,
			EnablePerUser: true,
			EnablePerIP:   true,
		},
		Redis: RedisConfig{
			Enabled:  false,
			Host:     "localhost",
			Port:     "6379",
			DB:       0,
			PoolSize: 10,
		},
		Auth: AuthConfig{
			Enabled:     true,
			RequireAuth: false,
		},
		Tiers: map[string]TierConfig{
			"free": {
				Limit:      10,
				WindowSize: 60,
				Algorithm:  "sliding_window",
			},
			"pro": {
				Limit:      100,
				WindowSize: 60,
				Algorithm:  "sliding_window",
			},
			"enterprise": {
				Limit:      1000,
				WindowSize: 60,
				Algorithm:  "token_bucket",
			},
		},
	}
}