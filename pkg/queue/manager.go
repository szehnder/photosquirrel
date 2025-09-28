package queue

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Manager manages multiple queues and their lifecycle
type Manager struct {
	store        *BboltStore
	queues       map[string]*Queue
	registry     *TaskRegistry
	config       ManagerConfig
	ctx          context.Context
	cancel       context.CancelFunc
	mutex        sync.RWMutex
	isRunning    bool
	cleanupTicker *time.Ticker
}

// ManagerConfig holds configuration for the queue manager
type ManagerConfig struct {
	DefaultWorkers    int
	CleanupInterval   time.Duration
	TaskRetention     time.Duration
	ShutdownTimeout   time.Duration
}

func NewManager(store *BboltStore, config ManagerConfig) *Manager {
	if config.CleanupInterval == 0 {
		config.CleanupInterval = time.Hour
	}
	if config.TaskRetention == 0 {
		config.TaskRetention = 24 * time.Hour * 7 // 7 days
	}
	if config.ShutdownTimeout == 0 {
		config.ShutdownTimeout = 30 * time.Second
	}
	if config.DefaultWorkers == 0 {
		config.DefaultWorkers = 4
	}

	return &Manager{
		store:    store,
		queues:   make(map[string]*Queue),
		registry: NewTaskRegistry(),
		config:   config,
	}
}

// RegisterTaskFactory registers a task factory for a specific task type
func (m *Manager) RegisterTaskFactory(taskType string, factory TaskFactory) {
	m.registry.RegisterTaskFactory(taskType, factory)
}

// CreateQueue creates a new queue with the specified configuration
func (m *Manager) CreateQueue(name string, config QueueConfig) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if _, exists := m.queues[name]; exists {
		return fmt.Errorf("queue %s already exists", name)
	}

	// Set defaults
	if config.WorkerCount == 0 {
		config.WorkerCount = m.config.DefaultWorkers
	}
	if config.RetryPolicy.MaxRetries == 0 {
		config.RetryPolicy = DefaultRetryPolicy()
	}
	if config.PollInterval == 0 {
		config.PollInterval = 100 * time.Millisecond
	}

	queue, err := NewQueue(name, m.store, config, m.registry)
	if err != nil {
		return fmt.Errorf("failed to create queue %s: %w", name, err)
	}

	m.queues[name] = queue
	return nil
}

// GetQueue returns a queue by name
func (m *Manager) GetQueue(name string) (*Queue, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	queue, exists := m.queues[name]
	if !exists {
		return nil, fmt.Errorf("queue %s not found", name)
	}

	return queue, nil
}

// EnqueueTask adds a task to the specified queue
func (m *Manager) EnqueueTask(queueName string, task Task) error {
	queue, err := m.GetQueue(queueName)
	if err != nil {
		return err
	}

	return queue.Enqueue(task)
}

// Start begins processing on all queues
func (m *Manager) Start(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.isRunning {
		return fmt.Errorf("manager is already running")
	}

	m.ctx, m.cancel = context.WithCancel(ctx)
	m.isRunning = true

	// Start all queues
	for name, queue := range m.queues {
		if err := queue.Start(m.ctx); err != nil {
			// Stop any already started queues
			m.stopQueues()
			m.isRunning = false
			return fmt.Errorf("failed to start queue %s: %w", name, err)
		}
	}

	// Start cleanup routine (includes stuck task recovery)
	m.cleanupTicker = time.NewTicker(m.config.CleanupInterval)
	go m.cleanupRoutine()

	// Start stuck task recovery routine (more frequent than cleanup)
	stuckTaskTicker := time.NewTicker(5 * time.Minute) // Check every 5 minutes
	go m.stuckTaskRecoveryRoutine(stuckTaskTicker)

	fmt.Printf("Queue manager started with %d queues\n", len(m.queues))
	return nil
}

// Stop gracefully shuts down all queues
func (m *Manager) Stop() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if !m.isRunning {
		return nil
	}

	fmt.Println("Stopping queue manager...")

	// Stop cleanup routine
	if m.cleanupTicker != nil {
		m.cleanupTicker.Stop()
	}

	// Cancel context
	if m.cancel != nil {
		m.cancel()
	}

	// Stop all queues
	m.stopQueues()

	// Close store
	if err := m.store.Close(); err != nil {
		fmt.Printf("Error closing store: %v\n", err)
	}

	m.isRunning = false
	fmt.Println("Queue manager stopped")
	return nil
}

