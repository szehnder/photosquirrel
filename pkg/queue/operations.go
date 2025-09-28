package queue

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.etcd.io/bbolt"
)

// QueueOperations provides bbolt-specific queue operations
type QueueOperations struct {
	store    *BboltStore
	registry *TaskRegistry
}

func NewQueueOperations(store *BboltStore, registry *TaskRegistry) *QueueOperations {
	return &QueueOperations{
		store:    store,
		registry: registry,
	}
}

// Enqueue adds a task to the specified queue
func (qo *QueueOperations) Enqueue(queueName string, task Task) error {
	taskData := &TaskData{
		ID:        task.ID(),
		Type:      task.Type(),
		QueueName: queueName,
		Status:    TaskStatusPending,
		Priority:  task.Priority(),
		MaxRetries: task.MaxRetries(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	payload, err := task.Marshal()
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}
	taskData.Payload = payload

	return qo.store.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte("queues")).Bucket([]byte(queueName)).Bucket([]byte("pending"))
		if bucket == nil {
			// Create queue buckets if they don't exist
			if err := qo.store.CreateQueueBuckets(queueName); err != nil {
				return err
			}
			bucket = tx.Bucket([]byte("queues")).Bucket([]byte(queueName)).Bucket([]byte("pending"))
		}

		data, err := json.Marshal(taskData)
		if err != nil {
			return fmt.Errorf("failed to marshal task data: %w", err)
		}

		// Use priority as key prefix for natural ordering
		// Higher priority = lower number for bbolt sorting
		key := fmt.Sprintf("%010d_%s", 1000000-task.Priority(), task.ID())
		return bucket.Put([]byte(key), data)
	})
}

// Dequeue removes and returns the highest priority task from the queue
func (qo *QueueOperations) Dequeue(queueName string) (Task, error) {
	var taskData *TaskData
	var taskKey []byte

	err := qo.store.db.Update(func(tx *bbolt.Tx) error {
		pending := tx.Bucket([]byte("queues")).Bucket([]byte(queueName)).Bucket([]byte("pending"))
		processing := tx.Bucket([]byte("queues")).Bucket([]byte(queueName)).Bucket([]byte("processing"))

		if pending == nil || processing == nil {
			return ErrQueueNotFound
		}

		// Get highest priority task (first in bucket due to key ordering)
		c := pending.Cursor()
		k, v := c.First()
		if k == nil {
			return ErrQueueEmpty
		}

		// Parse task data
		taskData = &TaskData{}
		if err := json.Unmarshal(v, taskData); err != nil {
			return fmt.Errorf("failed to unmarshal task data: %w", err)
		}

		// Move from pending to processing
		taskData.Status = TaskStatusProcessing
		taskData.UpdatedAt = time.Now()

		data, err := json.Marshal(taskData)
		if err != nil {
			return fmt.Errorf("failed to marshal updated task data: %w", err)
		}

		taskKey = make([]byte, len(k))
		copy(taskKey, k)

		// Atomic move: add to processing, remove from pending
		if err := processing.Put(taskKey, data); err != nil {
			return fmt.Errorf("failed to move task to processing: %w", err)
		}
		return pending.Delete(taskKey)
	})

	if err != nil {
		return nil, err
	}

	// Reconstruct task from data
	return qo.reconstructTask(taskData)
}

// CompleteTask marks a task as completed
func (qo *QueueOperations) CompleteTask(queueName, taskID string) error {
	return qo.moveTask(queueName, taskID, "processing", "completed", "")
}

// FailTask marks a task as failed with an error message
func (qo *QueueOperations) FailTask(queueName, taskID, errorMsg string) error {
	return qo.moveTaskWithError(queueName, taskID, "processing", "failed", errorMsg)
}

