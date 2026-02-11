package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStorage implements Redis-based storage
type RedisStorage struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisStorage creates a new Redis storage
func NewRedisStorage(host, port, password string, db int) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", host, port),
		Password:     password,
		DB:           db,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	ctx := context.Background()

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStorage{
		client: client,
		ctx:    ctx,
	}, nil
}

func (rs *RedisStorage) Get(key string) (interface{}, error) {
	val, err := rs.client.Get(rs.ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return val, nil
}

func (rs *RedisStorage) Set(key string, value interface{}, ttl time.Duration) error {
	return rs.client.Set(rs.ctx, key, value, ttl).Err()
}

func (rs *RedisStorage) Delete(key string) error {
	return rs.client.Del(rs.ctx, key).Err()
}

func (rs *RedisStorage) Exists(key string) (bool, error) {
	count, err := rs.client.Exists(rs.ctx, key).Result()
	return count > 0, err
}

func (rs *RedisStorage) Increment(key string, ttl time.Duration) (int64, error) {
	pipe := rs.client.Pipeline()
	incr := pipe.Incr(rs.ctx, key)
	pipe.Expire(rs.ctx, key, ttl)
	
	if _, err := pipe.Exec(rs.ctx); err != nil {
		return 0, err
	}
	
	return incr.Val(), nil
}

// Close closes the Redis connection
func (rs *RedisStorage) Close() error {
	return rs.client.Close()
}