package cqrs

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// InMemoryCommandBus provides an in-memory command bus implementation
type InMemoryCommandBus struct {
	handlers map[string]CommandHandler
	middleware []CommandMiddleware
	metrics  *BusMetrics
	mutex    sync.RWMutex
}

// CommandMiddleware allows intercepting and modifying commands
type CommandMiddleware interface {
	BeforeHandle(ctx context.Context, command Command) error
	AfterHandle(ctx context.Context, command Command, result error) error
}

// BusMetrics tracks bus performance
type BusMetrics struct {
	CommandsProcessed int64
	CommandsSucceeded int64
	CommandsFailed    int64
	AverageLatency    time.Duration
	mutex             sync.RWMutex
}

// NewInMemoryCommandBus creates a new in-memory command bus
func NewInMemoryCommandBus() *InMemoryCommandBus {
	return &InMemoryCommandBus{
		handlers: make(map[string]CommandHandler),
		metrics:  &BusMetrics{},
	}
}

// RegisterHandler registers a command handler
func (bus *InMemoryCommandBus) RegisterHandler(commandType string, handler CommandHandler) error {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	if _, exists := bus.handlers[commandType]; exists {
		return fmt.Errorf("handler already registered for command type: %s", commandType)
	}

	bus.handlers[commandType] = handler
	return nil
}

// Send sends a command to the appropriate handler
func (bus *InMemoryCommandBus) Send(ctx context.Context, command Command) error {
	start := time.Now()

	// Update metrics
	defer func() {
		duration := time.Since(start)
		bus.updateMetrics(duration, nil)
	}()

	// Run before middleware
	for _, mw := range bus.middleware {
		if err := mw.BeforeHandle(ctx, command); err != nil {
			return fmt.Errorf("middleware error: %w", err)
		}
	}

	// Validate command
	if err := command.Validate(); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Find handler
	bus.mutex.RLock()
	handler, exists := bus.handlers[command.GetType()]
	bus.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("no handler registered for command type: %s", command.GetType())
	}

	// Execute command
	err := handler.Handle(ctx, command)

	// Run after middleware
	for _, mw := range bus.middleware {
		mw.AfterHandle(ctx, command, err)
	}

	return err
}

// AddMiddleware adds middleware to the command bus
func (bus *InMemoryCommandBus) AddMiddleware(middleware CommandMiddleware) {
	bus.middleware = append(bus.middleware, middleware)
}

// GetMetrics returns current bus metrics
func (bus *InMemoryCommandBus) GetMetrics() BusMetrics {
	bus.metrics.mutex.RLock()
	defer bus.metrics.mutex.RUnlock()

	return *bus.metrics
}

// updateMetrics updates bus metrics
func (bus *InMemoryCommandBus) updateMetrics(duration time.Duration, err error) {
	bus.metrics.mutex.Lock()
	defer bus.metrics.mutex.Unlock()

	bus.metrics.CommandsProcessed++
	if err != nil {
		bus.metrics.CommandsFailed++
	} else {
		bus.metrics.CommandsSucceeded++
	}

	// Update average latency (simple moving average)
	if bus.metrics.AverageLatency == 0 {
		bus.metrics.AverageLatency = duration
	} else {
		bus.metrics.AverageLatency = (bus.metrics.AverageLatency + duration) / 2
	}
}

// InMemoryQueryBus provides an in-memory query bus implementation
type InMemoryQueryBus struct {
	handlers map[string]QueryHandler
	middleware []QueryMiddleware
	cache    QueryCache
	metrics  *BusMetrics
	mutex    sync.RWMutex
}

// QueryMiddleware allows intercepting and modifying queries
type QueryMiddleware interface {
	BeforeHandle(ctx context.Context, query Query) error
	AfterHandle(ctx context.Context, query Query, result interface{}, err error) error
}

// QueryCache provides query result caching
type QueryCache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl time.Duration)
	Delete(key string)
	Clear()
}

// NewInMemoryQueryBus creates a new in-memory query bus
func NewInMemoryQueryBus() *InMemoryQueryBus {
	return &InMemoryQueryBus{
		handlers: make(map[string]QueryHandler),
		cache:    NewMemoryQueryCache(),
		metrics:  &BusMetrics{},
	}
}

// RegisterHandler registers a query handler
func (bus *InMemoryQueryBus) RegisterHandler(queryType string, handler QueryHandler) error {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	if _, exists := bus.handlers[queryType]; exists {
		return fmt.Errorf("handler already registered for query type: %s", queryType)
	}

	bus.handlers[queryType] = handler
	return nil
}

