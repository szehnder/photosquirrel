package workerpool

import (
	"sync"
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
				wp.processor(task)
			}
		}(i + 1)
	}
}

func (wp *BasicWorkerPool) AddTask(task models.ImageFile) {
	wp.queuedTaskC <- task
}

func (wp *BasicWorkerPool) Stop() {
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