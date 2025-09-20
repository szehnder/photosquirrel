package cache

import (
	"context"
	"sync"
	"time"
)

// MemoryCache provides an in-memory cache implementation
type MemoryCache struct {
	items   map[string]*MemoryCacheItem
	config  MemoryCacheConfig
	stats   CacheStats
	mutex   sync.RWMutex
	ticker  *time.Ticker
	done    chan bool
}

// MemoryCacheItem represents a cached item with metadata
type MemoryCacheItem struct {
	Value      interface{}
	ExpiresAt  time.Time
	AccessedAt time.Time
	CreatedAt  time.Time
	HitCount   int64
	Size       int64
}

// MemoryCacheConfig configures the memory cache
type MemoryCacheConfig struct {
	MaxSize         int64
	MaxItems        int64
	DefaultTTL      time.Duration
	CleanupInterval time.Duration
	EvictionPolicy  EvictionPolicy
}

// EvictionPolicy defines cache eviction strategies
type EvictionPolicy int

const (
	EvictionLRU EvictionPolicy = iota // Least Recently Used
	EvictionLFU                       // Least Frequently Used
	EvictionTTL                       // Time To Live based
	EvictionRandom                    // Random eviction
)

// NewMemoryCache creates a new memory cache
func NewMemoryCache(config MemoryCacheConfig) *MemoryCache {
	cache := &MemoryCache{
		items:  make(map[string]*MemoryCacheItem),
		config: config,
		stats: CacheStats{
			LastUpdated: time.Now(),
		},
		done: make(chan bool),
	}

	// Start cleanup routine
	if config.CleanupInterval > 0 {
		cache.ticker = time.NewTicker(config.CleanupInterval)
		go cache.cleanupRoutine()
	}

	return cache
}

// Get retrieves a value from the cache
func (mc *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	start := time.Now()
	defer func() {
		mc.updateLatency(time.Since(start))
	}()

	mc.mutex.RLock()
	item, exists := mc.items[key]
	mc.mutex.RUnlock()

	if !exists {
		mc.recordMiss()
		return nil, NewCacheError("key not found", "KEY_NOT_FOUND", key)
	}

	// Check expiration
	if time.Now().After(item.ExpiresAt) {
		mc.mutex.Lock()
		delete(mc.items, key)
		mc.mutex.Unlock()
		mc.recordMiss()
		return nil, NewCacheError("key expired", "KEY_EXPIRED", key)
	}

	// Update access metadata
	mc.mutex.Lock()
	item.AccessedAt = time.Now()
	item.HitCount++
	mc.mutex.Unlock()

	mc.recordHit()
	return item.Value, nil
}

// Set stores a value in the cache
func (mc *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl == 0 {
		ttl = mc.config.DefaultTTL
	}

	size := mc.estimateSize(value)

	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	// Check if we need to evict items
	if mc.needsEviction(size) {
		mc.evictItems(size)
	}

	now := time.Now()
	item := &MemoryCacheItem{
		Value:      value,
		ExpiresAt:  now.Add(ttl),
		AccessedAt: now,
		CreatedAt:  now,
		HitCount:   0,
		Size:       size,
	}

	mc.items[key] = item
	mc.stats.Sets++
	mc.stats.Size += size
	mc.stats.ItemCount++

	return nil
}

// Delete removes a value from the cache
func (mc *MemoryCache) Delete(ctx context.Context, key string) error {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	if item, exists := mc.items[key]; exists {
		delete(mc.items, key)
		mc.stats.Deletes++
		mc.stats.Size -= item.Size
		mc.stats.ItemCount--
	}

	return nil
}

// Clear removes all items from the cache
func (mc *MemoryCache) Clear(ctx context.Context) error {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.items = make(map[string]*MemoryCacheItem)
	mc.stats.Size = 0
	mc.stats.ItemCount = 0

	return nil
}

// Exists checks if a key exists in the cache
func (mc *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	mc.mutex.RLock()
	item, exists := mc.items[key]
	mc.mutex.RUnlock()

	if !exists {
		return false, nil
	}

	// Check expiration
	if time.Now().After(item.ExpiresAt) {
		mc.mutex.Lock()
		delete(mc.items, key)
		mc.mutex.Unlock()
		return false, nil
	}

	return true, nil
}

// TTL returns the time to live for a key
func (mc *MemoryCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	mc.mutex.RLock()
	item, exists := mc.items[key]
	mc.mutex.RUnlock()

	if !exists {
		return 0, NewCacheError("key not found", "KEY_NOT_FOUND", key)
	}

	ttl := time.Until(item.ExpiresAt)
	if ttl < 0 {
		// Key has expired
		mc.mutex.Lock()
		delete(mc.items, key)
		mc.mutex.Unlock()
		return 0, NewCacheError("key expired", "KEY_EXPIRED", key)
	}

	return ttl, nil
}

// GetStats returns cache statistics
func (mc *MemoryCache) GetStats() CacheStats {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	stats := mc.stats
	totalRequests := stats.Hits + stats.Misses
	if totalRequests > 0 {
		stats.HitRate = float64(stats.Hits) / float64(totalRequests)
	}
	stats.LastUpdated = time.Now()

	return stats
}

// Close shuts down the cache
func (mc *MemoryCache) Close() error {
	if mc.ticker != nil {
		mc.ticker.Stop()
	}
	close(mc.done)
	return nil
}

// Helper methods

// cleanupRoutine removes expired items periodically
func (mc *MemoryCache) cleanupRoutine() {
	for {
		select {
		case <-mc.ticker.C:
			mc.cleanupExpired()
		case <-mc.done:
			return
		}
	}
}