// Send sends a query to the appropriate handler
func (bus *InMemoryQueryBus) Send(ctx context.Context, query Query) (interface{}, error) {
	start := time.Now()

	// Update metrics
	defer func() {
		duration := time.Since(start)
		bus.updateMetrics(duration, nil)
	}()

	// Run before middleware
	for _, mw := range bus.middleware {
		if err := mw.BeforeHandle(ctx, query); err != nil {
			return nil, fmt.Errorf("middleware error: %w", err)
		}
	}

	// Validate query
	if err := query.Validate(); err != nil {
		return nil, fmt.Errorf("query validation failed: %w", err)
	}

	// Check cache first
	cacheKey := bus.generateCacheKey(query)
	if result, found := bus.cache.Get(cacheKey); found {
		return result, nil
	}

	// Find handler
	bus.mutex.RLock()
	handler, exists := bus.handlers[query.GetType()]
	bus.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("no handler registered for query type: %s", query.GetType())
	}

	// Execute query
	result, err := handler.Handle(ctx, query)

	// Cache result if successful
	if err == nil && bus.shouldCache(query) {
		bus.cache.Set(cacheKey, result, bus.getCacheTTL(query))
	}

	// Run after middleware
	for _, mw := range bus.middleware {
		mw.AfterHandle(ctx, query, result, err)
	}

	return result, err
}

// AddMiddleware adds middleware to the query bus
func (bus *InMemoryQueryBus) AddMiddleware(middleware QueryMiddleware) {
	bus.middleware = append(bus.middleware, middleware)
}

// generateCacheKey generates a cache key for a query
func (bus *InMemoryQueryBus) generateCacheKey(query Query) string {
	// Simple implementation - in production, you'd want a more sophisticated approach
	return fmt.Sprintf("%s_%s_%s", query.GetType(), query.GetID(), query.GetUserID())
}

// shouldCache determines if a query result should be cached
func (bus *InMemoryQueryBus) shouldCache(query Query) bool {
	// Implement caching logic based on query type
	switch query.GetType() {
	case "get_scan_status", "get_image", "get_classification":
		return true
	case "search_images", "get_duplicates":
		return false // These can change frequently
	default:
		return true
	}
}

// getCacheTTL returns the TTL for a query type
func (bus *InMemoryQueryBus) getCacheTTL(query Query) time.Duration {
	switch query.GetType() {
	case "get_scan_status":
		return 30 * time.Second
	case "get_image", "get_classification":
		return 5 * time.Minute
	case "get_system_health":
		return 1 * time.Minute
	default:
		return 2 * time.Minute
	}
}

// updateMetrics updates bus metrics
func (bus *InMemoryQueryBus) updateMetrics(duration time.Duration, err error) {
	bus.metrics.mutex.Lock()
	defer bus.metrics.mutex.Unlock()

	bus.metrics.CommandsProcessed++
	if err != nil {
		bus.metrics.CommandsFailed++
	} else {
		bus.metrics.CommandsSucceeded++
	}

	// Update average latency
	if bus.metrics.AverageLatency == 0 {
		bus.metrics.AverageLatency = duration
	} else {
		bus.metrics.AverageLatency = (bus.metrics.AverageLatency + duration) / 2
	}
}

// GetMetrics returns current bus metrics
func (bus *InMemoryQueryBus) GetMetrics() BusMetrics {
	bus.metrics.mutex.RLock()
	defer bus.metrics.mutex.RUnlock()

	return *bus.metrics
}

// MemoryQueryCache provides an in-memory query cache
type MemoryQueryCache struct {
	items map[string]CacheItem
	mutex sync.RWMutex
}

// CacheItem represents a cached item
type CacheItem struct {
	Value     interface{}
	ExpiresAt time.Time
}

// NewMemoryQueryCache creates a new memory query cache
func NewMemoryQueryCache() *MemoryQueryCache {
	cache := &MemoryQueryCache{
		items: make(map[string]CacheItem),
	}

	// Start cleanup routine
	go cache.cleanupExpired()

	return cache
}

// Get retrieves a value from cache
func (c *MemoryQueryCache) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.ExpiresAt) {
		delete(c.items, key)
		return nil, false
	}

	return item.Value, true
}

// Set stores a value in cache
func (c *MemoryQueryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.items[key] = CacheItem{
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
	}
}

// Delete removes a value from cache
func (c *MemoryQueryCache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.items, key)
}

// Clear removes all values from cache
func (c *MemoryQueryCache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.items = make(map[string]CacheItem)
}

// cleanupExpired removes expired items from cache
func (c *MemoryQueryCache) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mutex.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.ExpiresAt) {
				delete(c.items, key)
			}
		}
		c.mutex.Unlock()
	}
}

// Middleware implementations

// LoggingMiddleware logs command and query execution
type LoggingMiddleware struct {
	logger Logger
}

// Logger interface for middleware logging
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

// NewLoggingMiddleware creates logging middleware
func NewLoggingMiddleware(logger Logger) *LoggingMiddleware {
	return &LoggingMiddleware{logger: logger}
}

// BeforeHandle logs before command handling
func (m *LoggingMiddleware) BeforeHandle(ctx context.Context, command Command) error {
	m.logger.Info("Executing command: %s (ID: %s, User: %s)",
		command.GetType(), command.GetID(), command.GetUserID())
	return nil
}

