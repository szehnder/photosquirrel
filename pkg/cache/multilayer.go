package cache

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MultiLayerCache provides a multi-tier caching system
type MultiLayerCache struct {
	l1Cache Cache // In-memory application cache
	l2Cache Cache // Shared Redis cache
	l3Cache Cache // CDN/Edge cache
	config  MultiLayerConfig
	metrics *CacheMetrics
	events  EventBus
}

// Cache interface for different cache implementations
type Cache interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Clear(ctx context.Context) error
	Exists(ctx context.Context, key string) (bool, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	GetStats() CacheStats
}

// MultiLayerConfig configures the multi-layer cache
type MultiLayerConfig struct {
	EnableL1          bool
	EnableL2          bool
	EnableL3          bool
	L1MaxSize         int64
	L2MaxSize         int64
	L3MaxSize         int64
	DefaultTTL        time.Duration
	SyncInterval      time.Duration
	EnableCompression bool
	EnableEncryption  bool
	PreferenceOrder   []CacheLayer
}

// CacheLayer represents different cache layers
type CacheLayer int

const (
	L1Layer CacheLayer = iota // In-memory
	L2Layer                   // Redis
	L3Layer                   // CDN
)

// CacheStats provides statistics about cache performance
type CacheStats struct {
	Hits           int64         `json:"hits"`
	Misses         int64         `json:"misses"`
	Sets           int64         `json:"sets"`
	Deletes        int64         `json:"deletes"`
	Size           int64         `json:"size"`
	ItemCount      int64         `json:"item_count"`
	HitRate        float64       `json:"hit_rate"`
	AverageLatency time.Duration `json:"average_latency"`
	LastUpdated    time.Time     `json:"last_updated"`
}

// CacheMetrics tracks cache performance across all layers
type CacheMetrics struct {
	L1Stats        CacheStats    `json:"l1_stats"`
	L2Stats        CacheStats    `json:"l2_stats"`
	L3Stats        CacheStats    `json:"l3_stats"`
	OverallStats   CacheStats    `json:"overall_stats"`
	LayerHitRates  []float64     `json:"layer_hit_rates"`
	LastUpdated    time.Time     `json:"last_updated"`
	mutex          sync.RWMutex
}

// EventBus for cache events
type EventBus interface {
	Publish(event CacheEvent)
	Subscribe(eventType CacheEventType, handler CacheEventHandler)
}

// CacheEvent represents a cache event
type CacheEvent struct {
	Type      CacheEventType             `json:"type"`
	Layer     CacheLayer                 `json:"layer"`
	Key       string                     `json:"key"`
	Timestamp time.Time                  `json:"timestamp"`
	Metadata  map[string]interface{}     `json:"metadata"`
}

// CacheEventType defines cache event types
type CacheEventType string

const (
	CacheHit    CacheEventType = "hit"
	CacheMiss   CacheEventType = "miss"
	CacheSet    CacheEventType = "set"
	CacheDelete CacheEventType = "delete"
	CacheExpire CacheEventType = "expire"
	CacheEvict  CacheEventType = "evict"
)

// CacheEventHandler handles cache events
type CacheEventHandler interface {
	HandleEvent(event CacheEvent) error
}

// NewMultiLayerCache creates a new multi-layer cache
func NewMultiLayerCache(config MultiLayerConfig) *MultiLayerCache {
	cache := &MultiLayerCache{
		config:  config,
		metrics: &CacheMetrics{},
		events:  NewSimpleEventBus(),
	}

	// Initialize cache layers
	if config.EnableL1 {
		cache.l1Cache = NewMemoryCache(MemoryCacheConfig{
			MaxSize:     config.L1MaxSize,
			DefaultTTL:  config.DefaultTTL,
			CleanupInterval: 5 * time.Minute,
		})
	}

	if config.EnableL2 {
		cache.l2Cache = NewRedisCache(RedisCacheConfig{
			Address:    "localhost:6379",
			MaxSize:    config.L2MaxSize,
			DefaultTTL: config.DefaultTTL,
		})
	}

	if config.EnableL3 {
		cache.l3Cache = NewCDNCache(CDNCacheConfig{
			Endpoint:   "https://cdn.example.com",
			MaxSize:    config.L3MaxSize,
			DefaultTTL: config.DefaultTTL,
		})
	}

	// Start background sync process
	go cache.syncRoutine()

	return cache
}

