package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock task implementation for testing
type MockTask struct {
	id         string
	taskType   string
	queueName  string
	priority   int
	maxRetries int
	executed   bool
	shouldFail bool
	payload    map[string]interface{}
}

func NewMockTask(id, taskType, queueName string) *MockTask {
	return &MockTask{
		id:         id,
		taskType:   taskType,
		queueName:  queueName,
		priority:   0,
		maxRetries: 3,
		payload:    make(map[string]interface{}),
	}
}

func (mt *MockTask) ID() string             { return mt.id }
func (mt *MockTask) Type() string           { return mt.taskType }
func (mt *MockTask) QueueName() string      { return mt.queueName }
func (mt *MockTask) Priority() int          { return mt.priority }
func (mt *MockTask) MaxRetries() int        { return mt.maxRetries }

func (mt *MockTask) Execute(ctx context.Context) error {
	mt.executed = true
	if mt.shouldFail {
		return fmt.Errorf("mock task failed")
	}
	return nil
}

func (mt *MockTask) Marshal() ([]byte, error) {
	data := map[string]interface{}{
		"id":         mt.id,
		"type":       mt.taskType,
		"queue":      mt.queueName,
		"priority":   mt.priority,
		"maxRetries": mt.maxRetries,
		"shouldFail": mt.shouldFail,
		"payload":    mt.payload,
	}
	return json.Marshal(data)
}

func (mt *MockTask) Unmarshal(data []byte) error {
	var taskData map[string]interface{}
	if err := json.Unmarshal(data, &taskData); err != nil {
		return err
	}

	if id, ok := taskData["id"].(string); ok {
		mt.id = id
	}
	if taskType, ok := taskData["type"].(string); ok {
		mt.taskType = taskType
	}
	if queue, ok := taskData["queue"].(string); ok {
		mt.queueName = queue
	}
	if priority, ok := taskData["priority"].(float64); ok {
		mt.priority = int(priority)
	}
	if maxRetries, ok := taskData["maxRetries"].(float64); ok {
		mt.maxRetries = int(maxRetries)
	}
	if shouldFail, ok := taskData["shouldFail"].(bool); ok {
		mt.shouldFail = shouldFail
	}
	if payload, ok := taskData["payload"].(map[string]interface{}); ok {
		mt.payload = payload
	}

	return nil
}

func (mt *MockTask) SetShouldFail(fail bool) {
	mt.shouldFail = fail
}

func (mt *MockTask) SetPriority(priority int) {
	mt.priority = priority
}

func (mt *MockTask) SetPayload(key string, value interface{}) {
	mt.payload[key] = value
}

func (mt *MockTask) GetPayload(key string) interface{} {
	return mt.payload[key]
}

func TestTaskStatus(t *testing.T) {
	tests := []struct {
		status   TaskStatus
		expected string
	}{
		{TaskStatusPending, "pending"},
		{TaskStatusProcessing, "processing"},
		{TaskStatusCompleted, "completed"},
		{TaskStatusFailed, "failed"},
		{TaskStatusRetrying, "retrying"},
		{TaskStatus(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Status_%s", tt.expected), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.status.String())
		})
	}
}

func TestTaskStatusFromString(t *testing.T) {
	tests := []struct {
		input    string
		expected TaskStatus
	}{
		{"pending", TaskStatusPending},
		{"processing", TaskStatusProcessing},
		{"completed", TaskStatusCompleted},
		{"failed", TaskStatusFailed},
		{"retrying", TaskStatusRetrying},
		{"unknown", TaskStatusPending}, // Default case
		{"", TaskStatusPending},        // Default case
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("String_%s", tt.input), func(t *testing.T) {
			assert.Equal(t, tt.expected, TaskStatusFromString(tt.input))
		})
	}
}

func TestTaskRegistry(t *testing.T) {
	registry := NewTaskRegistry()

	t.Run("RegisterAndCreateTask", func(t *testing.T) {
		// Register a mock task factory
		registry.RegisterTaskFactory("mock", func() Task {
			return NewMockTask("test", "mock", "default")
		})

		// Create task
		task, err := registry.CreateTask("mock")
		require.NoError(t, err)
		require.NotNil(t, task)

		mockTask := task.(*MockTask)
		assert.Equal(t, "test", mockTask.ID())
		assert.Equal(t, "mock", mockTask.Type())
		assert.Equal(t, "default", mockTask.QueueName())
	})

	t.Run("CreateUnknownTask", func(t *testing.T) {
		task, err := registry.CreateTask("unknown")
		assert.Error(t, err)
		assert.Nil(t, task)
		assert.Contains(t, err.Error(), "unknown task type")
	})

	t.Run("GetRegisteredTypes", func(t *testing.T) {
		// Register multiple task types
		registry.RegisterTaskFactory("type1", func() Task {
			return NewMockTask("", "type1", "")
		})
		registry.RegisterTaskFactory("type2", func() Task {
			return NewMockTask("", "type2", "")
		})

		types := registry.GetRegisteredTypes()
		assert.Contains(t, types, "mock")
		assert.Contains(t, types, "type1")
		assert.Contains(t, types, "type2")
		assert.Len(t, types, 3)
	})
}