// RetryTask moves a failed task back to pending for retry
func (qo *QueueOperations) RetryTask(queueName, taskID string) error {
	return qo.store.db.Update(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queueName))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		failedBucket := queueBucket.Bucket([]byte("failed"))
		pendingBucket := queueBucket.Bucket([]byte("pending"))

		// Find task in failed bucket
		c := failedBucket.Cursor()
		var taskKey, taskData []byte
		for k, v := c.First(); k != nil; k, v = c.Next() {
			if strings.HasSuffix(string(k), taskID) {
				taskKey = k
				taskData = v
				break
			}
		}

		if taskKey == nil {
			return ErrTaskNotFound
		}

		// Update task data
		var task TaskData
		if err := json.Unmarshal(taskData, &task); err != nil {
			return fmt.Errorf("failed to unmarshal task data: %w", err)
		}

		task.Status = TaskStatusPending
		task.RetryCount++
		task.UpdatedAt = time.Now()
		task.Error = "" // Clear previous error

		if task.RetryCount > task.MaxRetries {
			return ErrMaxRetriesExceeded
		}

		updatedData, err := json.Marshal(task)
		if err != nil {
			return fmt.Errorf("failed to marshal updated task data: %w", err)
		}

		// Atomic move back to pending
		if err := pendingBucket.Put(taskKey, updatedData); err != nil {
			return fmt.Errorf("failed to move task to pending: %w", err)
		}
		return failedBucket.Delete(taskKey)
	})
}

// moveTask moves a task between status buckets
func (qo *QueueOperations) moveTask(queueName, taskID, fromStatus, toStatus, errorMsg string) error {
	return qo.moveTaskWithError(queueName, taskID, fromStatus, toStatus, errorMsg)
}

// moveTaskWithError moves a task between status buckets and optionally sets an error message
func (qo *QueueOperations) moveTaskWithError(queueName, taskID, fromStatus, toStatus, errorMsg string) error {
	return qo.store.db.Update(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queueName))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		fromBucket := queueBucket.Bucket([]byte(fromStatus))
		toBucket := queueBucket.Bucket([]byte(toStatus))

		if fromBucket == nil || toBucket == nil {
			return fmt.Errorf("bucket not found: %s/%s or %s/%s", queueName, fromStatus, queueName, toStatus)
		}

		// Find task by scanning all keys (since we have priority prefix)
		c := fromBucket.Cursor()
		var taskKey, taskData []byte
		for k, v := c.First(); k != nil; k, v = c.Next() {
			if strings.HasSuffix(string(k), taskID) {
				taskKey = k
				taskData = v
				break
			}
		}

		if taskKey == nil {
			return ErrTaskNotFound
		}

		// Update task status
		var task TaskData
		if err := json.Unmarshal(taskData, &task); err != nil {
			return fmt.Errorf("failed to unmarshal task data: %w", err)
		}

		task.Status = TaskStatusFromString(toStatus)
		task.UpdatedAt = time.Now()
		if toStatus == "completed" {
			now := time.Now()
			task.ScheduledAt = &now
		}
		if errorMsg != "" {
			task.Error = errorMsg
		}

		updatedData, err := json.Marshal(task)
		if err != nil {
			return fmt.Errorf("failed to marshal updated task data: %w", err)
		}

		// Atomic move
		if err := toBucket.Put(taskKey, updatedData); err != nil {
			return fmt.Errorf("failed to move task to %s: %w", toStatus, err)
		}
		return fromBucket.Delete(taskKey)
	})
}

// reconstructTask creates a Task instance from TaskData
func (qo *QueueOperations) reconstructTask(taskData *TaskData) (Task, error) {
	task, err := qo.registry.CreateTask(taskData.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to create task of type %s: %w", taskData.Type, err)
	}

	if err := task.Unmarshal(taskData.Payload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task payload: %w", err)
	}

	return task, nil
}

// GetQueueSize returns the number of tasks in each status bucket
func (qo *QueueOperations) GetQueueSize(queueName string) (map[string]int, error) {
	sizes := make(map[string]int)

	err := qo.store.db.View(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queueName))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		for _, status := range []string{"pending", "processing", "completed", "failed"} {
			bucket := queueBucket.Bucket([]byte(status))
			if bucket != nil {
				sizes[status] = bucket.Stats().KeyN
			} else {
				sizes[status] = 0
			}
		}

		return nil
	})

	return sizes, err
}