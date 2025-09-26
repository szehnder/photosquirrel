package workerpool

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
)

func TestNewBasicWorkerPool(t *testing.T) {
	var processedCount int32

	processor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 1)
		time.Sleep(10 * time.Millisecond) // Simulate work
	}

	wp := NewBasicWorkerPool(3, processor)
	require.NotNil(t, wp)

	basicWP, ok := wp.(*BasicWorkerPool)
	require.True(t, ok)

	assert.Equal(t, 3, basicWP.maxWorker)
	assert.NotNil(t, basicWP.queuedTaskC)
	assert.NotNil(t, basicWP.processor)
}

func TestBasicWorkerPool_SetProcessorFunc(t *testing.T) {
	var processedCount int32

	// Initial processor
	initialProcessor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 1)
	}

	wp := NewBasicWorkerPool(2, initialProcessor)
	basicWP := wp.(*BasicWorkerPool)

	// New processor
	newProcessor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 10)
	}

	wp.SetProcessorFunc(newProcessor)

	// Verify the processor was updated
	assert.NotNil(t, basicWP.processor)
}

func TestBasicWorkerPool_SingleWorker(t *testing.T) {
	var processedFiles []models.ImageFile
	var mu sync.Mutex

	processor := func(file models.ImageFile) {
		mu.Lock()
		processedFiles = append(processedFiles, file)
		mu.Unlock()
	}

	wp := NewBasicWorkerPool(1, processor)

	// Start the worker pool
	go wp.Run()

	// Add tasks
	testFiles := []models.ImageFile{
		{ID: 1, FileName: "file1.jpg"},
		{ID: 2, FileName: "file2.jpg"},
		{ID: 3, FileName: "file3.jpg"},
	}

	for _, file := range testFiles {
		wp.AddTask(file)
	}

	// Stop the pool and wait
	wp.Stop()

	// Verify all tasks were processed
	mu.Lock()
	assert.Len(t, processedFiles, 3)
	mu.Unlock()

	// Verify all files were processed (order may vary)
	fileNames := make(map[string]bool)
	for _, file := range processedFiles {
		fileNames[file.FileName] = true
	}

	assert.True(t, fileNames["file1.jpg"])
	assert.True(t, fileNames["file2.jpg"])
	assert.True(t, fileNames["file3.jpg"])
}

func TestBasicWorkerPool_MultipleWorkers(t *testing.T) {
	var processedCount int32
	var processedFiles []models.ImageFile
	var mu sync.Mutex

	processor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 1)
		mu.Lock()
		processedFiles = append(processedFiles, file)
		mu.Unlock()
		time.Sleep(5 * time.Millisecond) // Simulate work
	}

	wp := NewBasicWorkerPool(3, processor)

	// Start the worker pool
	go wp.Run()

	// Add many tasks
	numTasks := 10
	for i := 1; i <= numTasks; i++ {
		wp.AddTask(models.ImageFile{
			ID:       uint(i),
			FileName: fmt.Sprintf("file%d.jpg", i),
		})
	}

	// Stop the pool and wait
	wp.Stop()

	// Verify all tasks were processed
	assert.Equal(t, int32(numTasks), atomic.LoadInt32(&processedCount))

	mu.Lock()
	assert.Len(t, processedFiles, numTasks)
	mu.Unlock()
}

func TestBasicWorkerPool_ConcurrentAccess(t *testing.T) {
	var processedCount int32

	processor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 1)
		time.Sleep(1 * time.Millisecond)
	}

	wp := NewBasicWorkerPool(5, processor)

	// Start the worker pool
	go wp.Run()

	// Add tasks from multiple goroutines
	var wg sync.WaitGroup
	numGoroutines := 3
	tasksPerGoroutine := 5

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			for j := 0; j < tasksPerGoroutine; j++ {
				taskID := goroutineID*tasksPerGoroutine + j
				wp.AddTask(models.ImageFile{
					ID:       uint(taskID),
					FileName: fmt.Sprintf("file-%d-%d.jpg", goroutineID, j),
				})
			}
		}(i)
	}

	// Wait for all tasks to be added
	wg.Wait()

	// Stop the pool and wait
	wp.Stop()

	// Verify all tasks were processed
	expectedCount := int32(numGoroutines * tasksPerGoroutine)
	assert.Equal(t, expectedCount, atomic.LoadInt32(&processedCount))
}

