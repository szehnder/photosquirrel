package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Task interface that all queue tasks must implement
type Task interface {
	ID() string
	Type() string
	QueueName() string
	Priority() int
	MaxRetries() int
	Execute(ctx context.Context) error
	Marshal() ([]byte, error)
	Unmarshal([]byte) error
}

type TaskStatus int

const (
	TaskStatusPending TaskStatus = iota
	TaskStatusProcessing
	TaskStatusCompleted
	TaskStatusFailed
	TaskStatusRetrying
)

func (ts TaskStatus) String() string {
	switch ts {
	case TaskStatusPending:
		return "pending"
	case TaskStatusProcessing:
		return "processing"
	case TaskStatusCompleted:
		return "completed"
	case TaskStatusFailed:
		return "failed"
	case TaskStatusRetrying:
		return "retrying"
	default:
		return "unknown"
	}
}

func TaskStatusFromString(s string) TaskStatus {
	switch s {
	case "pending":
		return TaskStatusPending
	case "processing":
		return TaskStatusProcessing
	case "completed":
		return TaskStatusCompleted
	case "failed":
		return TaskStatusFailed
	case "retrying":
		return TaskStatusRetrying
	default:
		return TaskStatusPending
	}
}

// TaskData represents the persistent data structure for tasks in bbolt
type TaskData struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	QueueName   string          `json:"queue_name"`
	Status      TaskStatus      `json:"status"`
	Priority    int             `json:"priority"`
	RetryCount  int             `json:"retry_count"`
	MaxRetries  int             `json:"max_retries"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	ScheduledAt *time.Time      `json:"scheduled_at,omitempty"`
	Payload     json.RawMessage `json:"payload"`
	Error       string          `json:"error,omitempty"`
}

// TaskFactory creates new task instances by type
type TaskFactory func() Task

// TaskRegistry manages task types and their factories
type TaskRegistry struct {
	factories map[string]TaskFactory
}

func NewTaskRegistry() *TaskRegistry {
	return &TaskRegistry{
		factories: make(map[string]TaskFactory),
	}
}

func (tr *TaskRegistry) RegisterTaskFactory(taskType string, factory TaskFactory) {
	tr.factories[taskType] = factory
}

func (tr *TaskRegistry) CreateTask(taskType string) (Task, error) {
	factory, exists := tr.factories[taskType]
	if !exists {
		return nil, fmt.Errorf("unknown task type: %s", taskType)
	}
	return factory(), nil
}

func (tr *TaskRegistry) GetRegisteredTypes() []string {
	types := make([]string, 0, len(tr.factories))
	for taskType := range tr.factories {
		types = append(types, taskType)
	}
	return types
}

// Common errors
var (
	ErrQueueEmpty     = fmt.Errorf("queue is empty")
	ErrTaskNotFound   = fmt.Errorf("task not found")
	ErrInvalidTask    = fmt.Errorf("invalid task")
	ErrQueueNotFound  = fmt.Errorf("queue not found")
	ErrMaxRetriesExceeded = fmt.Errorf("maximum retries exceeded")
)

// RetryPolicy defines how tasks should be retried
type RetryPolicy struct {
	MaxRetries   int
	BaseDelay    time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	Jitter       bool
}

func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries: 3,
		BaseDelay:  time.Second,
		MaxDelay:   time.Minute * 5,
		Multiplier: 2.0,
		Jitter:     true,
	}
}

// CalculateRetryDelay calculates the delay for a retry attempt
func (rp *RetryPolicy) CalculateRetryDelay(retryCount int) time.Duration {
	if retryCount <= 0 {
		return rp.BaseDelay
	}

	delay := float64(rp.BaseDelay)
	for i := 0; i < retryCount; i++ {
		delay *= rp.Multiplier
		if delay > float64(rp.MaxDelay) {
			delay = float64(rp.MaxDelay)
			break
		}
	}

	duration := time.Duration(delay)
	if rp.Jitter {
		// Add up to 10% jitter
		jitterFactor := float64(2*time.Now().UnixNano()%100-100) / 100.0
		jitter := time.Duration(float64(duration) * 0.1 * jitterFactor)
		duration += jitter
	}

	if duration > rp.MaxDelay {
		duration = rp.MaxDelay
	}
	if duration < 0 {
		duration = rp.BaseDelay
	}

	return duration
}