package events

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// EventBus provides a centralized event management system
type EventBus struct {
	handlers    map[EventType][]EventHandler
	middleware  []EventMiddleware
	persistence EventPersistence
	config      EventBusConfig
	metrics     *EventMetrics
	mutex       sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// Event represents a system event
type Event struct {
	ID          string                 `json:"id"`
	Type        EventType              `json:"type"`
	Source      string                 `json:"source"`
	Timestamp   time.Time              `json:"timestamp"`
	Data        interface{}            `json:"data"`
	Metadata    map[string]string      `json:"metadata"`
	Priority    EventPriority          `json:"priority"`
	TTL         time.Duration          `json:"ttl,omitempty"`
	Retry       RetryConfig            `json:"retry,omitempty"`
	Tracing     TracingInfo            `json:"tracing,omitempty"`
}

// EventType defines the type of event
type EventType string

const (
	// Scan Events
	EventScanStarted    EventType = "scan.started"
	EventScanProgress   EventType = "scan.progress"
	EventScanCompleted  EventType = "scan.completed"
	EventScanFailed     EventType = "scan.failed"
	EventScanCancelled  EventType = "scan.cancelled"

	// Image Processing Events
	EventImageFound      EventType = "image.found"
	EventImageProcessed  EventType = "image.processed"
	EventImageHashed     EventType = "image.hashed"
	EventImageClassified EventType = "image.classified"
	EventImageError      EventType = "image.error"

	// Classification Events
	EventClassificationQueued    EventType = "classification.queued"
	EventClassificationStarted   EventType = "classification.started"
	EventClassificationCompleted EventType = "classification.completed"
	EventClassificationFailed    EventType = "classification.failed"

	// Duplicate Events
	EventDuplicateFound     EventType = "duplicate.found"
	EventDuplicateResolved  EventType = "duplicate.resolved"
	EventDuplicateArchived  EventType = "duplicate.archived"
	EventDuplicateDeleted   EventType = "duplicate.deleted"

	// System Events
	EventSystemStarted      EventType = "system.started"
	EventSystemShutdown     EventType = "system.shutdown"
	EventHealthCheck        EventType = "system.health_check"
	EventResourceAlert      EventType = "system.resource_alert"
	EventPerformanceAlert   EventType = "system.performance_alert"

	// Plugin Events
	EventPluginLoaded     EventType = "plugin.loaded"
	EventPluginUnloaded   EventType = "plugin.unloaded"
	EventPluginError      EventType = "plugin.error"
	EventPluginHealthy    EventType = "plugin.healthy"
	EventPluginUnhealthy  EventType = "plugin.unhealthy"

	// User Events
	EventUserAction       EventType = "user.action"
	EventUserPreference   EventType = "user.preference"
	EventUserSession      EventType = "user.session"

	// Storage Events
	EventFileCreated      EventType = "storage.file.created"
	EventFileDeleted      EventType = "storage.file.deleted"
	EventFileModified     EventType = "storage.file.modified"
	EventStorageQuota     EventType = "storage.quota"
)

// EventPriority defines event priority levels
type EventPriority int

const (
	PriorityLow EventPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// EventHandler processes events
type EventHandler interface {
	HandleEvent(ctx context.Context, event Event) error
	CanHandle(eventType EventType) bool
	GetName() string
}

// EventMiddleware allows intercepting and modifying events
type EventMiddleware interface {
	BeforeEmit(event *Event) error
	AfterEmit(event Event, result EventResult) error
}

// EventPersistence handles event storage and retrieval
type EventPersistence interface {
	Store(event Event) error
	Retrieve(id string) (Event, error)
	Query(filter EventFilter) ([]Event, error)
	Delete(id string) error
	Cleanup(olderThan time.Time) error
}

// EventBusConfig configures the event bus
type EventBusConfig struct {
	MaxHandlers       int
	RetryAttempts     int
	RetryDelay        time.Duration
	PersistEvents     bool
	EnableMetrics     bool
	EnableTracing     bool
	HandlerTimeout    time.Duration
	BufferSize        int
	WorkerCount       int
}

// RetryConfig defines retry behavior for failed events
type RetryConfig struct {
	MaxAttempts int
	Delay       time.Duration
	Backoff     BackoffStrategy
}

// BackoffStrategy defines retry backoff strategies
type BackoffStrategy string

const (
	BackoffLinear      BackoffStrategy = "linear"
	BackoffExponential BackoffStrategy = "exponential"
	BackoffFixed       BackoffStrategy = "fixed"
)

// TracingInfo contains distributed tracing information
type TracingInfo struct {
	TraceID  string `json:"trace_id"`
	SpanID   string `json:"span_id"`
	ParentID string `json:"parent_id,omitempty"`
}

// EventResult contains the result of event handling
type EventResult struct {
	Success   bool
	Error     error
	Duration  time.Duration
	HandledBy string
	Metadata  map[string]interface{}
}

// EventFilter defines criteria for querying events
type EventFilter struct {
	Types       []EventType
	Sources     []string
	StartTime   *time.Time
	EndTime     *time.Time
	Metadata    map[string]string
	Priority    *EventPriority
	Limit       int
	Offset      int
}

// EventMetrics tracks event bus performance
type EventMetrics struct {
	EventsEmitted     int64
	EventsProcessed   int64
	EventsFailed      int64
	HandlerErrors     int64
	AverageLatency    time.Duration
	mutex             sync.RWMutex
}

// NewEventBus creates a new event bus
func NewEventBus(config EventBusConfig) *EventBus {
	ctx, cancel := context.WithCancel(context.Background())

	bus := &EventBus{
		handlers: make(map[EventType][]EventHandler),
		config:   config,
		metrics:  &EventMetrics{},
		ctx:      ctx,
		cancel:   cancel,
	}

	// Set up persistence if enabled
	if config.PersistEvents {
		bus.persistence = NewMemoryEventPersistence()
	}

	// Start worker goroutines
	for i := 0; i < config.WorkerCount; i++ {
		go bus.worker()
	}

	return bus
}

// RegisterHandler registers an event handler for specific event types
func (eb *EventBus) RegisterHandler(handler EventHandler, eventTypes ...EventType) error {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	for _, eventType := range eventTypes {
		if len(eb.handlers[eventType]) >= eb.config.MaxHandlers {
			return fmt.Errorf("maximum handlers reached for event type %s", eventType)
		}

		eb.handlers[eventType] = append(eb.handlers[eventType], handler)
	}

	return nil
}

// UnregisterHandler removes an event handler
func (eb *EventBus) UnregisterHandler(handler EventHandler, eventTypes ...EventType) error {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	for _, eventType := range eventTypes {
		handlers := eb.handlers[eventType]
		for i, h := range handlers {
			if h.GetName() == handler.GetName() {
				eb.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
				break
			}
		}
	}

	return nil
}

// AddMiddleware adds middleware to the event bus
func (eb *EventBus) AddMiddleware(middleware EventMiddleware) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	eb.middleware = append(eb.middleware, middleware)
}

// Emit publishes an event to all registered handlers
func (eb *EventBus) Emit(event Event) error {
	// Set default values
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	if event.Priority == 0 {
		event.Priority = PriorityNormal
	}

	// Run before middleware
	for _, mw := range eb.middleware {
		if err := mw.BeforeEmit(&event); err != nil {
			return fmt.Errorf("middleware error: %w", err)
		}
	}

	// Persist event if enabled
	if eb.persistence != nil {
		if err := eb.persistence.Store(event); err != nil {
			return fmt.Errorf("failed to persist event: %w", err)
		}
	}

	// Get handlers for this event type
	eb.mutex.RLock()
	handlers := eb.handlers[event.Type]
	eb.mutex.RUnlock()

	if len(handlers) == 0 {
		return fmt.Errorf("no handlers registered for event type %s", event.Type)
	}

	// Update metrics
	eb.updateMetrics(func(m *EventMetrics) {
		m.EventsEmitted++
	})

	// Handle event asynchronously
	go eb.handleEvent(event, handlers)

	return nil
}

// EmitAndWait publishes an event and waits for all handlers to complete
func (eb *EventBus) EmitAndWait(event Event) ([]EventResult, error) {
	// Set default values (same as Emit)
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	if event.Priority == 0 {
		event.Priority = PriorityNormal
	}

	// Run before middleware
	for _, mw := range eb.middleware {
		if err := mw.BeforeEmit(&event); err != nil {
			return nil, fmt.Errorf("middleware error: %w", err)
		}
	}

	// Persist event if enabled
	if eb.persistence != nil {
		if err := eb.persistence.Store(event); err != nil {
			return nil, fmt.Errorf("failed to persist event: %w", err)
		}
	}

	// Get handlers for this event type
	eb.mutex.RLock()
	handlers := eb.handlers[event.Type]
	eb.mutex.RUnlock()

	if len(handlers) == 0 {
		return nil, fmt.Errorf("no handlers registered for event type %s", event.Type)
	}

	// Update metrics
	eb.updateMetrics(func(m *EventMetrics) {
		m.EventsEmitted++
	})

	// Handle event synchronously
	return eb.handleEventSync(event, handlers), nil
}

// handleEvent processes an event with all registered handlers asynchronously
func (eb *EventBus) handleEvent(event Event, handlers []EventHandler) {
	var wg sync.WaitGroup
	results := make([]EventResult, len(handlers))

	for i, handler := range handlers {
		wg.Add(1)
		go func(idx int, h EventHandler) {
			defer wg.Done()

			if !h.CanHandle(event.Type) {
				return
			}

			result := eb.executeHandler(h, event)
			results[idx] = result

			// Update metrics
			eb.updateMetrics(func(m *EventMetrics) {
				m.EventsProcessed++
				if !result.Success {
					m.EventsFailed++
					m.HandlerErrors++
				}
			})

			// Run after middleware
			for _, mw := range eb.middleware {
				mw.AfterEmit(event, result)
			}
		}(i, handler)
	}

	wg.Wait()
}

// handleEventSync processes an event with all registered handlers synchronously
func (eb *EventBus) handleEventSync(event Event, handlers []EventHandler) []EventResult {
	results := make([]EventResult, 0, len(handlers))

	for _, handler := range handlers {
		if !handler.CanHandle(event.Type) {
			continue
		}

		result := eb.executeHandler(handler, event)
		results = append(results, result)

		// Update metrics
		eb.updateMetrics(func(m *EventMetrics) {
			m.EventsProcessed++
			if !result.Success {
				m.EventsFailed++
				m.HandlerErrors++
			}
		})

		// Run after middleware
		for _, mw := range eb.middleware {
			mw.AfterEmit(event, result)
		}
	}

	return results
}

// executeHandler executes a single event handler with timeout and retry logic
func (eb *EventBus) executeHandler(handler EventHandler, event Event) EventResult {
	start := time.Now()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(eb.ctx, eb.config.HandlerTimeout)
	defer cancel()

	var err error
	attempts := 0
	maxAttempts := eb.config.RetryAttempts
	if event.Retry.MaxAttempts > 0 {
		maxAttempts = event.Retry.MaxAttempts
	}

	for attempts <= maxAttempts {
		err = handler.HandleEvent(ctx, event)
		if err == nil {
			break
		}

		attempts++
		if attempts <= maxAttempts {
			// Calculate retry delay
			delay := eb.calculateRetryDelay(attempts, event.Retry)
			time.Sleep(delay)
		}
	}

	return EventResult{
		Success:   err == nil,
		Error:     err,
		Duration:  time.Since(start),
		HandledBy: handler.GetName(),
		Metadata: map[string]interface{}{
			"attempts": attempts,
		},
	}
}

// calculateRetryDelay calculates the delay for retry attempts
func (eb *EventBus) calculateRetryDelay(attempt int, retryConfig RetryConfig) time.Duration {
	baseDelay := eb.config.RetryDelay
	if retryConfig.Delay > 0 {
		baseDelay = retryConfig.Delay
	}

	switch retryConfig.Backoff {
	case BackoffExponential:
		return baseDelay * time.Duration(1<<uint(attempt-1))
	case BackoffLinear:
		return baseDelay * time.Duration(attempt)
	case BackoffFixed:
		fallthrough
	default:
		return baseDelay
	}
}

// worker processes events from the work queue
func (eb *EventBus) worker() {
	// This would typically process events from a queue
	// For now, it's a placeholder for the worker goroutine pattern
	for {
		select {
		case <-eb.ctx.Done():
			return
		default:
			// Process work items
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// GetHandlers returns all registered handlers for an event type
func (eb *EventBus) GetHandlers(eventType EventType) []EventHandler {
	eb.mutex.RLock()
	defer eb.mutex.RUnlock()

	handlers := make([]EventHandler, len(eb.handlers[eventType]))
	copy(handlers, eb.handlers[eventType])
	return handlers
}

// GetMetrics returns current event bus metrics
func (eb *EventBus) GetMetrics() EventMetrics {
	eb.metrics.mutex.RLock()
	defer eb.metrics.mutex.RUnlock()

	return *eb.metrics
}

// updateMetrics safely updates metrics
func (eb *EventBus) updateMetrics(updateFunc func(*EventMetrics)) {
	eb.metrics.mutex.Lock()
	defer eb.metrics.mutex.Unlock()

	updateFunc(eb.metrics)
}

// Shutdown gracefully shuts down the event bus
func (eb *EventBus) Shutdown() error {
	eb.cancel()

	// Wait for all handlers to complete (with timeout)
	// This is a simplified implementation
	time.Sleep(1 * time.Second)

	return nil
}

// DefaultEventBusConfig returns a default configuration
func DefaultEventBusConfig() EventBusConfig {
	return EventBusConfig{
		MaxHandlers:    100,
		RetryAttempts:  3,
		RetryDelay:     1 * time.Second,
		PersistEvents:  true,
		EnableMetrics:  true,
		EnableTracing:  false,
		HandlerTimeout: 30 * time.Second,
		BufferSize:     1000,
		WorkerCount:    4,
	}
}

// Helper function to create common events

// NewScanEvent creates a scan-related event
func NewScanEvent(eventType EventType, scanID string, data interface{}) Event {
	return Event{
		Type:   eventType,
		Source: "scanner",
		Data:   data,
		Metadata: map[string]string{
			"scan_id": scanID,
		},
		Priority: PriorityNormal,
	}
}

// NewImageEvent creates an image-related event
func NewImageEvent(eventType EventType, imagePath string, data interface{}) Event {
	return Event{
		Type:   eventType,
		Source: "image_processor",
		Data:   data,
		Metadata: map[string]string{
			"image_path": imagePath,
		},
		Priority: PriorityNormal,
	}
}

// NewSystemEvent creates a system-related event
func NewSystemEvent(eventType EventType, component string, data interface{}) Event {
	return Event{
		Type:   eventType,
		Source: component,
		Data:   data,
		Priority: PriorityHigh,
	}
}