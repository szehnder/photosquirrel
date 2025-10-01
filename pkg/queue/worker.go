package queue

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// scaleCommand represents a worker scaling operation
type scaleCommand struct {
	action   string // "add" or "remove"
	count    int
	respChan chan error
}

// Worker represents a single worker that processes tasks from a queue
type Worker struct {
	id        int
	queue     *Queue
	ctx       context.Context
	cancel    context.CancelFunc
	wg        *sync.WaitGroup
	isRunning bool
	mutex     sync.RWMutex
}

// WorkerPool manages a collection of workers for a queue
type WorkerPool struct {
	queue          *Queue
	workers        []*Worker
	config         QueueConfig
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	isRunning      bool
	mutex          sync.RWMutex
	scaleCmdChan   chan scaleCommand
	nextWorkerID   int
}

// QueueConfig holds configuration for a queue and its workers
type QueueConfig struct {
	BufferSize     int
	WorkerCount    int
	RetryPolicy    RetryPolicy
	MaxRetries     int
	RetryBackoff   time.Duration
	PollInterval   time.Duration
	ShutdownTimeout time.Duration
}

func NewWorkerPool(queue *Queue, config QueueConfig) *WorkerPool {
	if config.PollInterval == 0 {
		config.PollInterval = 100 * time.Millisecond
	}
	if config.ShutdownTimeout == 0 {
		config.ShutdownTimeout = 30 * time.Second
	}

	return &WorkerPool{
		queue:        queue,
		config:       config,
		workers:      make([]*Worker, 0, config.WorkerCount),
		scaleCmdChan: make(chan scaleCommand, 10),
		nextWorkerID: 0,
	}
}

// Start begins the worker pool processing
func (wp *WorkerPool) Start(ctx context.Context) error {
	wp.mutex.Lock()
	defer wp.mutex.Unlock()

	if wp.isRunning {
		return fmt.Errorf("worker pool is already running")
	}

	wp.ctx, wp.cancel = context.WithCancel(ctx)
	wp.isRunning = true
	wp.nextWorkerID = 0

	// Start workers
	for i := 0; i < wp.config.WorkerCount; i++ {
		wp.startWorkerUnlocked()
	}

	// Start scale manager goroutine
	go wp.scaleManager()

	log.Printf("Started worker pool for queue '%s' with %d workers", wp.queue.name, wp.config.WorkerCount)
	return nil
}

// startWorkerUnlocked starts a new worker (must be called with mutex held)
func (wp *WorkerPool) startWorkerUnlocked() {
	worker := &Worker{
		id:    wp.nextWorkerID,
		queue: wp.queue,
		wg:    &wp.wg,
	}
	wp.nextWorkerID++

	worker.ctx, worker.cancel = context.WithCancel(wp.ctx)
	wp.workers = append(wp.workers, worker)

	wp.wg.Add(1)
	go worker.Run()

	log.Printf("Worker %d started for queue '%s'", worker.id, wp.queue.name)
}

// Stop gracefully shuts down the worker pool
func (wp *WorkerPool) Stop() error {
	wp.mutex.Lock()
	defer wp.mutex.Unlock()

	if !wp.isRunning {
		return nil
	}

	log.Printf("Stopping worker pool for queue '%s'", wp.queue.name)

	// Cancel context to signal workers to stop
	if wp.cancel != nil {
		wp.cancel()
	}

	// Wait for workers to finish with timeout
	done := make(chan struct{})
	go func() {
		wp.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Printf("Worker pool for queue '%s' stopped gracefully", wp.queue.name)
	case <-time.After(wp.config.ShutdownTimeout):
		log.Printf("Worker pool for queue '%s' shutdown timeout reached", wp.queue.name)
	}

	wp.isRunning = false
	wp.workers = wp.workers[:0]
	return nil
}

// IsRunning returns whether the worker pool is currently running
func (wp *WorkerPool) IsRunning() bool {
	wp.mutex.RLock()
	defer wp.mutex.RUnlock()
	return wp.isRunning
}

// GetWorkerCount returns the number of workers in the pool
func (wp *WorkerPool) GetWorkerCount() int {
	wp.mutex.RLock()
	defer wp.mutex.RUnlock()
	return len(wp.workers)
}

// Run is the main worker loop
func (w *Worker) Run() {
	defer w.wg.Done()

	w.mutex.Lock()
	w.isRunning = true
	w.mutex.Unlock()

	log.Printf("Worker %d started for queue '%s'", w.id, w.queue.name)

	for {
		select {
		case <-w.ctx.Done():
			log.Printf("Worker %d stopping for queue '%s'", w.id, w.queue.name)
			w.mutex.Lock()
			w.isRunning = false
			w.mutex.Unlock()
			return
		default:
			if err := w.processNextTask(); err != nil {
				if err == ErrQueueEmpty {
					// No tasks available, wait before polling again
					select {
					case <-w.ctx.Done():
						w.mutex.Lock()
						w.isRunning = false
						w.mutex.Unlock()
						return
					case <-time.After(w.queue.config.PollInterval):
						continue
					}
				} else {
					log.Printf("Worker %d error processing task: %v", w.id, err)
					// Brief pause on error to avoid tight error loops
					time.Sleep(time.Second)
				}
			}
		}
	}
}

