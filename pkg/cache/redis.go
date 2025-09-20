package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache provides a Redis-based cache implementation
type RedisCache struct {
	client *redis.Client
	config RedisCacheConfig
	stats  CacheStats
}

// RedisCacheConfig configures the Redis cache
type RedisCacheConfig struct {
	Address         string
	Password        string
	Database        int
	MaxSize         int64
	DefaultTTL      time.Duration
	PoolSize        int
	MinIdleConns    int
	MaxRetries      int
	RetryDelay      time.Duration
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	PoolTimeout     time.Duration
	IdleTimeout     time.Duration
	KeyPrefix       string
	Compression     bool
	Serialization   SerializationType
}

// SerializationType defines serialization methods
type SerializationType int

const (
	SerializationJSON SerializationType = iota
	SerializationGOB
	SerializationMsgPack
)

// CacheValue represents a value stored in Redis with metadata
type CacheValue struct {
	Data       interface{} `json:"data"`
	CreatedAt  time.Time   `json:"created_at"`
	AccessedAt time.Time   `json:"accessed_at"`
	HitCount   int64       `json:"hit_count"`
	Size       int64       `json:"size"`
}

// NewRedisCache creates a new Redis cache
func NewRedisCache(config RedisCacheConfig) *RedisCache {
	opts := &redis.Options{
		Addr:         config.Address,
		Password:     config.Password,
		DB:           config.Database,
		PoolSize:     config.PoolSize,
		MinIdleConns: config.MinIdleConns,
		MaxRetries:   config.MaxRetries,
		RetryDelayFunc: func(retry int, err error) time.Duration {
			return config.RetryDelay * time.Duration(retry)
		},
		DialTimeout:  config.DialTimeout,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
		PoolTimeout:  config.PoolTimeout,
		IdleTimeout:  config.IdleTimeout,
	}

	client := redis.NewClient(opts)

	return &RedisCache{
		client: client,
		config: config,
		stats: CacheStats{
			LastUpdated: time.Now(),
		},
	}
}

// Get retrieves a value from Redis
func (rc *RedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	start := time.Now()
	defer func() {
		rc.updateLatency(time.Since(start))
	}()

	fullKey := rc.buildKey(key)

	// Get the value from Redis
	result, err := rc.client.Get(ctx, fullKey).Result()
	if err != nil {
		if err == redis.Nil {
			rc.recordMiss()
			return nil, NewCacheError("key not found", "KEY_NOT_FOUND", key)
		}
		return nil, fmt.Errorf("redis get error: %w", err)
	}

	// Deserialize the value
	var cacheValue CacheValue
	if err := rc.deserialize([]byte(result), &cacheValue); err != nil {
		return nil, fmt.Errorf("deserialization error: %w", err)
	}

	// Update access metadata
	cacheValue.AccessedAt = time.Now()
	cacheValue.HitCount++

	// Store back with updated metadata (fire and forget)
	go func() {
		data, _ := rc.serialize(cacheValue)
		rc.client.Set(context.Background(), fullKey, data, 0)
	}()

	rc.recordHit()
	return cacheValue.Data, nil
}

// Set stores a value in Redis
func (rc *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl == 0 {
		ttl = rc.config.DefaultTTL
	}

	fullKey := rc.buildKey(key)
	size := rc.estimateSize(value)

	cacheValue := CacheValue{
		Data:       value,
		CreatedAt:  time.Now(),
		AccessedAt: time.Now(),
		HitCount:   0,
		Size:       size,
	}

	// Serialize the value
	data, err := rc.serialize(cacheValue)
	if err != nil {
		return fmt.Errorf("serialization error: %w", err)
	}

	// Store in Redis
	if err := rc.client.Set(ctx, fullKey, data, ttl).Err(); err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	rc.stats.Sets++
	return nil
}