// Get retrieves a value from cache, checking layers in order
func (mlc *MultiLayerCache) Get(ctx context.Context, key string) (interface{}, error) {
	start := time.Now()

	// Try each layer in preference order
	for _, layer := range mlc.config.PreferenceOrder {
		cache := mlc.getCacheByLayer(layer)
		if cache == nil {
			continue
		}

		value, err := cache.Get(ctx, key)
		if err == nil && value != nil {
			// Cache hit - promote to higher layers
			mlc.promoteToHigherLayers(ctx, key, value, layer)
			mlc.recordHit(layer, time.Since(start))

			mlc.events.Publish(CacheEvent{
				Type:      CacheHit,
				Layer:     layer,
				Key:       key,
				Timestamp: time.Now(),
				Metadata: map[string]interface{}{
					"latency_ms": time.Since(start).Milliseconds(),
				},
			})

			return value, nil
		}
	}

	// Cache miss across all layers
	mlc.recordMiss(time.Since(start))

	mlc.events.Publish(CacheEvent{
		Type:      CacheMiss,
		Layer:     -1, // Indicates miss across all layers
		Key:       key,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"latency_ms": time.Since(start).Milliseconds(),
		},
	})

	return nil, NewCacheError("cache miss", "KEY_NOT_FOUND", key)
}

// Set stores a value in all enabled cache layers
func (mlc *MultiLayerCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	start := time.Now()

	var errors []error

	// Set in all enabled layers
	if mlc.l1Cache != nil {
		if err := mlc.l1Cache.Set(ctx, key, value, ttl); err != nil {
			errors = append(errors, fmt.Errorf("L1 cache set failed: %w", err))
		}
	}

	if mlc.l2Cache != nil {
		if err := mlc.l2Cache.Set(ctx, key, value, ttl); err != nil {
			errors = append(errors, fmt.Errorf("L2 cache set failed: %w", err))
		}
	}

	if mlc.l3Cache != nil {
		if err := mlc.l3Cache.Set(ctx, key, value, ttl); err != nil {
			errors = append(errors, fmt.Errorf("L3 cache set failed: %w", err))
		}
	}

	mlc.recordSet(time.Since(start))

	mlc.events.Publish(CacheEvent{
		Type:      CacheSet,
		Layer:     -1, // Indicates operation across all layers
		Key:       key,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"latency_ms": time.Since(start).Milliseconds(),
			"ttl_seconds": ttl.Seconds(),
		},
	})

	if len(errors) > 0 {
		return fmt.Errorf("cache set errors: %v", errors)
	}

	return nil
}

// Delete removes a value from all cache layers
func (mlc *MultiLayerCache) Delete(ctx context.Context, key string) error {
	start := time.Now()

	var errors []error

	// Delete from all enabled layers
	if mlc.l1Cache != nil {
		if err := mlc.l1Cache.Delete(ctx, key); err != nil {
			errors = append(errors, fmt.Errorf("L1 cache delete failed: %w", err))
		}
	}

	if mlc.l2Cache != nil {
		if err := mlc.l2Cache.Delete(ctx, key); err != nil {
			errors = append(errors, fmt.Errorf("L2 cache delete failed: %w", err))
		}
	}

	if mlc.l3Cache != nil {
		if err := mlc.l3Cache.Delete(ctx, key); err != nil {
			errors = append(errors, fmt.Errorf("L3 cache delete failed: %w", err))
		}
	}

	mlc.recordDelete(time.Since(start))

	mlc.events.Publish(CacheEvent{
		Type:      CacheDelete,
		Layer:     -1,
		Key:       key,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"latency_ms": time.Since(start).Milliseconds(),
		},
	})

	if len(errors) > 0 {
		return fmt.Errorf("cache delete errors: %v", errors)
	}

	return nil
}

