package workerpool

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// TaskPriority represents the priority level of a task
type TaskPriority int

const (
	PriorityLow TaskPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// Task represents a unit of work with priority
type Task struct {
	Data     models.ImageFile
	Priority TaskPriority
	ID       string
	Created  time.Time
}

// ProcessorFunc represents a function that processes a task
type ProcessorFunc func(ctx context.Context, task Task) error

// WorkerPoolConfig holds configuration for the enhanced worker pool
type WorkerPoolConfig struct {
	MinWorkers          int
	MaxWorkers          int
	QueueSize           int
	ScalingCheckInterval time.Duration
	IdleTimeout         time.Duration
	ShutdownTimeout     time.Duration
	EnableDynamicScaling bool
}

// DefaultWorkerPoolConfig returns a sensible default configuration
func DefaultWorkerPoolConfig() WorkerPoolConfig {
	maxWorkers := runtime.NumCPU() * 2
	return WorkerPoolConfig{
		MinWorkers:          1,
		MaxWorkers:          maxWorkers,
		QueueSize:           maxWorkers * 10,
		ScalingCheckInterval: 10 * time.Second,
		IdleTimeout:         30 * time.Second,
		ShutdownTimeout:     30 * time.Second,
		EnableDynamicScaling: true,
	}
}

// EnhancedWorkerPool provides advanced worker pool functionality
type EnhancedWorkerPool struct {
	config     WorkerPoolConfig
	processor  ProcessorFunc

	// Task queues by priority
	urgentQueue chan Task
	highQueue   chan Task
	normalQueue chan Task
	lowQueue    chan Task

	// Worker management
	workers       map[int]*worker
	workerCount   int32
	nextWorkerID  int32
	workersMutex  sync.RWMutex

	// Lifecycle management
	ctx           context.Context
	cancel        context.CancelFunc
	shutdownWG    sync.WaitGroup
	started       int32
	stopped       int32

	// Metrics
	metrics WorkerPoolMetrics
}

// WorkerPoolMetrics tracks pool performance
type WorkerPoolMetrics struct {
	TasksProcessed    int64
	TasksSuccessful   int64
	TasksFailed       int64
	ActiveWorkers     int32
	QueuedTasks       int64
	AverageProcessTime time.Duration

	mutex sync.RWMutex
}

// worker represents an individual worker goroutine
type worker struct {
	id       int
	pool     *EnhancedWorkerPool
	lastUsed time.Time
	ctx      context.Context
	cancel   context.CancelFunc
}

// NewEnhancedWorkerPool creates a new enhanced worker pool
func NewEnhancedWorkerPool(config WorkerPoolConfig, processor ProcessorFunc) *EnhancedWorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &EnhancedWorkerPool{
		config:    config,
		processor: processor,
		ctx:       ctx,
		cancel:    cancel,
		workers:   make(map[int]*worker),

		// Create priority queues
		urgentQueue: make(chan Task, config.QueueSize/4),
		highQueue:   make(chan Task, config.QueueSize/4),
		normalQueue: make(chan Task, config.QueueSize/2),
		lowQueue:    make(chan Task, config.QueueSize/4),
	}

	return pool
}

// Start initializes and starts the worker pool
func (p *EnhancedWorkerPool) Start() error {
	if !atomic.CompareAndSwapInt32(&p.started, 0, 1) {
		return fmt.Errorf("worker pool already started")
	}

	// Start minimum number of workers
	for i := 0; i < p.config.MinWorkers; i++ {
		p.startWorker()
	}

	// Start scaling manager if enabled
	if p.config.EnableDynamicScaling {
		p.shutdownWG.Add(1)
		go p.scalingManager()
	}

	// Start metrics collector
	p.shutdownWG.Add(1)
	go p.metricsCollector()

	return nil
}