// Delete removes a value from Redis
func (rc *RedisCache) Delete(ctx context.Context, key string) error {
	fullKey := rc.buildKey(key)

	result, err := rc.client.Del(ctx, fullKey).Result()
	if err != nil {
		return fmt.Errorf("redis delete error: %w", err)
	}

	if result > 0 {
		rc.stats.Deletes++
	}

	return nil
}

// Clear removes all cache entries (with prefix)
func (rc *RedisCache) Clear(ctx context.Context) error {
	pattern := rc.buildKey("*")

	// Use SCAN to find all keys with our prefix
	iter := rc.client.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("redis scan error: %w", err)
	}

	// Delete all found keys in batches
	if len(keys) > 0 {
		pipe := rc.client.Pipeline()
		for _, key := range keys {
			pipe.Del(ctx, key)
		}

		if _, err := pipe.Exec(ctx); err != nil {
			return fmt.Errorf("redis pipeline delete error: %w", err)
		}
	}

	return nil
}

// Exists checks if a key exists in Redis
func (rc *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	fullKey := rc.buildKey(key)

	result, err := rc.client.Exists(ctx, fullKey).Result()
	if err != nil {
		return false, fmt.Errorf("redis exists error: %w", err)
	}

	return result > 0, nil
}

// TTL returns the time to live for a key
func (rc *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	fullKey := rc.buildKey(key)

	ttl, err := rc.client.TTL(ctx, fullKey).Result()
	if err != nil {
		return 0, fmt.Errorf("redis ttl error: %w", err)
	}

	if ttl == -2 {
		return 0, NewCacheError("key not found", "KEY_NOT_FOUND", key)
	}

	if ttl == -1 {
		// Key exists but has no TTL
		return 0, nil
	}

	return ttl, nil
}

// GetStats returns cache statistics
func (rc *RedisCache) GetStats() CacheStats {
	// Get Redis info for additional stats
	info, err := rc.client.Info(context.Background(), "memory").Result()
	if err == nil {
		// Parse memory usage from info (simplified)
		rc.stats.Size = rc.parseMemoryUsage(info)
	}

	// Get keyspace info for item count
	keyspaceInfo, err := rc.client.Info(context.Background(), "keyspace").Result()
	if err == nil {
		rc.stats.ItemCount = rc.parseKeyCount(keyspaceInfo)
	}

	stats := rc.stats
	totalRequests := stats.Hits + stats.Misses
	if totalRequests > 0 {
		stats.HitRate = float64(stats.Hits) / float64(totalRequests)
	}
	stats.LastUpdated = time.Now()

	return stats
}

// Health checks Redis connection health
func (rc *RedisCache) Health(ctx context.Context) error {
	return rc.client.Ping(ctx).Err()
}

// Close closes the Redis connection
func (rc *RedisCache) Close() error {
	return rc.client.Close()
}

// Bulk operations

// SetMultiple sets multiple key-value pairs
func (rc *RedisCache) SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	if ttl == 0 {
		ttl = rc.config.DefaultTTL
	}

	pipe := rc.client.Pipeline()

	for key, value := range items {
		fullKey := rc.buildKey(key)
		size := rc.estimateSize(value)

		cacheValue := CacheValue{
			Data:       value,
			CreatedAt:  time.Now(),
			AccessedAt: time.Now(),
			HitCount:   0,
			Size:       size,
		}

		data, err := rc.serialize(cacheValue)
		if err != nil {
			return fmt.Errorf("serialization error for key %s: %w", key, err)
		}

		pipe.Set(ctx, fullKey, data, ttl)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("redis pipeline set error: %w", err)
	}

	rc.stats.Sets += int64(len(items))
	return nil
}