// Clear clears all cache layers
func (mlc *MultiLayerCache) Clear(ctx context.Context) error {
	var errors []error

	if mlc.l1Cache != nil {
		if err := mlc.l1Cache.Clear(ctx); err != nil {
			errors = append(errors, fmt.Errorf("L1 cache clear failed: %w", err))
		}
	}

	if mlc.l2Cache != nil {
		if err := mlc.l2Cache.Clear(ctx); err != nil {
			errors = append(errors, fmt.Errorf("L2 cache clear failed: %w", err))
		}
	}

	if mlc.l3Cache != nil {
		if err := mlc.l3Cache.Clear(ctx); err != nil {
			errors = append(errors, fmt.Errorf("L3 cache clear failed: %w", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("cache clear errors: %v", errors)
	}

	return nil
}

// GetStats returns aggregated cache statistics
func (mlc *MultiLayerCache) GetStats() CacheMetrics {
	mlc.metrics.mutex.RLock()
	defer mlc.metrics.mutex.RUnlock()

	// Update layer stats
	if mlc.l1Cache != nil {
		mlc.metrics.L1Stats = mlc.l1Cache.GetStats()
	}
	if mlc.l2Cache != nil {
		mlc.metrics.L2Stats = mlc.l2Cache.GetStats()
	}
	if mlc.l3Cache != nil {
		mlc.metrics.L3Stats = mlc.l3Cache.GetStats()
	}

	// Calculate overall stats
	mlc.metrics.OverallStats = CacheStats{
		Hits:    mlc.metrics.L1Stats.Hits + mlc.metrics.L2Stats.Hits + mlc.metrics.L3Stats.Hits,
		Misses:  mlc.metrics.L1Stats.Misses + mlc.metrics.L2Stats.Misses + mlc.metrics.L3Stats.Misses,
		Sets:    mlc.metrics.L1Stats.Sets + mlc.metrics.L2Stats.Sets + mlc.metrics.L3Stats.Sets,
		Deletes: mlc.metrics.L1Stats.Deletes + mlc.metrics.L2Stats.Deletes + mlc.metrics.L3Stats.Deletes,
	}

	// Calculate overall hit rate
	totalRequests := mlc.metrics.OverallStats.Hits + mlc.metrics.OverallStats.Misses
	if totalRequests > 0 {
		mlc.metrics.OverallStats.HitRate = float64(mlc.metrics.OverallStats.Hits) / float64(totalRequests)
	}

	mlc.metrics.LastUpdated = time.Now()

	return *mlc.metrics
}

// InvalidatePattern invalidates cache entries matching a pattern
func (mlc *MultiLayerCache) InvalidatePattern(ctx context.Context, pattern string) error {
	var errors []error

	// This would require pattern matching support in each cache implementation
	// For now, this is a placeholder

	if len(errors) > 0 {
		return fmt.Errorf("cache pattern invalidation errors: %v", errors)
	}

	return nil
}

// WarmUp pre-loads cache with common data
func (mlc *MultiLayerCache) WarmUp(ctx context.Context, warmUpData map[string]interface{}) error {
	for key, value := range warmUpData {
		if err := mlc.Set(ctx, key, value, mlc.config.DefaultTTL); err != nil {
			return fmt.Errorf("cache warm-up failed for key %s: %w", key, err)
		}
	}

	return nil
}

// Helper methods

// getCacheByLayer returns the cache instance for a specific layer
func (mlc *MultiLayerCache) getCacheByLayer(layer CacheLayer) Cache {
	switch layer {
	case L1Layer:
		return mlc.l1Cache
	case L2Layer:
		return mlc.l2Cache
	case L3Layer:
		return mlc.l3Cache
	default:
		return nil
	}
}

// promoteToHigherLayers promotes a cache entry to higher priority layers
func (mlc *MultiLayerCache) promoteToHigherLayers(ctx context.Context, key string, value interface{}, sourceLayer CacheLayer) {
	// Promote to higher priority layers
	for _, layer := range mlc.config.PreferenceOrder {
		if layer >= sourceLayer {
			break // Don't promote to same or lower priority layers
		}

		cache := mlc.getCacheByLayer(layer)
		if cache != nil {
			cache.Set(ctx, key, value, mlc.config.DefaultTTL)
		}
	}
}

// recordHit records a cache hit for metrics
func (mlc *MultiLayerCache) recordHit(layer CacheLayer, latency time.Duration) {
	mlc.metrics.mutex.Lock()
	defer mlc.metrics.mutex.Unlock()

	// Update layer-specific stats
	switch layer {
	case L1Layer:
		mlc.metrics.L1Stats.Hits++
	case L2Layer:
		mlc.metrics.L2Stats.Hits++
	case L3Layer:
		mlc.metrics.L3Stats.Hits++
	}
}

// recordMiss records a cache miss for metrics
func (mlc *MultiLayerCache) recordMiss(latency time.Duration) {
	mlc.metrics.mutex.Lock()
	defer mlc.metrics.mutex.Unlock()

	// Update overall miss count
	mlc.metrics.OverallStats.Misses++
}

// recordSet records a cache set operation for metrics
func (mlc *MultiLayerCache) recordSet(latency time.Duration) {
	mlc.metrics.mutex.Lock()
	defer mlc.metrics.mutex.Unlock()

	mlc.metrics.OverallStats.Sets++
}

// recordDelete records a cache delete operation for metrics
func (mlc *MultiLayerCache) recordDelete(latency time.Duration) {
	mlc.metrics.mutex.Lock()
	defer mlc.metrics.mutex.Unlock()

	mlc.metrics.OverallStats.Deletes++
}

// syncRoutine periodically syncs cache layers
func (mlc *MultiLayerCache) syncRoutine() {
	ticker := time.NewTicker(mlc.config.SyncInterval)
	defer ticker.Stop()

	for range ticker.C {
		mlc.syncLayers()
	}
}

// syncLayers synchronizes data between cache layers
func (mlc *MultiLayerCache) syncLayers() {
	// This would implement cache synchronization logic
	// For example, promoting frequently accessed L2 items to L1
	// or demoting rarely accessed L1 items to L2
}

// Error types

// CacheError represents a cache operation error
type CacheError struct {
	Message string
	Code    string
	Key     string
}

// Error returns the error message
func (e *CacheError) Error() string {
	return fmt.Sprintf("cache error [%s]: %s (key: %s)", e.Code, e.Message, e.Key)
}

// NewCacheError creates a new cache error
func NewCacheError(message, code, key string) *CacheError {
	return &CacheError{
		Message: message,
		Code:    code,
		Key:     key,
	}
}

// SimpleEventBus provides a simple event bus implementation
type SimpleEventBus struct {
	handlers map[CacheEventType][]CacheEventHandler
	mutex    sync.RWMutex
}

// NewSimpleEventBus creates a new simple event bus
func NewSimpleEventBus() *SimpleEventBus {
	return &SimpleEventBus{
		handlers: make(map[CacheEventType][]CacheEventHandler),
	}
}

// Publish publishes a cache event
func (seb *SimpleEventBus) Publish(event CacheEvent) {
	seb.mutex.RLock()
	handlers := seb.handlers[event.Type]
	seb.mutex.RUnlock()

	for _, handler := range handlers {
		go handler.HandleEvent(event)
	}
}

// Subscribe subscribes to cache events
func (seb *SimpleEventBus) Subscribe(eventType CacheEventType, handler CacheEventHandler) {
	seb.mutex.Lock()
	defer seb.mutex.Unlock()

	seb.handlers[eventType] = append(seb.handlers[eventType], handler)
}

// DefaultMultiLayerConfig returns a default multi-layer cache configuration
func DefaultMultiLayerConfig() MultiLayerConfig {
	return MultiLayerConfig{
		EnableL1:          true,
		EnableL2:          true,
		EnableL3:          false,
		L1MaxSize:         100 * 1024 * 1024, // 100MB
		L2MaxSize:         1024 * 1024 * 1024, // 1GB
		L3MaxSize:         10 * 1024 * 1024 * 1024, // 10GB
		DefaultTTL:        1 * time.Hour,
		SyncInterval:      5 * time.Minute,
		EnableCompression: true,
		EnableEncryption:  false,
		PreferenceOrder:   []CacheLayer{L1Layer, L2Layer, L3Layer},
	}
}