// AfterHandle logs after command handling
func (m *LoggingMiddleware) AfterHandle(ctx context.Context, command Command, result error) error {
	if result != nil {
		m.logger.Error("Command failed: %s (ID: %s) - %v",
			command.GetType(), command.GetID(), result)
	} else {
		m.logger.Info("Command completed: %s (ID: %s)",
			command.GetType(), command.GetID())
	}
	return nil
}

// MetricsMiddleware collects metrics for commands and queries
type MetricsMiddleware struct {
	metricsCollector MetricsCollector
}

// MetricsCollector interface for collecting metrics
type MetricsCollector interface {
	RecordCommandExecution(commandType string, duration time.Duration, success bool)
	RecordQueryExecution(queryType string, duration time.Duration, success bool, cacheHit bool)
}

// NewMetricsMiddleware creates metrics middleware
func NewMetricsMiddleware(collector MetricsCollector) *MetricsMiddleware {
	return &MetricsMiddleware{metricsCollector: collector}
}

// BeforeHandle records start time
func (m *MetricsMiddleware) BeforeHandle(ctx context.Context, command Command) error {
	// Store start time in context
	return nil
}

// AfterHandle records metrics
func (m *MetricsMiddleware) AfterHandle(ctx context.Context, command Command, result error) error {
	// Calculate duration and record metrics
	m.metricsCollector.RecordCommandExecution(command.GetType(), time.Since(command.GetTimestamp()), result == nil)
	return nil
}

// ValidationMiddleware provides additional validation
type ValidationMiddleware struct {
	validators map[string]CommandValidator
}

// CommandValidator provides custom validation logic
type CommandValidator interface {
	Validate(command Command) error
}

// NewValidationMiddleware creates validation middleware
func NewValidationMiddleware() *ValidationMiddleware {
	return &ValidationMiddleware{
		validators: make(map[string]CommandValidator),
	}
}

// RegisterValidator registers a validator for a command type
func (m *ValidationMiddleware) RegisterValidator(commandType string, validator CommandValidator) {
	m.validators[commandType] = validator
}

// BeforeHandle performs additional validation
func (m *ValidationMiddleware) BeforeHandle(ctx context.Context, command Command) error {
	if validator, exists := m.validators[command.GetType()]; exists {
		return validator.Validate(command)
	}
	return nil
}

// AfterHandle does nothing for validation middleware
func (m *ValidationMiddleware) AfterHandle(ctx context.Context, command Command, result error) error {
	return nil
}

// CircuitBreakerMiddleware implements circuit breaker pattern
type CircuitBreakerMiddleware struct {
	breakers map[string]*CircuitBreaker
	mutex    sync.RWMutex
}

// CircuitBreaker implements circuit breaker pattern
type CircuitBreaker struct {
	State            CircuitState
	FailureCount     int
	FailureThreshold int
	ResetTimeout     time.Duration
	LastFailureTime  time.Time
	mutex            sync.RWMutex
}

// CircuitState represents circuit breaker states
type CircuitState int

const (
	ClosedState CircuitState = iota
	OpenState
	HalfOpenState
)

// NewCircuitBreakerMiddleware creates circuit breaker middleware
func NewCircuitBreakerMiddleware() *CircuitBreakerMiddleware {
	return &CircuitBreakerMiddleware{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// BeforeHandle checks circuit breaker state
func (m *CircuitBreakerMiddleware) BeforeHandle(ctx context.Context, command Command) error {
	breaker := m.getOrCreateBreaker(command.GetType())

	breaker.mutex.RLock()
	state := breaker.State
	breaker.mutex.RUnlock()

	if state == OpenState {
		return fmt.Errorf("circuit breaker is open for command type: %s", command.GetType())
	}

	return nil
}

// AfterHandle updates circuit breaker state
func (m *CircuitBreakerMiddleware) AfterHandle(ctx context.Context, command Command, result error) error {
	breaker := m.getOrCreateBreaker(command.GetType())

	breaker.mutex.Lock()
	defer breaker.mutex.Unlock()

	if result != nil {
		breaker.FailureCount++
		breaker.LastFailureTime = time.Now()

		if breaker.FailureCount >= breaker.FailureThreshold {
			breaker.State = OpenState
		}
	} else {
		breaker.FailureCount = 0
		if breaker.State == HalfOpenState {
			breaker.State = ClosedState
		}
	}

	return nil
}

// getOrCreateBreaker gets or creates a circuit breaker for a command type
func (m *CircuitBreakerMiddleware) getOrCreateBreaker(commandType string) *CircuitBreaker {
	m.mutex.RLock()
	if breaker, exists := m.breakers[commandType]; exists {
		m.mutex.RUnlock()
		return breaker
	}
	m.mutex.RUnlock()

	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Double-check pattern
	if breaker, exists := m.breakers[commandType]; exists {
		return breaker
	}

	breaker := &CircuitBreaker{
		State:            ClosedState,
		FailureThreshold: 5,
		ResetTimeout:     60 * time.Second,
	}

	m.breakers[commandType] = breaker
	return breaker
}