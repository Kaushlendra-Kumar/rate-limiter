package storage

import (
	"sync"
	"time"
)

type item struct {
	value      interface{}
	expiration time.Time
}

// MemoryStorage implements in-memory storage
type MemoryStorage struct {
	data    map[string]item
	mu      sync.RWMutex
	cleanup *time.Ticker
}

// NewMemoryStorage creates a new memory storage
func NewMemoryStorage() *MemoryStorage {
	ms := &MemoryStorage{
		data:    make(map[string]item),
		cleanup: time.NewTicker(1 * time.Minute),
	}

	go ms.startCleanup()
	return ms
}

func (ms *MemoryStorage) Get(key string) (interface{}, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	item, exists := ms.data[key]
	if !exists {
		return nil, nil
	}

	if time.Now().After(item.expiration) {
		return nil, nil
	}

	return item.value, nil
}

func (ms *MemoryStorage) Set(key string, value interface{}, ttl time.Duration) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	expiration := time.Now().Add(ttl)
	ms.data[key] = item{
		value:      value,
		expiration: expiration,
	}

	return nil
}

func (ms *MemoryStorage) Delete(key string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	delete(ms.data, key)
	return nil
}

func (ms *MemoryStorage) Exists(key string) (bool, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	item, exists := ms.data[key]
	if !exists {
		return false, nil
	}

	return time.Now().Before(item.expiration), nil
}

func (ms *MemoryStorage) Increment(key string, ttl time.Duration) (int64, error) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	existingItem, exists := ms.data[key]
	var newValue int64 = 1

	if exists && time.Now().Before(existingItem.expiration) {
		if val, ok := existingItem.value.(int64); ok {
			newValue = val + 1
		}
	}

	ms.data[key] = item{
		value:      newValue,
		expiration: time.Now().Add(ttl),
	}

	return newValue, nil
}

func (ms *MemoryStorage) startCleanup() {
	for range ms.cleanup.C {
		ms.mu.Lock()
		now := time.Now()
		for key, item := range ms.data {
			if now.After(item.expiration) {
				delete(ms.data, key)
			}
		}
		ms.mu.Unlock()
	}
}