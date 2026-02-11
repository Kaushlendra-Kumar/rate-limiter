package config

import (
	"log"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// ConfigManager manages configuration with hot reload
type ConfigManager struct {
	config     *Config
	configPath string
	mu         sync.RWMutex
	callbacks  []func(*Config)
}

// NewConfigManager creates a new config manager
func NewConfigManager(configPath string) (*ConfigManager, error) {
	cm := &ConfigManager{
		configPath: configPath,
		callbacks:  make([]func(*Config), 0),
	}

	if err := cm.Load(); err != nil {
		return nil, err
	}

	return cm, nil
}

// Load loads configuration from file
func (cm *ConfigManager) Load() error {
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		// If file doesn't exist, use defaults
		if os.IsNotExist(err) {
			cm.mu.Lock()
			cm.config = Default()
			cm.mu.Unlock()
			return nil
		}
		return err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return err
	}

	cm.mu.Lock()
	cm.config = &cfg
	cm.mu.Unlock()

	// Trigger callbacks
	cm.triggerCallbacks()

	return nil
}

// Get returns current configuration
func (cm *ConfigManager) Get() *Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config
}

// OnReload registers a callback for config reload
func (cm *ConfigManager) OnReload(callback func(*Config)) {
	cm.callbacks = append(cm.callbacks, callback)
}

// WatchForChanges watches for config file changes
func (cm *ConfigManager) WatchForChanges(interval time.Duration) {
	ticker := time.NewTicker(interval)
	lastModTime := time.Time{}

	go func() {
		for range ticker.C {
			stat, err := os.Stat(cm.configPath)
			if err != nil {
				continue
			}

			if stat.ModTime().After(lastModTime) {
				lastModTime = stat.ModTime()
				log.Println("📝 Config file changed, reloading...")

				if err := cm.Load(); err != nil {
					log.Printf("❌ Failed to reload config: %v\n", err)
				} else {
					log.Println("✅ Config reloaded successfully")
				}
			}
		}
	}()
}

func (cm *ConfigManager) triggerCallbacks() {
	for _, callback := range cm.callbacks {
		callback(cm.config)
	}
}