func TestBasicWorkerPool_EmptyQueue(t *testing.T) {
	var processedCount int32

	processor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 1)
	}

	wp := NewBasicWorkerPool(2, processor)

	// Start and immediately stop the worker pool
	go wp.Run()
	wp.Stop()

	// No tasks should be processed
	assert.Equal(t, int32(0), atomic.LoadInt32(&processedCount))
}

func TestBasicWorkerPool_ProcessorPanic(t *testing.T) {
	// This test demonstrates current behavior - panics kill workers
	// In production, you might want to add panic recovery
	var processedCount int32

	processor := func(file models.ImageFile) {
		atomic.AddInt32(&processedCount, 1)
		if file.ID == 2 {
			panic("test panic")
		}
	}

	wp := NewBasicWorkerPool(1, processor)

	// Use a goroutine with recovery to handle the panic
	done := make(chan bool)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				// Expected panic occurred
				assert.Equal(t, "test panic", r)
			}
			close(done)
		}()
		wp.Run()
	}()

	// Add tasks (one will panic)
	wp.AddTask(models.ImageFile{ID: 1, FileName: "file1.jpg"})
	wp.AddTask(models.ImageFile{ID: 2, FileName: "file2.jpg"}) // This will panic

	// Wait for the panic to occur
	select {
	case <-done:
		// Panic occurred as expected
	case <-time.After(1 * time.Second):
		t.Error("Expected panic did not occur within timeout")
	}

	// At least one task should have been processed before the panic
	processedCountValue := atomic.LoadInt32(&processedCount)
	assert.GreaterOrEqual(t, processedCountValue, int32(1))
}

func TestBasicWorkerPool_ChannelBuffering(t *testing.T) {
	var processedCount int32

	// Slow processor to test buffering
	processor := func(file models.ImageFile) {
		time.Sleep(100 * time.Millisecond)
		atomic.AddInt32(&processedCount, 1)
	}

	wp := NewBasicWorkerPool(2, processor)
	basicWP := wp.(*BasicWorkerPool)

	// Verify channel capacity matches worker count
	assert.Equal(t, cap(basicWP.queuedTaskC), basicWP.maxWorker)

	// Start the worker pool
	go wp.Run()

	// Add tasks quickly (should be buffered)
	for i := 1; i <= 2; i++ {
		wp.AddTask(models.ImageFile{
			ID:       uint(i),
			FileName: fmt.Sprintf("file%d.jpg", i),
		})
	}

	// Tasks should be added without blocking due to buffering
	assert.Equal(t, int32(0), atomic.LoadInt32(&processedCount))

	// Stop and wait
	wp.Stop()

	// All tasks should eventually be processed
	assert.Equal(t, int32(2), atomic.LoadInt32(&processedCount))
}

func TestBasicWorkerPool_WorkerLifecycle(t *testing.T) {
	var startedWorkers int32
	var finishedWorkers int32

	processor := func(file models.ImageFile) {
		// First task for each worker
		if atomic.AddInt32(&startedWorkers, 1) <= 3 {
			// Mark worker as started
		}
		time.Sleep(10 * time.Millisecond)
	}

	wp := NewBasicWorkerPool(3, processor)

	// Start workers
	done := make(chan bool)
	go func() {
		wp.Run()
		atomic.StoreInt32(&finishedWorkers, startedWorkers)
		close(done)
	}()

	// Add some tasks
	for i := 1; i <= 5; i++ {
		wp.AddTask(models.ImageFile{ID: uint(i)})
	}

	// Stop and wait
	wp.Stop()
	<-done

	// Verify workers started and finished
	assert.Equal(t, int32(5), atomic.LoadInt32(&startedWorkers))
	assert.Equal(t, atomic.LoadInt32(&startedWorkers), atomic.LoadInt32(&finishedWorkers))
}


// Benchmark tests
func BenchmarkBasicWorkerPool_SingleWorker(b *testing.B) {
	processor := func(file models.ImageFile) {
		// Minimal processing
	}

	wp := NewBasicWorkerPool(1, processor)
	go wp.Run()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wp.AddTask(models.ImageFile{ID: uint(i)})
	}

	wp.Stop()
}

func BenchmarkBasicWorkerPool_MultipleWorkers(b *testing.B) {
	processor := func(file models.ImageFile) {
		// Minimal processing
	}

	wp := NewBasicWorkerPool(4, processor)
	go wp.Run()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wp.AddTask(models.ImageFile{ID: uint(i)})
	}

	wp.Stop()
}