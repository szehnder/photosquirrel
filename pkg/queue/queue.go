package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.etcd.io/bbolt"
)

// Queue represents a single task queue with its workers and operations
type Queue struct {
	name        string
	store       *BboltStore
	operations  *QueueOperations
	workerPool  *WorkerPool
	config      QueueConfig
	metrics     *QueueMetrics
	metricsMux  sync.RWMutex
	taskRegistry *TaskRegistry
}

// QueueMetrics tracks queue performance and statistics
type QueueMetrics struct {
	PendingCount      int64         `json:"pending_count"`
	ProcessingCount   int64         `json:"processing_count"`
	CompletedCount    int64         `json:"completed_count"`
	FailedCount       int64         `json:"failed_count"`
	TotalProcessed    int64         `json:"total_processed"`
	AverageLatency    time.Duration `json:"average_latency"`
	LastUpdated       time.Time     `json:"last_updated"`
	TaskTypeMetrics   map[string]*TaskTypeMetrics `json:"task_type_metrics"`
}

// TaskTypeMetrics tracks metrics per task type
type TaskTypeMetrics struct {
	Processed      int64         `json:"processed"`
	Succeeded      int64         `json:"succeeded"`
	Failed         int64         `json:"failed"`
	AverageLatency time.Duration `json:"average_latency"`
	LastProcessed  time.Time     `json:"last_processed"`
}

func NewQueue(name string, store *BboltStore, config QueueConfig, registry *TaskRegistry) (*Queue, error) {
	// Ensure queue buckets exist
	if err := store.CreateQueueBuckets(name); err != nil {
		return nil, fmt.Errorf("failed to create queue buckets: %w", err)
	}

	operations := NewQueueOperations(store, registry)

	queue := &Queue{
		name:         name,
		store:        store,
		operations:   operations,
		config:       config,
		taskRegistry: registry,
		metrics: &QueueMetrics{
			TaskTypeMetrics: make(map[string]*TaskTypeMetrics),
			LastUpdated:     time.Now(),
		},
	}

	// Create worker pool
	queue.workerPool = NewWorkerPool(queue, config)

	// Load existing metrics from store
	if err := queue.loadMetrics(); err != nil {
		// Log error but don't fail queue creation
		fmt.Printf("Failed to load queue metrics: %v\n", err)
	}

	return queue, nil
}

// Enqueue adds a task to the queue
func (q *Queue) Enqueue(task Task) error {
	return q.operations.Enqueue(q.name, task)
}

// Start begins processing tasks with the worker pool
func (q *Queue) Start(ctx context.Context) error {
	// First recover any orphaned processing tasks
	if err := q.RecoverProcessingTasks(); err != nil {
		return fmt.Errorf("failed to recover processing tasks: %w", err)
	}

	// Start worker pool
	return q.workerPool.Start(ctx)
}

// Stop gracefully shuts down the queue and its workers
func (q *Queue) Stop() error {
	if q.workerPool != nil {
		return q.workerPool.Stop()
	}
	return nil
}

// GetMetrics returns current queue metrics
func (q *Queue) GetMetrics() *QueueMetrics {
	q.metricsMux.RLock()
	defer q.metricsMux.RUnlock()

	// Update counts from database
	sizes, err := q.operations.GetQueueSize(q.name)
	if err == nil {
		q.metrics.PendingCount = int64(sizes["pending"])
		q.metrics.ProcessingCount = int64(sizes["processing"])
		q.metrics.CompletedCount = int64(sizes["completed"])
		q.metrics.FailedCount = int64(sizes["failed"])
		q.metrics.TotalProcessed = q.metrics.CompletedCount + q.metrics.FailedCount
	}

	// Create a copy to avoid race conditions
	metricsCopy := *q.metrics
	metricsCopy.TaskTypeMetrics = make(map[string]*TaskTypeMetrics)
	for k, v := range q.metrics.TaskTypeMetrics {
		metricsCopy.TaskTypeMetrics[k] = &TaskTypeMetrics{
			Processed:      v.Processed,
			Succeeded:      v.Succeeded,
			Failed:         v.Failed,
			AverageLatency: v.AverageLatency,
			LastProcessed:  v.LastProcessed,
		}
	}

	return &metricsCopy
}