func TestMockTask(t *testing.T) {
	task := NewMockTask("test-id", "test-type", "test-queue")

	t.Run("BasicProperties", func(t *testing.T) {
		assert.Equal(t, "test-id", task.ID())
		assert.Equal(t, "test-type", task.Type())
		assert.Equal(t, "test-queue", task.QueueName())
		assert.Equal(t, 0, task.Priority())
		assert.Equal(t, 3, task.MaxRetries())
		assert.False(t, task.executed)
	})

	t.Run("Execute_Success", func(t *testing.T) {
		ctx := context.Background()
		err := task.Execute(ctx)
		assert.NoError(t, err)
		assert.True(t, task.executed)
	})

	t.Run("Execute_Failure", func(t *testing.T) {
		failingTask := NewMockTask("fail-id", "fail-type", "fail-queue")
		failingTask.SetShouldFail(true)

		ctx := context.Background()
		err := failingTask.Execute(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "mock task failed")
		assert.True(t, failingTask.executed)
	})

	t.Run("SetPriority", func(t *testing.T) {
		task.SetPriority(10)
		assert.Equal(t, 10, task.Priority())
	})

	t.Run("PayloadOperations", func(t *testing.T) {
		task.SetPayload("key1", "value1")
		task.SetPayload("key2", 42)
		task.SetPayload("key3", true)

		assert.Equal(t, "value1", task.GetPayload("key1"))
		assert.Equal(t, 42, task.GetPayload("key2"))
		assert.Equal(t, true, task.GetPayload("key3"))
		assert.Nil(t, task.GetPayload("nonexistent"))
	})
}

func TestTaskSerialization(t *testing.T) {
	original := NewMockTask("serialize-test", "serialize-type", "serialize-queue")
	original.SetPriority(5)
	original.SetShouldFail(true)
	original.SetPayload("test-key", "test-value")
	original.SetPayload("number", 123)

	t.Run("Marshal", func(t *testing.T) {
		data, err := original.Marshal()
		require.NoError(t, err)
		assert.Greater(t, len(data), 0)

		// Verify JSON structure
		var jsonData map[string]interface{}
		err = json.Unmarshal(data, &jsonData)
		require.NoError(t, err)

		assert.Equal(t, "serialize-test", jsonData["id"])
		assert.Equal(t, "serialize-type", jsonData["type"])
		assert.Equal(t, "serialize-queue", jsonData["queue"])
		assert.Equal(t, float64(5), jsonData["priority"])
		assert.Equal(t, true, jsonData["shouldFail"])
	})

	t.Run("Unmarshal", func(t *testing.T) {
		data, err := original.Marshal()
		require.NoError(t, err)

		restored := NewMockTask("", "", "")
		err = restored.Unmarshal(data)
		require.NoError(t, err)

		assert.Equal(t, original.ID(), restored.ID())
		assert.Equal(t, original.Type(), restored.Type())
		assert.Equal(t, original.QueueName(), restored.QueueName())
		assert.Equal(t, original.Priority(), restored.Priority())
		assert.Equal(t, original.MaxRetries(), restored.MaxRetries())
		assert.Equal(t, original.shouldFail, restored.shouldFail)
		assert.Equal(t, original.GetPayload("test-key"), restored.GetPayload("test-key"))
		// JSON unmarshaling converts numbers to float64
		assert.Equal(t, float64(123), restored.GetPayload("number"))
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		task := NewMockTask("", "", "")
		err := task.Unmarshal([]byte("invalid json"))
		assert.Error(t, err)
	})
}

