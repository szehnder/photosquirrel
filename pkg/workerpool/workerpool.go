package workerpool

import "github.com/szehnder/imagehoarder/pkg/models"

type WorkerPool interface {
	Run()
	AddTask(task models.ImageFile)
	SetProcessorFunc(processor func(file models.ImageFile))
}

type BasicWorkerPool struct {
	maxWorker   int
	queuedTaskC chan models.ImageFile
	processor   func(img models.ImageFile)
}

func (wp *BasicWorkerPool) SetProcessorFunc(processor func(file models.ImageFile)) {
	wp.processor = processor
}

func (wp *BasicWorkerPool) Run() {
	for i := 0; i < wp.maxWorker; i++ {
		go func(workerID int) {
			for task := range wp.queuedTaskC {
				wp.processor(task)
			}
		}(i + 1)
	}
}

func (wp *BasicWorkerPool) AddTask(task models.ImageFile) {
	wp.queuedTaskC <- task
}

func NewBasicWorkerPool(maxWorker int, proc func(file models.ImageFile)) WorkerPool {
	return &BasicWorkerPool{
		maxWorker:   maxWorker,
		queuedTaskC: make(chan models.ImageFile),
		processor:   proc,
	}
}