// GetMultiple gets multiple values by keys
func (rc *RedisCache) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	pipe := rc.client.Pipeline()
	cmds := make(map[string]*redis.StringCmd)

	for _, key := range keys {
		fullKey := rc.buildKey(key)
		cmds[key] = pipe.Get(ctx, fullKey)
	}

	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return nil, fmt.Errorf("redis pipeline get error: %w", err)
	}

	result := make(map[string]interface{})

	for key, cmd := range cmds {
		val, err := cmd.Result()
		if err != nil {
			if err == redis.Nil {
				rc.recordMiss()
				continue
			}
			return nil, fmt.Errorf("redis get error for key %s: %w", key, err)
		}

		var cacheValue CacheValue
		if err := rc.deserialize([]byte(val), &cacheValue); err != nil {
			return nil, fmt.Errorf("deserialization error for key %s: %w", key, err)
		}

		result[key] = cacheValue.Data
		rc.recordHit()
	}

	return result, nil
}

// Helper methods

// buildKey builds the full Redis key with prefix
func (rc *RedisCache) buildKey(key string) string {
	if rc.config.KeyPrefix != "" {
		return fmt.Sprintf("%s:%s", rc.config.KeyPrefix, key)
	}
	return key
}

// serialize serializes a value based on the configuration
func (rc *RedisCache) serialize(value interface{}) ([]byte, error) {
	switch rc.config.Serialization {
	case SerializationJSON:
		return json.Marshal(value)
	case SerializationGOB:
		// GOB serialization would be implemented here
		return json.Marshal(value) // Fallback to JSON for now
	case SerializationMsgPack:
		// MessagePack serialization would be implemented here
		return json.Marshal(value) // Fallback to JSON for now
	default:
		return json.Marshal(value)
	}
}

// deserialize deserializes a value based on the configuration
func (rc *RedisCache) deserialize(data []byte, target interface{}) error {
	switch rc.config.Serialization {
	case SerializationJSON:
		return json.Unmarshal(data, target)
	case SerializationGOB:
		// GOB deserialization would be implemented here
		return json.Unmarshal(data, target) // Fallback to JSON for now
	case SerializationMsgPack:
		// MessagePack deserialization would be implemented here
		return json.Unmarshal(data, target) // Fallback to JSON for now
	default:
		return json.Unmarshal(data, target)
	}
}

// estimateSize estimates the size of a value in bytes
func (rc *RedisCache) estimateSize(value interface{}) int64 {
	data, err := rc.serialize(value)
	if err != nil {
		return 256 // Default estimate
	}
	return int64(len(data))
}

// parseMemoryUsage parses memory usage from Redis INFO
func (rc *RedisCache) parseMemoryUsage(info string) int64 {
	// Simplified parsing - in production, you'd parse the actual INFO output
	return 0
}

// parseKeyCount parses key count from Redis KEYSPACE info
func (rc *RedisCache) parseKeyCount(info string) int64 {
	// Simplified parsing - in production, you'd parse the actual KEYSPACE output
	return 0
}

// recordHit increments hit count
func (rc *RedisCache) recordHit() {
	rc.stats.Hits++
}

// recordMiss increments miss count
func (rc *RedisCache) recordMiss() {
	rc.stats.Misses++
}

// updateLatency updates average latency
func (rc *RedisCache) updateLatency(duration time.Duration) {
	if rc.stats.AverageLatency == 0 {
		rc.stats.AverageLatency = duration
	} else {
		rc.stats.AverageLatency = (rc.stats.AverageLatency + duration) / 2
	}
}

// DefaultRedisCacheConfig returns a default Redis cache configuration
func DefaultRedisCacheConfig() RedisCacheConfig {
	return RedisCacheConfig{
		Address:       "localhost:6379",
		Password:      "",
		Database:      0,
		MaxSize:       1024 * 1024 * 1024, // 1GB
		DefaultTTL:    1 * time.Hour,
		PoolSize:      10,
		MinIdleConns:  5,
		MaxRetries:    3,
		RetryDelay:    100 * time.Millisecond,
		DialTimeout:   5 * time.Second,
		ReadTimeout:   3 * time.Second,
		WriteTimeout:  3 * time.Second,
		PoolTimeout:   4 * time.Second,
		IdleTimeout:   5 * time.Minute,
		KeyPrefix:     "imagehoarder",
		Compression:   false,
		Serialization: SerializationJSON,
	}
}