// stopQueues stops all queues (called with mutex held)
func (m *Manager) stopQueues() {
	for name, queue := range m.queues {
		if err := queue.Stop(); err != nil {
			fmt.Printf("Error stopping queue %s: %v\n", name, err)
		}
	}
}

// GetAllMetrics returns metrics for all queues
func (m *Manager) GetAllMetrics() map[string]*QueueMetrics {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	metrics := make(map[string]*QueueMetrics)
	for name, queue := range m.queues {
		metrics[name] = queue.GetMetrics()
	}

	return metrics
}

// GetRegisteredTaskTypes returns all registered task types
func (m *Manager) GetRegisteredTaskTypes() []string {
	return m.registry.GetRegisteredTypes()
}

// CleanupOldTasks removes old tasks from all queues
func (m *Manager) CleanupOldTasks(olderThan time.Duration) error {
	m.mutex.RLock()
	queues := make([]*Queue, 0, len(m.queues))
	for _, queue := range m.queues {
		queues = append(queues, queue)
	}
	m.mutex.RUnlock()

	var lastErr error
	for _, queue := range queues {
		if err := queue.CleanupOldTasks(olderThan); err != nil {
			lastErr = err
			fmt.Printf("Error cleaning up queue %s: %v\n", queue.GetName(), err)
		}
	}

	return lastErr
}

// cleanupRoutine periodically cleans up old tasks
func (m *Manager) cleanupRoutine() {
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-m.cleanupTicker.C:
			if err := m.CleanupOldTasks(m.config.TaskRetention); err != nil {
				fmt.Printf("Cleanup routine error: %v\n", err)
			}
		}
	}
}

// IsRunning returns whether the manager is currently running
func (m *Manager) IsRunning() bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return m.isRunning
}

// stuckTaskRecoveryRoutine periodically recovers tasks stuck in processing state
func (m *Manager) stuckTaskRecoveryRoutine(ticker *time.Ticker) {
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			if err := m.RecoverStuckTasks(15 * time.Minute); err != nil {
				fmt.Printf("Stuck task recovery error: %v\n", err)
			}
		}
	}
}

// RecoverStuckTasks finds tasks stuck in processing state and moves them back to pending
func (m *Manager) RecoverStuckTasks(stuckThreshold time.Duration) error {
	m.mutex.RLock()
	queues := make([]*Queue, 0, len(m.queues))
	for _, queue := range m.queues {
		queues = append(queues, queue)
	}
	m.mutex.RUnlock()

	var lastErr error
	totalRecovered := 0

	for _, queue := range queues {
		recovered, err := queue.RecoverStuckTasks(stuckThreshold)
		if err != nil {
			lastErr = err
			fmt.Printf("Error recovering stuck tasks in queue %s: %v\n", queue.GetName(), err)
		} else if recovered > 0 {
			fmt.Printf("Recovered %d stuck tasks in queue %s\n", recovered, queue.GetName())
			totalRecovered += recovered
		}
	}

	if totalRecovered > 0 {
		fmt.Printf("Total recovered stuck tasks: %d\n", totalRecovered)
	}

	return lastErr
}

// GetQueueNames returns the names of all configured queues
func (m *Manager) GetQueueNames() []string {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	names := make([]string, 0, len(m.queues))
	for name := range m.queues {
		names = append(names, name)
	}

	return names
}

// GetQueueCount returns the number of configured queues
func (m *Manager) GetQueueCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.queues)
}

// RecoverAllQueues recovers processing tasks for all queues
func (m *Manager) RecoverAllQueues() error {
	m.mutex.RLock()
	queues := make([]*Queue, 0, len(m.queues))
	for _, queue := range m.queues {
		queues = append(queues, queue)
	}
	m.mutex.RUnlock()

	var lastErr error
	recoveredTotal := 0

	for _, queue := range queues {
		if err := queue.RecoverProcessingTasks(); err != nil {
			lastErr = err
			fmt.Printf("Error recovering queue %s: %v\n", queue.GetName(), err)
		}
	}

	if recoveredTotal > 0 {
		fmt.Printf("Recovered %d total tasks across all queues\n", recoveredTotal)
	}

	return lastErr
}