// updateMetrics updates internal metrics after task processing
func (q *Queue) updateMetrics(taskType string, duration time.Duration, success bool) {
	q.metricsMux.Lock()
	defer q.metricsMux.Unlock()

	// Update task type metrics
	if q.metrics.TaskTypeMetrics[taskType] == nil {
		q.metrics.TaskTypeMetrics[taskType] = &TaskTypeMetrics{}
	}

	taskMetrics := q.metrics.TaskTypeMetrics[taskType]
	taskMetrics.Processed++
	taskMetrics.LastProcessed = time.Now()

	if success {
		taskMetrics.Succeeded++
	} else {
		taskMetrics.Failed++
	}

	// Update average latency (simple moving average)
	if taskMetrics.AverageLatency == 0 {
		taskMetrics.AverageLatency = duration
	} else {
		taskMetrics.AverageLatency = (taskMetrics.AverageLatency + duration) / 2
	}

	// Update overall average latency
	if q.metrics.AverageLatency == 0 {
		q.metrics.AverageLatency = duration
	} else {
		q.metrics.AverageLatency = (q.metrics.AverageLatency + duration) / 2
	}

	q.metrics.LastUpdated = time.Now()

	// Persist metrics to store (asynchronously to avoid blocking)
	go q.saveMetrics()
}

// RecoverProcessingTasks moves orphaned processing tasks back to pending
func (q *Queue) RecoverProcessingTasks() error {
	return q.store.db.Update(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name))
		if queueBucket == nil {
			return nil // Queue doesn't exist yet
		}

		processing := queueBucket.Bucket([]byte("processing"))
		pending := queueBucket.Bucket([]byte("pending"))

		if processing == nil || pending == nil {
			return nil
		}

		c := processing.Cursor()
		var tasksToRecover [][]byte

		for k, v := c.First(); k != nil; k, v = c.Next() {
			var task TaskData
			if err := json.Unmarshal(v, &task); err != nil {
				continue // Skip corrupted tasks
			}

			// Reset status and increment retry count
			task.Status = TaskStatusPending
			task.RetryCount++
			task.UpdatedAt = time.Now()

			if task.RetryCount > task.MaxRetries {
				// Move to failed bucket
				task.Status = TaskStatusFailed
				task.Error = "Max retries exceeded during recovery"
				failedData, _ := json.Marshal(task)
				queueBucket.Bucket([]byte("failed")).Put(k, failedData)
			} else {
				// Move back to pending
				retryData, _ := json.Marshal(task)
				pending.Put(k, retryData)
			}

			tasksToRecover = append(tasksToRecover, k)
		}

		// Remove from processing bucket
		for _, key := range tasksToRecover {
			processing.Delete(key)
		}

		if len(tasksToRecover) > 0 {
			fmt.Printf("Recovered %d processing tasks for queue '%s'\n", len(tasksToRecover), q.name)
		}

		return nil
	})
}

// CleanupOldTasks removes completed and failed tasks older than the specified duration
func (q *Queue) CleanupOldTasks(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)

	return q.store.db.Update(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name))
		if queueBucket == nil {
			return nil
		}

		cleanedCount := 0
		for _, status := range []string{"completed", "failed"} {
			bucket := queueBucket.Bucket([]byte(status))
			if bucket == nil {
				continue
			}

			c := bucket.Cursor()
			var keysToDelete [][]byte

			for k, v := c.First(); k != nil; k, v = c.Next() {
				var task TaskData
				if err := json.Unmarshal(v, &task); err != nil {
					continue
				}

				if task.UpdatedAt.Before(cutoff) {
					keysToDelete = append(keysToDelete, k)
				}
			}

			for _, key := range keysToDelete {
				bucket.Delete(key)
				cleanedCount++
			}
		}

		if cleanedCount > 0 {
			fmt.Printf("Cleaned up %d old tasks from queue '%s'\n", cleanedCount, q.name)
		}

		return nil
	})
}

// loadMetrics loads metrics from the bbolt store
func (q *Queue) loadMetrics() error {
	return q.store.db.View(func(tx *bbolt.Tx) error {
		metricsBucket := tx.Bucket([]byte("metrics"))
		if metricsBucket == nil {
			return nil
		}

		statsBucket := metricsBucket.Bucket([]byte("stats"))
		if statsBucket == nil {
			return nil
		}

		data := statsBucket.Get([]byte(q.name))
		if data == nil {
			return nil // No metrics stored yet
		}

		return json.Unmarshal(data, q.metrics)
	})
}

