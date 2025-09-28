package workerpool

import (
	"sync"
	"sync/atomic"
	"github.com/szehnder/imagehoarder/pkg/models"
)

type WorkerPool interface {
	Run()
	AddTask(task models.ImageFile)
	Stop()
	SetProcessorFunc(processor func(file models.ImageFile))
}

type BasicWorkerPool struct {
	maxWorker   int
	queuedTaskC chan models.ImageFile
	processor   func(img models.ImageFile)
	wg          sync.WaitGroup
	closed      int32 // atomic flag to track if channel is closed
}

func (wp *BasicWorkerPool) SetProcessorFunc(processor func(file models.ImageFile)) {
	wp.processor = processor
}

func (wp *BasicWorkerPool) Run() {
	wp.wg.Add(wp.maxWorker)
	for i := 0; i < wp.maxWorker; i++ {
		go func(workerID int) {
			defer wp.wg.Done()
			for task := range wp.queuedTaskC {
				func() {
					defer func() {
						if r := recover(); r != nil {
							// Log the panic but continue processing other tasks
							// In a real application, you might want to log this
							_ = r // Suppress unused variable warning
						}
					}()
					wp.processor(task)
				}()
			}
		}(i + 1)
	}
}

func (wp *BasicWorkerPool) AddTask(task models.ImageFile) {
	// Check if channel is closed before attempting to send
	if atomic.LoadInt32(&wp.closed) == 1 {
		return // Channel is closed, silently ignore the task
	}

	// Send task to channel (will block if channel is full)
	wp.queuedTaskC <- task
}

func (wp *BasicWorkerPool) Stop() {
	// Atomically mark as closed
	atomic.StoreInt32(&wp.closed, 1)
	close(wp.queuedTaskC)
	wp.wg.Wait()
}

func NewBasicWorkerPool(maxWorker int, proc func(file models.ImageFile)) WorkerPool {
	return &BasicWorkerPool{
		maxWorker:   maxWorker,
		queuedTaskC: make(chan models.ImageFile, maxWorker), // Buffered channel
		processor:   proc,
	}
}