func TestTaskData(t *testing.T) {
	now := time.Now()
	scheduledTime := now.Add(time.Hour)

	taskData := TaskData{
		ID:          "data-test",
		Type:        "data-type",
		QueueName:   "data-queue",
		Status:      TaskStatusPending,
		Priority:    5,
		RetryCount:  1,
		MaxRetries:  3,
		CreatedAt:   now,
		UpdatedAt:   now,
		ScheduledAt: &scheduledTime,
		Payload:     json.RawMessage(`{"key": "value"}`),
		Error:       "test error",
	}

	t.Run("Serialization", func(t *testing.T) {
		data, err := json.Marshal(taskData)
		require.NoError(t, err)

		var restored TaskData
		err = json.Unmarshal(data, &restored)
		require.NoError(t, err)

		assert.Equal(t, taskData.ID, restored.ID)
		assert.Equal(t, taskData.Type, restored.Type)
		assert.Equal(t, taskData.QueueName, restored.QueueName)
		assert.Equal(t, taskData.Status, restored.Status)
		assert.Equal(t, taskData.Priority, restored.Priority)
		assert.Equal(t, taskData.RetryCount, restored.RetryCount)
		assert.Equal(t, taskData.MaxRetries, restored.MaxRetries)
		assert.Equal(t, taskData.Error, restored.Error)
		// JSON might reformat without spaces
		assert.JSONEq(t, string(taskData.Payload), string(restored.Payload))

		// Time comparison with tolerance
		assert.WithinDuration(t, taskData.CreatedAt, restored.CreatedAt, time.Millisecond)
		assert.WithinDuration(t, taskData.UpdatedAt, restored.UpdatedAt, time.Millisecond)
		require.NotNil(t, restored.ScheduledAt)
		assert.WithinDuration(t, *taskData.ScheduledAt, *restored.ScheduledAt, time.Millisecond)
	})
}

func TestRetryPolicy(t *testing.T) {
	t.Run("DefaultRetryPolicy", func(t *testing.T) {
		policy := DefaultRetryPolicy()
		assert.Equal(t, 3, policy.MaxRetries)
		assert.Equal(t, time.Second, policy.BaseDelay)
		assert.Equal(t, time.Minute*5, policy.MaxDelay)
		assert.Equal(t, 2.0, policy.Multiplier)
		assert.True(t, policy.Jitter)
	})

	t.Run("CalculateRetryDelay", func(t *testing.T) {
		policy := RetryPolicy{
			MaxRetries: 5,
			BaseDelay:  time.Second,
			MaxDelay:   time.Minute,
			Multiplier: 2.0,
			Jitter:     false, // Disable jitter for predictable testing
		}

		tests := []struct {
			retryCount int
			expected   time.Duration
		}{
			{0, time.Second},
			{1, 2 * time.Second},
			{2, 4 * time.Second},
			{3, 8 * time.Second},
			{4, 16 * time.Second},
			{5, 32 * time.Second},
			{6, time.Minute}, // Should cap at MaxDelay
			{10, time.Minute}, // Should cap at MaxDelay
		}

		for _, tt := range tests {
			t.Run(fmt.Sprintf("Retry_%d", tt.retryCount), func(t *testing.T) {
				delay := policy.CalculateRetryDelay(tt.retryCount)
				assert.Equal(t, tt.expected, delay)
			})
		}
	})

	t.Run("CalculateRetryDelay_WithJitter", func(t *testing.T) {
		policy := RetryPolicy{
			BaseDelay:  time.Second,
			MaxDelay:   time.Minute,
			Multiplier: 2.0,
			Jitter:     true,
		}

		baseDelay := policy.CalculateRetryDelay(0)
		// With jitter, should be close to base delay but not exactly the same
		assert.True(t, baseDelay >= time.Millisecond*900) // 90% of base
		assert.True(t, baseDelay <= time.Millisecond*1100) // 110% of base
	})

	t.Run("CalculateRetryDelay_NegativeRetryCount", func(t *testing.T) {
		policy := DefaultRetryPolicy()
		delay := policy.CalculateRetryDelay(-1)
		assert.Equal(t, policy.BaseDelay, delay)
	})
}

func TestErrorTypes(t *testing.T) {
	errors := []error{
		ErrQueueEmpty,
		ErrTaskNotFound,
		ErrInvalidTask,
		ErrQueueNotFound,
		ErrMaxRetriesExceeded,
	}

	for _, err := range errors {
		assert.Error(t, err)
		assert.NotEmpty(t, err.Error())
	}
}

// Benchmark tests
func BenchmarkTaskSerialization(b *testing.B) {
	task := NewMockTask("bench-test", "bench-type", "bench-queue")
	task.SetPriority(5)
	task.SetPayload("key1", "value1")
	task.SetPayload("key2", 42)

	b.Run("Marshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := task.Marshal()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	data, _ := task.Marshal()
	b.Run("Unmarshal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			newTask := NewMockTask("", "", "")
			err := newTask.Unmarshal(data)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkRetryDelayCalculation(b *testing.B) {
	policy := DefaultRetryPolicy()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = policy.CalculateRetryDelay(i % 10)
	}
}

func BenchmarkTaskRegistryOperations(b *testing.B) {
	registry := NewTaskRegistry()
	registry.RegisterTaskFactory("bench-task", func() Task {
		return NewMockTask("bench", "bench-task", "bench-queue")
	})

	b.Run("CreateTask", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := registry.CreateTask("bench-task")
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("GetRegisteredTypes", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = registry.GetRegisteredTypes()
		}
	})
}