// cleanupExpired removes all expired items
func (mc *MemoryCache) cleanupExpired() {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	now := time.Now()
	for key, item := range mc.items {
		if now.After(item.ExpiresAt) {
			delete(mc.items, key)
			mc.stats.Size -= item.Size
			mc.stats.ItemCount--
		}
	}
}

// needsEviction determines if eviction is needed
func (mc *MemoryCache) needsEviction(newItemSize int64) bool {
	if mc.config.MaxItems > 0 && mc.stats.ItemCount >= mc.config.MaxItems {
		return true
	}
	if mc.config.MaxSize > 0 && (mc.stats.Size+newItemSize) > mc.config.MaxSize {
		return true
	}
	return false
}

// evictItems evicts items based on the configured policy
func (mc *MemoryCache) evictItems(spaceNeeded int64) {
	switch mc.config.EvictionPolicy {
	case EvictionLRU:
		mc.evictLRU(spaceNeeded)
	case EvictionLFU:
		mc.evictLFU(spaceNeeded)
	case EvictionTTL:
		mc.evictByTTL(spaceNeeded)
	case EvictionRandom:
		mc.evictRandom(spaceNeeded)
	default:
		mc.evictLRU(spaceNeeded)
	}
}

// evictLRU evicts least recently used items
func (mc *MemoryCache) evictLRU(spaceNeeded int64) {
	type keyTime struct {
		key        string
		accessedAt time.Time
		size       int64
	}

	var candidates []keyTime
	for key, item := range mc.items {
		candidates = append(candidates, keyTime{
			key:        key,
			accessedAt: item.AccessedAt,
			size:       item.Size,
		})
	}

	// Sort by access time (oldest first)
	for i := 0; i < len(candidates)-1; i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[i].accessedAt.After(candidates[j].accessedAt) {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}

	// Evict items until we have enough space
	freedSpace := int64(0)
	for _, candidate := range candidates {
		if freedSpace >= spaceNeeded && mc.stats.ItemCount < mc.config.MaxItems {
			break
		}

		delete(mc.items, candidate.key)
		mc.stats.Size -= candidate.size
		mc.stats.ItemCount--
		freedSpace += candidate.size
	}
}

// evictLFU evicts least frequently used items
func (mc *MemoryCache) evictLFU(spaceNeeded int64) {
	type keyFreq struct {
		key      string
		hitCount int64
		size     int64
	}

	var candidates []keyFreq
	for key, item := range mc.items {
		candidates = append(candidates, keyFreq{
			key:      key,
			hitCount: item.HitCount,
			size:     item.Size,
		})
	}

	// Sort by hit count (lowest first)
	for i := 0; i < len(candidates)-1; i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[i].hitCount > candidates[j].hitCount {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}

	// Evict items until we have enough space
	freedSpace := int64(0)
	for _, candidate := range candidates {
		if freedSpace >= spaceNeeded && mc.stats.ItemCount < mc.config.MaxItems {
			break
		}

		delete(mc.items, candidate.key)
		mc.stats.Size -= candidate.size
		mc.stats.ItemCount--
		freedSpace += candidate.size
	}
}

// evictByTTL evicts items with shortest TTL first
func (mc *MemoryCache) evictByTTL(spaceNeeded int64) {
	type keyTTL struct {
		key       string
		expiresAt time.Time
		size      int64
	}

	var candidates []keyTTL
	for key, item := range mc.items {
		candidates = append(candidates, keyTTL{
			key:       key,
			expiresAt: item.ExpiresAt,
			size:      item.Size,
		})
	}

	// Sort by expiration time (earliest first)
	for i := 0; i < len(candidates)-1; i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[i].expiresAt.After(candidates[j].expiresAt) {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}

	// Evict items until we have enough space
	freedSpace := int64(0)
	for _, candidate := range candidates {
		if freedSpace >= spaceNeeded && mc.stats.ItemCount < mc.config.MaxItems {
			break
		}

		delete(mc.items, candidate.key)
		mc.stats.Size -= candidate.size
		mc.stats.ItemCount--
		freedSpace += candidate.size
	}
}

// evictRandom evicts random items
func (mc *MemoryCache) evictRandom(spaceNeeded int64) {
	freedSpace := int64(0)
	for key, item := range mc.items {
		if freedSpace >= spaceNeeded && mc.stats.ItemCount < mc.config.MaxItems {
			break
		}

		delete(mc.items, key)
		mc.stats.Size -= item.Size
		mc.stats.ItemCount--
		freedSpace += item.Size
	}
}

// estimateSize estimates the size of a value in bytes
func (mc *MemoryCache) estimateSize(value interface{}) int64 {
	// Simple size estimation - in production, you'd want a more sophisticated approach
	switch v := value.(type) {
	case string:
		return int64(len(v))
	case []byte:
		return int64(len(v))
	case int, int32, int64, float32, float64:
		return 8
	case bool:
		return 1
	default:
		// Rough estimate for complex types
		return 256
	}
}

// recordHit increments hit count
func (mc *MemoryCache) recordHit() {
	mc.stats.Hits++
}

// recordMiss increments miss count
func (mc *MemoryCache) recordMiss() {
	mc.stats.Misses++
}

// updateLatency updates average latency
func (mc *MemoryCache) updateLatency(duration time.Duration) {
	if mc.stats.AverageLatency == 0 {
		mc.stats.AverageLatency = duration
	} else {
		mc.stats.AverageLatency = (mc.stats.AverageLatency + duration) / 2
	}
}