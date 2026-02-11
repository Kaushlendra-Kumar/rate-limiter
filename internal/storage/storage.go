package storage

import "time"

// Storage interface for storing rate limit data
type Storage interface {
	Get(key string) (interface{}, error)
	Set(key string, value interface{}, ttl time.Duration) error
	Delete(key string) error
	Exists(key string) (bool, error)
	Increment(key string, ttl time.Duration) (int64, error)
}