// processNextTask attempts to process the next available task
func (w *Worker) processNextTask() error {
	// Dequeue task
	task, err := w.queue.operations.Dequeue(w.queue.name)
	if err != nil {
		return err
	}

	taskID := task.ID()
	log.Printf("Worker %d processing task %s of type %s", w.id, taskID, task.Type())

	// Execute task with timeout
	ctx, cancel := context.WithTimeout(w.ctx, 10*time.Minute) // TODO: make configurable
	defer cancel()

	startTime := time.Now()
	err = task.Execute(ctx)
	duration := time.Since(startTime)

	if err != nil {
		log.Printf("Worker %d: task %s failed after %v: %v", w.id, taskID, duration, err)

		// Handle task failure
		if err := w.handleTaskFailure(taskID, err.Error()); err != nil {
			log.Printf("Worker %d: failed to handle task failure for %s: %v", w.id, taskID, err)
		}
	} else {
		log.Printf("Worker %d: task %s completed successfully in %v", w.id, taskID, duration)

		// Mark task as completed
		if err := w.queue.operations.CompleteTask(w.queue.name, taskID); err != nil {
			log.Printf("Worker %d: failed to mark task %s as completed: %v", w.id, taskID, err)
		}
	}

	// Update queue metrics
	w.queue.updateMetrics(task.Type(), duration, err == nil)

	return nil
}

// handleTaskFailure determines whether to retry or fail a task permanently
func (w *Worker) handleTaskFailure(taskID, errorMsg string) error {
	// First move the task from processing to failed bucket
	if err := w.queue.operations.FailTask(w.queue.name, taskID, errorMsg); err != nil {
		return fmt.Errorf("failed to move task to failed bucket: %w", err)
	}

	// Then try to retry the task if it hasn't exceeded max retries
	if err := w.queue.operations.RetryTask(w.queue.name, taskID); err != nil {
		if err == ErrMaxRetriesExceeded {
			// Max retries exceeded, task remains in failed bucket
			log.Printf("Worker %d: task %s exceeded max retries, marked as permanently failed", w.id, taskID)
			return nil
		}
		return fmt.Errorf("failed to retry task: %w", err)
	}

	log.Printf("Worker %d: task %s queued for retry", w.id, taskID)
	return nil
}

// IsRunning returns whether this worker is currently running
func (w *Worker) IsRunning() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.isRunning
}

// GetID returns the worker's ID
func (w *Worker) GetID() int {
	return w.id
}

// scaleManager handles worker scaling commands via a channel (no mutexes for scaling)
func (wp *WorkerPool) scaleManager() {
	for {
		select {
		case <-wp.ctx.Done():
			return
		case cmd := <-wp.scaleCmdChan:
			switch cmd.action {
			case "add":
				cmd.respChan <- wp.addWorkers(cmd.count)
			case "remove":
				cmd.respChan <- wp.removeWorkers(cmd.count)
			default:
				cmd.respChan <- fmt.Errorf("unknown scale command: %s", cmd.action)
			}
		}
	}
}

// addWorkers adds the specified number of workers to the pool
func (wp *WorkerPool) addWorkers(count int) error {
	if count <= 0 {
		return fmt.Errorf("count must be positive, got %d", count)
	}

	wp.mutex.Lock()
	defer wp.mutex.Unlock()

	if !wp.isRunning {
		return fmt.Errorf("worker pool is not running")
	}

	for i := 0; i < count; i++ {
		wp.startWorkerUnlocked()
	}

	log.Printf("Added %d workers to queue '%s' (total: %d)", count, wp.queue.name, len(wp.workers))
	return nil
}

// removeWorkers removes the specified number of workers from the pool
func (wp *WorkerPool) removeWorkers(count int) error {
	if count <= 0 {
		return fmt.Errorf("count must be positive, got %d", count)
	}

	wp.mutex.Lock()
	defer wp.mutex.Unlock()

	if !wp.isRunning {
		return fmt.Errorf("worker pool is not running")
	}

	// Limit removal to current number of workers
	if count > len(wp.workers) {
		count = len(wp.workers)
	}

	// Cancel the last N workers
	workersToRemove := wp.workers[len(wp.workers)-count:]
	wp.workers = wp.workers[:len(wp.workers)-count]

	// Cancel their contexts to signal them to stop
	for _, worker := range workersToRemove {
		if worker.cancel != nil {
			worker.cancel()
		}
	}

	log.Printf("Removed %d workers from queue '%s' (total: %d)", count, wp.queue.name, len(wp.workers))
	return nil
}

// ScaleWorkers adds or removes workers (positive = add, negative = remove)
func (wp *WorkerPool) ScaleWorkers(delta int) error {
	if delta == 0 {
		return nil
	}

	action := "add"
	count := delta
	if delta < 0 {
		action = "remove"
		count = -delta
	}

	respChan := make(chan error, 1)
	cmd := scaleCommand{
		action:   action,
		count:    count,
		respChan: respChan,
	}

	// Send command (non-blocking with timeout)
	select {
	case wp.scaleCmdChan <- cmd:
		// Wait for response
		return <-respChan
	case <-time.After(5 * time.Second):
		return fmt.Errorf("timeout sending scale command")
	}
}

// SetWorkerCount sets the worker count to an absolute number
func (wp *WorkerPool) SetWorkerCount(targetCount int) error {
	if targetCount < 0 {
		return fmt.Errorf("target worker count cannot be negative")
	}

	currentCount := wp.GetWorkerCount()
	delta := targetCount - currentCount

	return wp.ScaleWorkers(delta)
}