// Stop gracefully shuts down the worker pool
func (p *EnhancedWorkerPool) Stop() error {
	if !atomic.CompareAndSwapInt32(&p.stopped, 0, 1) {
		return fmt.Errorf("worker pool already stopped")
	}

	// Cancel context to signal shutdown
	p.cancel()

	// Close queues
	close(p.urgentQueue)
	close(p.highQueue)
	close(p.normalQueue)
	close(p.lowQueue)

	// Wait for shutdown with timeout
	done := make(chan struct{})
	go func() {
		p.shutdownWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(p.config.ShutdownTimeout):
		return fmt.Errorf("shutdown timed out after %v", p.config.ShutdownTimeout)
	}
}

// SubmitTask adds a task to the appropriate priority queue
func (p *EnhancedWorkerPool) SubmitTask(task Task) error {
	if atomic.LoadInt32(&p.stopped) == 1 {
		return fmt.Errorf("worker pool is stopped")
	}

	// Set creation time if not set
	if task.Created.IsZero() {
		task.Created = time.Now()
	}

	// Update metrics
	atomic.AddInt64(&p.metrics.QueuedTasks, 1)

	// Select appropriate queue based on priority
	select {
	case p.urgentQueue <- task:
		return nil
	default:
		// Urgent queue full, try next priority
	}

	switch task.Priority {
	case PriorityUrgent:
		select {
		case p.urgentQueue <- task:
		case <-p.ctx.Done():
			return fmt.Errorf("worker pool is shutting down")
		default:
			return fmt.Errorf("urgent queue is full")
		}
	case PriorityHigh:
		select {
		case p.highQueue <- task:
		case <-p.ctx.Done():
			return fmt.Errorf("worker pool is shutting down")
		default:
			return fmt.Errorf("high priority queue is full")
		}
	case PriorityNormal:
		select {
		case p.normalQueue <- task:
		case <-p.ctx.Done():
			return fmt.Errorf("worker pool is shutting down")
		default:
			return fmt.Errorf("normal priority queue is full")
		}
	case PriorityLow:
		select {
		case p.lowQueue <- task:
		case <-p.ctx.Done():
			return fmt.Errorf("worker pool is shutting down")
		default:
			return fmt.Errorf("low priority queue is full")
		}
	}

	return nil
}

// GetMetrics returns current pool metrics
func (p *EnhancedWorkerPool) GetMetrics() WorkerPoolMetrics {
	p.metrics.mutex.RLock()
	defer p.metrics.mutex.RUnlock()

	// Update active workers count
	p.metrics.ActiveWorkers = atomic.LoadInt32(&p.workerCount)

	return p.metrics
}

// startWorker creates and starts a new worker
func (p *EnhancedWorkerPool) startWorker() *worker {
	p.workersMutex.Lock()
	defer p.workersMutex.Unlock()

	workerID := int(atomic.AddInt32(&p.nextWorkerID, 1))
	ctx, cancel := context.WithCancel(p.ctx)

	w := &worker{
		id:       workerID,
		pool:     p,
		lastUsed: time.Now(),
		ctx:      ctx,
		cancel:   cancel,
	}

	p.workers[workerID] = w
	atomic.AddInt32(&p.workerCount, 1)

	p.shutdownWG.Add(1)
	go w.run()

	return w
}

// stopWorker stops and removes a worker
func (p *EnhancedWorkerPool) stopWorker(workerID int) {
	p.workersMutex.Lock()
	defer p.workersMutex.Unlock()

	if w, exists := p.workers[workerID]; exists {
		w.cancel()
		delete(p.workers, workerID)
		atomic.AddInt32(&p.workerCount, -1)
	}
}

// run is the main worker loop
func (w *worker) run() {
	defer w.pool.shutdownWG.Done()

	for {
		task, ok := w.getNextTask()
		if !ok {
			break // Pool is shutting down
		}

		w.lastUsed = time.Now()
		w.processTask(task)
	}
}

