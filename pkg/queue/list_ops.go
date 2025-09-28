package queue

import (
	"encoding/json"
	"sort"
	"strings"
	"time"

	"go.etcd.io/bbolt"
)

// TaskListItem represents a task in a list view
type TaskListItem struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Status      string                 `json:"status"`
	Priority    int                    `json:"priority"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Payload     map[string]interface{} `json:"payload,omitempty"`
}

// TaskSortBy defines how tasks should be sorted
type TaskSortBy string

const (
	SortByCreatedAt  TaskSortBy = "created_at"
	SortByUpdatedAt  TaskSortBy = "updated_at"
	SortByPriority   TaskSortBy = "priority"
	SortByRetryCount TaskSortBy = "retry_count"
	SortByType       TaskSortBy = "type"
)

// TaskFilter defines filtering criteria for tasks
type TaskFilter struct {
	Search   string
	TaskType string
	FromDate *time.Time
	ToDate   *time.Time
}

// listTasksWithPagination returns paginated tasks for a queue with filtering and sorting
func (ms *MonitoringServer) listTasksWithPagination(queue *Queue, status string, page, limit int, search, sortBy string) ([]TaskListItem, int, error) {
	var tasks []TaskListItem
	var total int

	err := queue.store.db.View(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queue.name))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		statusBucket := queueBucket.Bucket([]byte(status))
		if statusBucket == nil {
			return nil // Status bucket doesn't exist, return empty result
		}

		// Collect all tasks first
		var allTasks []TaskListItem
		c := statusBucket.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			var taskData TaskData
			if err := json.Unmarshal(v, &taskData); err != nil {
				continue // Skip corrupted tasks
			}

			// Apply search filter
			if search != "" && !ms.matchesSearch(taskData, search) {
				continue
			}

			// Convert to list item
			task := TaskListItem{
				ID:          taskData.ID,
				Type:        taskData.Type,
				Status:      taskData.Status.String(),
				Priority:    taskData.Priority,
				RetryCount:  taskData.RetryCount,
				MaxRetries:  taskData.MaxRetries,
				CreatedAt:   taskData.CreatedAt,
				UpdatedAt:   taskData.UpdatedAt,
				ScheduledAt: taskData.ScheduledAt,
				Error:       taskData.Error,
			}

			// Unmarshal payload for display (optional - can be expensive)
			if len(taskData.Payload) > 0 {
				var payload map[string]interface{}
				if err := json.Unmarshal(taskData.Payload, &payload); err == nil {
					task.Payload = payload
				}
			}

			allTasks = append(allTasks, task)
		}

		total = len(allTasks)

		// Sort tasks
		ms.sortTasks(allTasks, TaskSortBy(sortBy))

		// Apply pagination
		start := (page - 1) * limit
		end := start + limit

		if start >= len(allTasks) {
			tasks = []TaskListItem{}
		} else {
			if end > len(allTasks) {
				end = len(allTasks)
			}
			tasks = allTasks[start:end]
		}

		return nil
	})

	return tasks, total, err
}

// matchesSearch checks if a task matches the search criteria
func (ms *MonitoringServer) matchesSearch(task TaskData, search string) bool {
	search = strings.ToLower(search)

	// Search in ID
	if strings.Contains(strings.ToLower(task.ID), search) {
		return true
	}

	// Search in Type
	if strings.Contains(strings.ToLower(task.Type), search) {
		return true
	}

	// Search in Error message
	if strings.Contains(strings.ToLower(task.Error), search) {
		return true
	}

	// Search in payload (basic string matching)
	if len(task.Payload) > 0 {
		payloadStr := string(task.Payload)
		if strings.Contains(strings.ToLower(payloadStr), search) {
			return true
		}
	}

	return false
}

// sortTasks sorts a slice of tasks based on the specified criteria
func (ms *MonitoringServer) sortTasks(tasks []TaskListItem, sortBy TaskSortBy) {
	switch sortBy {
	case SortByCreatedAt:
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].CreatedAt.After(tasks[j].CreatedAt)
		})
	case SortByUpdatedAt:
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].UpdatedAt.After(tasks[j].UpdatedAt)
		})
	case SortByPriority:
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].Priority > tasks[j].Priority
		})
	case SortByRetryCount:
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].RetryCount > tasks[j].RetryCount
		})
	case SortByType:
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].Type < tasks[j].Type
		})
	default:
		// Default to created_at descending
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].CreatedAt.After(tasks[j].CreatedAt)
		})
	}
}

// getTaskByID finds a task by ID across all status buckets
func (ms *MonitoringServer) getTaskByID(queue *Queue, taskID string) (*TaskListItem, error) {
	var task *TaskListItem

	err := queue.store.db.View(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queue.name))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		// Search in all status buckets
		for _, status := range []string{"pending", "processing", "completed", "failed"} {
			statusBucket := queueBucket.Bucket([]byte(status))
			if statusBucket == nil {
				continue
			}

			c := statusBucket.Cursor()
			for k, v := c.First(); k != nil; k, v = c.Next() {
				if strings.HasSuffix(string(k), taskID) {
					var taskData TaskData
					if err := json.Unmarshal(v, &taskData); err != nil {
						continue
					}

					if taskData.ID == taskID {
						task = &TaskListItem{
							ID:          taskData.ID,
							Type:        taskData.Type,
							Status:      taskData.Status.String(),
							Priority:    taskData.Priority,
							RetryCount:  taskData.RetryCount,
							MaxRetries:  taskData.MaxRetries,
							CreatedAt:   taskData.CreatedAt,
							UpdatedAt:   taskData.UpdatedAt,
							ScheduledAt: taskData.ScheduledAt,
							Error:       taskData.Error,
						}

						// Include full payload for detailed view
						if len(taskData.Payload) > 0 {
							var payload map[string]interface{}
							if err := json.Unmarshal(taskData.Payload, &payload); err == nil {
								task.Payload = payload
							}
						}

						return nil
					}
				}
			}
		}

		return ErrTaskNotFound
	})

	return task, err
}

// deleteTaskByID deletes a task by ID from any status bucket
func (ms *MonitoringServer) deleteTaskByID(queue *Queue, taskID string) error {
	return queue.store.db.Update(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queue.name))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		// Search in all status buckets
		for _, status := range []string{"pending", "processing", "completed", "failed"} {
			statusBucket := queueBucket.Bucket([]byte(status))
			if statusBucket == nil {
				continue
			}

			c := statusBucket.Cursor()
			for k, v := c.First(); k != nil; k, v = c.Next() {
				if strings.HasSuffix(string(k), taskID) {
					var taskData TaskData
					if err := json.Unmarshal(v, &taskData); err != nil {
						continue
					}

					if taskData.ID == taskID {
						return statusBucket.Delete(k)
					}
				}
			}
		}

		return ErrTaskNotFound
	})
}

// clearTasksByStatus removes all tasks with the specified status
func (ms *MonitoringServer) clearTasksByStatus(queue *Queue, status string) (int, error) {
	count := 0

	err := queue.store.db.Update(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queue.name))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		statusBucket := queueBucket.Bucket([]byte(status))
		if statusBucket == nil {
			return nil // No tasks to clear
		}

		// Collect all keys first to avoid modification during iteration
		var keysToDelete [][]byte
		c := statusBucket.Cursor()
		for k, _ := c.First(); k != nil; k, _ = c.Next() {
			keysToDelete = append(keysToDelete, append([]byte(nil), k...))
		}

		// Delete all collected keys
		for _, key := range keysToDelete {
			if err := statusBucket.Delete(key); err != nil {
				return err
			}
			count++
		}

		return nil
	})

	return count, err
}

// GetTaskHistory returns historical data for tasks (for analytics)
func (ms *MonitoringServer) GetTaskHistory(queueName string, hours int) ([]map[string]interface{}, error) {
	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		return nil, err
	}

	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)
	var history []map[string]interface{}

	err = queue.store.db.View(func(tx *bbolt.Tx) error {
		queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queue.name))
		if queueBucket == nil {
			return ErrQueueNotFound
		}

		// Collect completed and failed tasks within the time window
		for _, status := range []string{"completed", "failed"} {
			statusBucket := queueBucket.Bucket([]byte(status))
			if statusBucket == nil {
				continue
			}

			c := statusBucket.Cursor()
			for k, v := c.First(); k != nil; k, v = c.Next() {
				var taskData TaskData
				if err := json.Unmarshal(v, &taskData); err != nil {
					continue
				}

				if taskData.UpdatedAt.After(cutoff) {
					duration := taskData.UpdatedAt.Sub(taskData.CreatedAt)

					history = append(history, map[string]interface{}{
						"id":         taskData.ID,
						"type":       taskData.Type,
						"status":     taskData.Status.String(),
						"created_at": taskData.CreatedAt.Unix(),
						"updated_at": taskData.UpdatedAt.Unix(),
						"duration":   duration.Milliseconds(),
						"retries":    taskData.RetryCount,
					})
				}
			}
		}

		return nil
	})

	// Sort by update time
	sort.Slice(history, func(i, j int) bool {
		return history[i]["updated_at"].(int64) > history[j]["updated_at"].(int64)
	})

	return history, err
}

// GetQueueSizes returns current sizes for all status buckets
func (ms *MonitoringServer) GetQueueSizes(queueName string) (map[string]int, error) {
	queue, err := ms.manager.GetQueue(queueName)
	if err != nil {
		return nil, err
	}

	return queue.operations.GetQueueSize(queueName)
}