// saveMetrics persists metrics to the bbolt store
func (q *Queue) saveMetrics() error {
	q.metricsMux.RLock()
	metrics := *q.metrics
	q.metricsMux.RUnlock()

	return q.store.db.Update(func(tx *bbolt.Tx) error {
		metricsBucket := tx.Bucket([]byte("metrics"))
		statsBucket, err := metricsBucket.CreateBucketIfNotExists([]byte("stats"))
		if err != nil {
			return err
		}

		data, err := json.Marshal(metrics)
		if err != nil {
			return err
		}

		return statsBucket.Put([]byte(q.name), data)
	})
}

// GetName returns the queue name
func (q *Queue) GetName() string {
	return q.name
}

// IsRunning returns whether the queue's worker pool is running
func (q *Queue) IsRunning() bool {
	return q.workerPool != nil && q.workerPool.IsRunning()
}

// RecoverStuckTasks finds tasks stuck in processing state and moves them back to pending
func (q *Queue) RecoverStuckTasks(stuckThreshold time.Duration) (int, error) {
	recovered := 0
	cutoffTime := time.Now().Add(-stuckThreshold)

	err := q.store.db.Update(func(tx *bbolt.Tx) error {
		processingBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name)).Bucket([]byte("processing"))
		pendingBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name)).Bucket([]byte("pending"))

		if processingBucket == nil || pendingBucket == nil {
			return nil // Buckets don't exist yet
		}

		var stuckTasks []struct {
			key  []byte
			data []byte
		}

		// Find stuck tasks
		cursor := processingBucket.Cursor()
		for k, v := cursor.First(); k != nil; k, v = cursor.Next() {
			var taskData TaskData
			if err := json.Unmarshal(v, &taskData); err != nil {
				continue // Skip malformed tasks
			}

			// Check if task has been processing too long
			if taskData.UpdatedAt.Before(cutoffTime) {
				fmt.Printf("Found stuck task: %s (type: %s, processing since: %v)\n",
					taskData.ID, taskData.Type, taskData.UpdatedAt)

				// Mark as pending and increase retry count
				taskData.Status = TaskStatusPending
				taskData.RetryCount++
				taskData.UpdatedAt = time.Now()

				updatedData, err := json.Marshal(taskData)
				if err != nil {
					continue // Skip if marshal fails
				}

				stuckTasks = append(stuckTasks, struct {
					key  []byte
					data []byte
				}{
					key:  append([]byte(nil), k...), // Copy key
					data: updatedData,
				})
			}
		}

		// Move stuck tasks back to pending
		for _, task := range stuckTasks {
			// Delete from processing
			if err := processingBucket.Delete(task.key); err != nil {
				return fmt.Errorf("failed to delete stuck task from processing: %w", err)
			}

			// Add to pending (create new priority-based key)
			var taskData TaskData
			if err := json.Unmarshal(task.data, &taskData); err != nil {
				continue
			}

			// Use priority as key prefix for natural ordering
			pendingKey := fmt.Sprintf("%010d_%s", 1000000-taskData.Priority, taskData.ID)
			if err := pendingBucket.Put([]byte(pendingKey), task.data); err != nil {
				return fmt.Errorf("failed to add recovered task to pending: %w", err)
			}

			recovered++
		}

		return nil
	})

	return recovered, err
}

// SetWorkerCount sets the worker count for this queue
func (q *Queue) SetWorkerCount(count int) error {
	if q.workerPool == nil {
		return fmt.Errorf("worker pool not initialized")
	}
	return q.workerPool.SetWorkerCount(count)
}

// ScaleWorkers scales workers by delta (positive = add, negative = remove)
func (q *Queue) ScaleWorkers(delta int) error {
	if q.workerPool == nil {
		return fmt.Errorf("worker pool not initialized")
	}
	return q.workerPool.ScaleWorkers(delta)
}

// GetWorkerCount returns the current number of workers
func (q *Queue) GetWorkerCount() int {
	if q.workerPool == nil {
		return 0
	}
	return q.workerPool.GetWorkerCount()
}