// getNextTask retrieves the next task based on priority
func (w *worker) getNextTask() (Task, bool) {
	// Check queues in priority order
	select {
	case task := <-w.pool.urgentQueue:
		return task, true
	case task := <-w.pool.highQueue:
		return task, true
	case task := <-w.pool.normalQueue:
		return task, true
	case task := <-w.pool.lowQueue:
		return task, true
	case <-w.ctx.Done():
		return Task{}, false
	}
}

// processTask executes a single task
func (w *worker) processTask(task Task) {
	start := time.Now()

	// Update metrics
	atomic.AddInt64(&w.pool.metrics.TasksProcessed, 1)
	atomic.AddInt64(&w.pool.metrics.QueuedTasks, -1)

	// Process the task
	err := w.pool.processor(w.ctx, task)

	// Update metrics based on result
	if err != nil {
		atomic.AddInt64(&w.pool.metrics.TasksFailed, 1)
	} else {
		atomic.AddInt64(&w.pool.metrics.TasksSuccessful, 1)
	}

	// Update average processing time
	processingTime := time.Since(start)
	w.pool.updateAverageProcessTime(processingTime)
}

// updateAverageProcessTime updates the running average processing time
func (p *EnhancedWorkerPool) updateAverageProcessTime(duration time.Duration) {
	p.metrics.mutex.Lock()
	defer p.metrics.mutex.Unlock()

	// Simple exponential moving average
	if p.metrics.AverageProcessTime == 0 {
		p.metrics.AverageProcessTime = duration
	} else {
		alpha := 0.1 // Smoothing factor
		p.metrics.AverageProcessTime = time.Duration(
			float64(p.metrics.AverageProcessTime)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

// scalingManager handles dynamic worker scaling
func (p *EnhancedWorkerPool) scalingManager() {
	defer p.shutdownWG.Done()

	ticker := time.NewTicker(p.config.ScalingCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.checkScaling()
		case <-p.ctx.Done():
			return
		}
	}
}

// checkScaling determines if workers should be added or removed
func (p *EnhancedWorkerPool) checkScaling() {
	currentWorkers := int(atomic.LoadInt32(&p.workerCount))
	queuedTasks := atomic.LoadInt64(&p.metrics.QueuedTasks)

	// Scale up if there are queued tasks and we're below max workers
	if queuedTasks > 0 && currentWorkers < p.config.MaxWorkers {
		// Add workers based on queue depth
		workersToAdd := min(int(queuedTasks)/10+1, p.config.MaxWorkers-currentWorkers)
		for i := 0; i < workersToAdd; i++ {
			p.startWorker()
		}
	}

	// Scale down if workers are idle and we're above min workers
	if queuedTasks == 0 && currentWorkers > p.config.MinWorkers {
		p.removeIdleWorkers()
	}
}

// removeIdleWorkers removes workers that have been idle for too long
func (p *EnhancedWorkerPool) removeIdleWorkers() {
	p.workersMutex.RLock()
	var idleWorkers []int
	cutoff := time.Now().Add(-p.config.IdleTimeout)

	for id, worker := range p.workers {
		if worker.lastUsed.Before(cutoff) && len(p.workers) > p.config.MinWorkers {
			idleWorkers = append(idleWorkers, id)
		}
	}
	p.workersMutex.RUnlock()

	// Remove idle workers
	for _, workerID := range idleWorkers {
		if int(atomic.LoadInt32(&p.workerCount)) <= p.config.MinWorkers {
			break
		}
		p.stopWorker(workerID)
	}
}

// metricsCollector periodically updates metrics
func (p *EnhancedWorkerPool) metricsCollector() {
	defer p.shutdownWG.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Update queue sizes
			p.metrics.mutex.Lock()
			p.metrics.QueuedTasks = int64(len(p.urgentQueue) + len(p.highQueue) +
				len(p.normalQueue) + len(p.lowQueue))
			p.metrics.mutex.Unlock()
		case <-p.ctx.Done():
			return
		}
	}
}

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}