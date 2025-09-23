# Async Processing Replacement: Redis to bbolt-Based Embedded Queues

## Current State Analysis

### Redis Dependencies
- **Asynq**: Redis-backed async task processing
- **Task Types**:
  - `TypeImageCompare`: Duplicate detection tasks
  - `TypeImageClassify`: AI classification tasks
- **Queue Features**:
  - Task retry mechanisms
  - Queue separation (classification queue)
  - Task monitoring via Asynqmon
  - Persistence across restarts

### Current Usage Patterns
- **Image Comparison**: CPU-intensive hash comparison tasks
- **Image Classification**: AI API calls with potential rate limiting
- **Worker Pools**: Configurable concurrent workers
- **Task Payloads**: JSON-serialized structured data
- **Error Handling**: Retry logic with exponential backoff

## Embedded Queue Analysis

### bbolt as Queue Backend (Recommended)
**Pros:**
- **Pure Go**: Zero CGO dependencies, cross-platform compatible
- **ACID Transactions**: Reliable task persistence with atomic operations
- **High Performance**: Memory-mapped files with efficient B+tree structure
- **Low Overhead**: Minimal memory footprint and fast startup
- **Battle-tested**: Used in production by etcd, Consul, and other systems
- **Single File**: Self-contained database with simple backup/restore
- **Native Concurrency**: Reader/writer locks with multiple concurrent readers

**Cons:**
- **Single Writer**: Only one write transaction at a time (acceptable for queue use)
- **Additional Dependency**: Requires `go.etcd.io/bbolt` package
- **Key-Value Model**: Requires encoding/decoding of structured data

**Migration Complexity:** Medium

### Design Philosophy
Use bbolt as a persistent, reliable queue backend that combines the simplicity of embedded storage with the durability needed for production workloads.

### Architecture Overview

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Task Queue    │    │   Worker Pools   │    │     bbolt       │
│   (Channels)    │────▶│   (Goroutines)   │────▶│   Database      │
│                 │    │                  │    │                 │
│ • Buffered      │    │ • Configurable   │    │ • ACID Txns     │
│ • Type-safe     │    │ • Worker pools    │    │ • Persistence   │
│ • Fast          │    │ • Retry logic     │    │ • Single File   │
└─────────────────┘    └──────────────────┘    └─────────────────┘

Bucket Structure:
├── queues/
│   ├── comparison/
│   │   ├── pending/     [task_id] → TaskData
│   │   ├── processing/  [task_id] → TaskData
│   │   ├── completed/   [task_id] → TaskResult
│   │   └── failed/      [task_id] → TaskError
│   └── classification/
│       ├── pending/     [task_id] → TaskData
│       ├── processing/  [task_id] → TaskData
│       ├── completed/   [task_id] → TaskResult
│       └── failed/      [task_id] → TaskError
├── metrics/
│   └── stats/           [queue_name] → QueueMetrics
└── config/
    └── queues/          [queue_name] → QueueConfig
```

## Implementation Plan

### Phase 1: Core Queue Infrastructure

#### 1.1 bbolt Store Setup
```go
// pkg/queue/store.go
type BboltStore struct {
    db *bbolt.DB
    path string
    buckets map[string][]string // queue_name -> bucket_names
}

func NewBboltStore(path string) (*BboltStore, error) {
    db, err := bbolt.Open(path, 0600, &bbolt.Options{
        Timeout: 1 * time.Second,
    })
    if err != nil {
        return nil, err
    }

    store := &BboltStore{
        db: db,
        path: path,
        buckets: make(map[string][]string),
    }

    return store, store.initBuckets()
}

func (s *BboltStore) initBuckets() error {
    return s.db.Update(func(tx *bbolt.Tx) error {
        // Create root buckets
        for _, root := range []string{"queues", "metrics", "config"} {
            if _, err := tx.CreateBucketIfNotExists([]byte(root)); err != nil {
                return err
            }
        }
        return nil
    })
}
```

#### 1.2 Task Definition Framework
```go
// pkg/queue/task.go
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

type TaskData struct {
    ID         string    `json:"id"`
    Type       string    `json:"type"`
    Status     TaskStatus `json:"status"`
    Priority   int       `json:"priority"`
    RetryCount int       `json:"retry_count"`
    MaxRetries int       `json:"max_retries"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
    Payload    json.RawMessage `json:"payload"`
    Error      string    `json:"error,omitempty"`
}
```

#### 1.3 Queue Manager
```go
// pkg/queue/manager.go
type QueueManager struct {
    store *BboltStore
    queues map[string]*Queue
    workers map[string]*WorkerPool
    metrics *MetricsCollector
    ctx context.Context
    cancel context.CancelFunc
}

type Queue struct {
    name string
    store *BboltStore
    tasks chan Task
    config QueueConfig
    metrics *QueueMetrics
}

type QueueConfig struct {
    BufferSize int
    WorkerCount int
    RetryPolicy RetryPolicy
    MaxRetries int
    RetryBackoff time.Duration
}
```

#### 1.4 bbolt Queue Operations
```go
// pkg/queue/operations.go
func (q *Queue) Enqueue(task Task) error {
    taskData := &TaskData{
        ID:         task.ID(),
        Type:       task.Type(),
        Status:     TaskStatusPending,
        Priority:   task.Priority(),
        MaxRetries: task.MaxRetries(),
        CreatedAt:  time.Now(),
        UpdatedAt:  time.Now(),
    }

    payload, err := task.Marshal()
    if err != nil {
        return err
    }
    taskData.Payload = payload

    return q.store.db.Update(func(tx *bbolt.Tx) error {
        bucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name)).Bucket([]byte("pending"))
        if bucket == nil {
            // Create queue buckets if they don't exist
            if err := q.createQueueBuckets(tx); err != nil {
                return err
            }
            bucket = tx.Bucket([]byte("queues")).Bucket([]byte(q.name)).Bucket([]byte("pending"))
        }

        data, err := json.Marshal(taskData)
        if err != nil {
            return err
        }

        // Use priority as key prefix for natural ordering
        key := fmt.Sprintf("%010d_%s", 1000000-task.Priority(), task.ID())
        return bucket.Put([]byte(key), data)
    })
}

func (q *Queue) Dequeue() (Task, error) {
    var taskData *TaskData
    var taskKey []byte

    err := q.store.db.Update(func(tx *bbolt.Tx) error {
        pending := tx.Bucket([]byte("queues")).Bucket([]byte(q.name)).Bucket([]byte("pending"))
        processing := tx.Bucket([]byte("queues")).Bucket([]byte(q.name)).Bucket([]byte("processing"))

        if pending == nil || processing == nil {
            return fmt.Errorf("queue buckets not found")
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
            return err
        }

        // Move from pending to processing
        taskData.Status = TaskStatusProcessing
        taskData.UpdatedAt = time.Now()

        data, err := json.Marshal(taskData)
        if err != nil {
            return err
        }

        taskKey = make([]byte, len(k))
        copy(taskKey, k)

        // Atomic move: add to processing, remove from pending
        if err := processing.Put(taskKey, data); err != nil {
            return err
        }
        return pending.Delete(taskKey)
    })

    if err != nil {
        return nil, err
    }

    // Reconstruct task from data
    return q.reconstructTask(taskData)
}
```

#### 1.5 Worker Pool Integration
```go
// pkg/queue/worker.go
type WorkerPool struct {
    queue *Queue
    workers []*Worker
    ctx context.Context
    cancel context.CancelFunc
    config QueueConfig
}

type Worker struct {
    id int
    queue *Queue
    taskRegistry map[string]func() Task
}

func (wp *WorkerPool) Start() error {
    wp.ctx, wp.cancel = context.WithCancel(context.Background())

    for i := 0; i < wp.config.WorkerCount; i++ {
        worker := &Worker{
            id: i,
            queue: wp.queue,
            taskRegistry: wp.queue.taskRegistry,
        }
        go worker.Run(wp.ctx)
    }
    return nil
}

func (w *Worker) Run(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            task, err := w.queue.Dequeue()
            if err == ErrQueueEmpty {
                time.Sleep(100 * time.Millisecond)
                continue
            }
            if err != nil {
                log.Printf("Worker %d: dequeue error: %v", w.id, err)
                continue
            }

            if err := w.processTask(ctx, task); err != nil {
                w.handleTaskError(task, err)
            }
        }
    }
}
```

### Phase 2: Task Migration

#### 2.1 Image Comparison Tasks
```go
// pkg/queue/tasks/comparison.go
type ImageComparisonTask struct {
    TaskID string `json:"task_id"`
    ImageFileID uint `json:"image_file_id"`
    ScanPassID uint `json:"scan_pass_id"`
    ImageHash decimal.Decimal `json:"image_hash"`
    HashKind uint `json:"hash_kind"`
    retryCount int

    // Dependencies injected
    dao interfaces.ImageFileDAO
    compareService *compare.Service
}

func NewImageComparisonTask(imageFileID, scanPassID uint, hash decimal.Decimal, hashKind uint) *ImageComparisonTask {
    return &ImageComparisonTask{
        TaskID: fmt.Sprintf("compare_%d_%d_%d", imageFileID, scanPassID, time.Now().UnixNano()),
        ImageFileID: imageFileID,
        ScanPassID: scanPassID,
        ImageHash: hash,
        HashKind: hashKind,
    }
}

func (t *ImageComparisonTask) ID() string { return t.TaskID }
func (t *ImageComparisonTask) Type() string { return "image_comparison" }
func (t *ImageComparisonTask) QueueName() string { return "comparison" }
func (t *ImageComparisonTask) Priority() int { return 100 }
func (t *ImageComparisonTask) MaxRetries() int { return 3 }

func (t *ImageComparisonTask) Marshal() ([]byte, error) {
    return json.Marshal(t)
}

func (t *ImageComparisonTask) Unmarshal(data []byte) error {
    return json.Unmarshal(data, t)
}

func (t *ImageComparisonTask) Execute(ctx context.Context) error {
    // Move existing comparison logic from pkg/tasks/comparison-task.go
    return t.compareService.CompareImageWithDatabase(ctx, t.ImageFileID, t.ScanPassID, t.ImageHash, t.HashKind)
}
```

#### 2.2 Image Classification Tasks
```go
// pkg/queue/tasks/classification.go
type ImageClassificationTask struct {
    TaskID string `json:"task_id"`
    ImageFileID uint `json:"image_file_id"`
    ScanPassID uint `json:"scan_pass_id"`
    FilePath string `json:"file_path"`
    FileName string `json:"file_name"`
    retryCount int

    // Dependencies injected
    classificationService *image_classifier.Service
    dao interfaces.ImageFileDAO
}

func NewImageClassificationTask(imageFileID, scanPassID uint, filePath, fileName string) *ImageClassificationTask {
    return &ImageClassificationTask{
        TaskID: fmt.Sprintf("classify_%d_%d_%d", imageFileID, scanPassID, time.Now().UnixNano()),
        ImageFileID: imageFileID,
        ScanPassID: scanPassID,
        FilePath: filePath,
        FileName: fileName,
    }
}

func (t *ImageClassificationTask) ID() string { return t.TaskID }
func (t *ImageClassificationTask) Type() string { return "image_classification" }
func (t *ImageClassificationTask) QueueName() string { return "classification" }
func (t *ImageClassificationTask) Priority() int { return 200 }
func (t *ImageClassificationTask) MaxRetries() int { return 5 } // Higher retries for API failures

func (t *ImageClassificationTask) Marshal() ([]byte, error) {
    return json.Marshal(t)
}

func (t *ImageClassificationTask) Unmarshal(data []byte) error {
    return json.Unmarshal(data, t)
}

func (t *ImageClassificationTask) Execute(ctx context.Context) error {
    // Move existing classification logic from pkg/tasks/classification-task.go
    classification, err := t.classificationService.ClassifyImage(ctx, t.FilePath)
    if err != nil {
        return err
    }

    return t.dao.UpdateImageClassification(ctx, t.ImageFileID, classification)
}
```

### Phase 3: bbolt-Specific Operations

#### 3.1 Queue Management Operations
```go
// pkg/queue/bbolt_ops.go
func (q *Queue) createQueueBuckets(tx *bbolt.Tx) error {
    queuesBucket := tx.Bucket([]byte("queues"))

    queueBucket, err := queuesBucket.CreateBucketIfNotExists([]byte(q.name))
    if err != nil {
        return err
    }

    // Create status buckets for this queue
    for _, status := range []string{"pending", "processing", "completed", "failed"} {
        if _, err := queueBucket.CreateBucketIfNotExists([]byte(status)); err != nil {
            return err
        }
    }

    return nil
}

func (q *Queue) CompleteTask(taskID string) error {
    return q.store.db.Update(func(tx *bbolt.Tx) error {
        return q.moveTask(tx, taskID, "processing", "completed")
    })
}

func (q *Queue) FailTask(taskID string, errorMsg string) error {
    return q.store.db.Update(func(tx *bbolt.Tx) error {
        // Try to move from processing to failed
        if err := q.moveTaskWithError(tx, taskID, "processing", "failed", errorMsg); err != nil {
            // If not in processing, might be in pending (immediate failure)
            return q.moveTaskWithError(tx, taskID, "pending", "failed", errorMsg)
        }
        return nil
    })
}

func (q *Queue) RetryTask(taskID string) error {
    return q.store.db.Update(func(tx *bbolt.Tx) error {
        return q.moveTask(tx, taskID, "failed", "pending")
    })
}

func (q *Queue) moveTask(tx *bbolt.Tx, taskID, fromStatus, toStatus string) error {
    queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name))
    fromBucket := queueBucket.Bucket([]byte(fromStatus))
    toBucket := queueBucket.Bucket([]byte(toStatus))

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
        return fmt.Errorf("task %s not found in %s bucket", taskID, fromStatus)
    }

    // Update task status
    var task TaskData
    if err := json.Unmarshal(taskData, &task); err != nil {
        return err
    }

    task.Status = statusFromString(toStatus)
    task.UpdatedAt = time.Now()
    if toStatus == "completed" {
        now := time.Now()
        task.ScheduledAt = &now
    }

    updatedData, err := json.Marshal(task)
    if err != nil {
        return err
    }

    // Atomic move
    if err := toBucket.Put(taskKey, updatedData); err != nil {
        return err
    }
    return fromBucket.Delete(taskKey)
}
```

#### 3.2 Recovery and Cleanup Operations
```go
// pkg/queue/recovery.go
func (q *Queue) RecoverProcessingTasks() error {
    // Move orphaned processing tasks back to pending on startup
    return q.store.db.Update(func(tx *bbolt.Tx) error {
        queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name))
        processing := queueBucket.Bucket([]byte("processing"))
        pending := queueBucket.Bucket([]byte("pending"))

        if processing == nil || pending == nil {
            return nil // Queue doesn't exist yet
        }

        c := processing.Cursor()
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

            processing.Delete(k)
        }

        return nil
    })
}

func (q *Queue) CleanupOldTasks(olderThan time.Duration) error {
    cutoff := time.Now().Add(-olderThan)

    return q.store.db.Update(func(tx *bbolt.Tx) error {
        queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name))

        for _, status := range []string{"completed", "failed"} {
            bucket := queueBucket.Bucket([]byte(status))
            if bucket == nil {
                continue
            }

            c := bucket.Cursor()
            for k, v := c.First(); k != nil; k, v = c.Next() {
                var task TaskData
                if err := json.Unmarshal(v, &task); err != nil {
                    continue
                }

                if task.UpdatedAt.Before(cutoff) {
                    bucket.Delete(k)
                }
            }
        }

        return nil
    })
}
```

#### 3.3 Monitoring and Metrics
```go
// pkg/queue/metrics.go
type QueueMetrics struct {
    PendingCount    int64 `json:"pending_count"`
    ProcessingCount int64 `json:"processing_count"`
    CompletedCount  int64 `json:"completed_count"`
    FailedCount     int64 `json:"failed_count"`
    TotalProcessed  int64 `json:"total_processed"`
    AverageLatency  time.Duration `json:"average_latency"`
    LastUpdated     time.Time `json:"last_updated"`
}

func (q *Queue) GetMetrics() (*QueueMetrics, error) {
    metrics := &QueueMetrics{
        LastUpdated: time.Now(),
    }

    err := q.store.db.View(func(tx *bbolt.Tx) error {
        queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(q.name))
        if queueBucket == nil {
            return nil
        }

        for _, status := range []string{"pending", "processing", "completed", "failed"} {
            bucket := queueBucket.Bucket([]byte(status))
            if bucket == nil {
                continue
            }

            count := int64(bucket.Stats().KeyN)
            switch status {
            case "pending":
                metrics.PendingCount = count
            case "processing":
                metrics.ProcessingCount = count
            case "completed":
                metrics.CompletedCount = count
            case "failed":
                metrics.FailedCount = count
            }
        }

        metrics.TotalProcessed = metrics.CompletedCount + metrics.FailedCount
        return nil
    })

    return metrics, err
}

func (q *Queue) UpdateMetrics() error {
    metrics, err := q.GetMetrics()
    if err != nil {
        return err
    }

    return q.store.db.Update(func(tx *bbolt.Tx) error {
        metricsBucket := tx.Bucket([]byte("metrics")).Bucket([]byte("stats"))
        data, err := json.Marshal(metrics)
        if err != nil {
            return err
        }

        return metricsBucket.Put([]byte(q.name), data)
    })
}
```

### Phase 4: Integration and Configuration

#### 4.1 Configuration Updates
```go
// pkg/config/app-config.go
type QueueConfig struct {
    Enabled           bool   `json:"enabled"`
    StorePath         string `json:"store_path"`
    DefaultWorkers    int    `json:"default_workers"`
    MonitoringEnabled bool   `json:"monitoring_enabled"`
    MonitoringPort    int    `json:"monitoring_port"`
    RetryBackoffMs    int    `json:"retry_backoff_ms"`
    MaxRetryDelay     time.Duration `json:"max_retry_delay"`
    CleanupInterval   time.Duration `json:"cleanup_interval"`
    TaskRetention     time.Duration `json:"task_retention"`
}

type AppConfig struct {
    // ... existing fields
    Queue QueueConfig `json:"queue"`
}

// Default configuration
func DefaultQueueConfig() QueueConfig {
    return QueueConfig{
        Enabled:           true,
        StorePath:         "./data/queues.db",
        DefaultWorkers:    4,
        MonitoringEnabled: true,
        MonitoringPort:    8081,
        RetryBackoffMs:    1000,
        MaxRetryDelay:     time.Minute * 10,
        CleanupInterval:   time.Hour,
        TaskRetention:     time.Hour * 24 * 7, // 7 days
    }
}
```

#### 4.2 Service Integration
```go
// pkg/app/queue_integration.go
func (a *App) StartQueueManager() error {
    if !a.config.Queue.Enabled {
        return nil
    }

    // Initialize bbolt store
    store, err := queue.NewBboltStore(a.config.Queue.StorePath)
    if err != nil {
        return fmt.Errorf("failed to initialize queue store: %w", err)
    }

    // Create queue manager
    queueManager, err := queue.NewManager(store, queue.ManagerConfig{
        DefaultWorkers: a.config.Queue.DefaultWorkers,
    })
    if err != nil {
        return fmt.Errorf("failed to create queue manager: %w", err)
    }

    // Register task factories
    queueManager.RegisterTaskFactory("image_comparison", func() queue.Task {
        return &tasks.ImageComparisonTask{
            dao:            do.MustInvoke[interfaces.ImageFileDAO](a.injector),
            compareService: do.MustInvoke[*compare.Service](a.injector),
        }
    })

    queueManager.RegisterTaskFactory("image_classification", func() queue.Task {
        return &tasks.ImageClassificationTask{
            classificationService: do.MustInvoke[*image_classifier.Service](a.injector),
            dao:                  do.MustInvoke[interfaces.ImageFileDAO](a.injector),
        }
    })

    // Setup queues
    if err := queueManager.CreateQueue("comparison", queue.QueueConfig{
        WorkerCount:   a.config.ConcurrentWorkers,
        BufferSize:    1000,
        MaxRetries:    3,
        RetryBackoff:  time.Duration(a.config.Queue.RetryBackoffMs) * time.Millisecond,
    }); err != nil {
        return err
    }

    if err := queueManager.CreateQueue("classification", queue.QueueConfig{
        WorkerCount:   2, // Lower for API rate limiting
        BufferSize:    100,
        MaxRetries:    5,
        RetryBackoff:  time.Duration(a.config.Queue.RetryBackoffMs) * time.Millisecond,
    }); err != nil {
        return err
    }

    // Start queue manager
    if err := queueManager.Start(); err != nil {
        return fmt.Errorf("failed to start queue manager: %w", err)
    }

    // Start monitoring if enabled
    if a.config.Queue.MonitoringEnabled {
        monitor := queue.NewMonitor(queueManager, a.config.Queue.MonitoringPort)
        go monitor.Start()
    }

    // Start cleanup routine
    go a.startQueueCleanup(queueManager)

    a.queueManager = queueManager
    return nil
}

func (a *App) startQueueCleanup(manager *queue.Manager) {
    ticker := time.NewTicker(a.config.Queue.CleanupInterval)
    defer ticker.Stop()

    for range ticker.C {
        if err := manager.CleanupOldTasks(a.config.Queue.TaskRetention); err != nil {
            log.Printf("Queue cleanup error: %v", err)
        }
    }
}

// Wails methods for queue management
func (a *App) EnqueueImageComparison(imageFileID, scanPassID uint, hash decimal.Decimal, hashKind uint) error {
    if a.queueManager == nil {
        return fmt.Errorf("queue manager not initialized")
    }

    task := tasks.NewImageComparisonTask(imageFileID, scanPassID, hash, hashKind)
    return a.queueManager.EnqueueTask("comparison", task)
}

func (a *App) EnqueueImageClassification(imageFileID, scanPassID uint, filePath, fileName string) error {
    if a.queueManager == nil {
        return fmt.Errorf("queue manager not initialized")
    }

    task := tasks.NewImageClassificationTask(imageFileID, scanPassID, filePath, fileName)
    return a.queueManager.EnqueueTask("classification", task)
}

func (a *App) GetQueueMetrics() (map[string]*queue.QueueMetrics, error) {
    if a.queueManager == nil {
        return nil, fmt.Errorf("queue manager not initialized")
    }

    return a.queueManager.GetAllMetrics()
}
```

#### 4.3 Web UI for Monitoring
```go
// pkg/queue/monitor.go
type QueueMonitor struct {
    manager *Manager
    server  *http.Server
    port    int
}

func NewMonitor(manager *Manager, port int) *QueueMonitor {
    return &QueueMonitor{
        manager: manager,
        port:    port,
    }
}

func (m *QueueMonitor) Start() error {
    mux := http.NewServeMux()

    // Queue status endpoints
    mux.HandleFunc("/api/queues", m.listQueues)
    mux.HandleFunc("/api/queues/", m.queueDetails)
    mux.HandleFunc("/api/tasks/", m.taskDetails)
    mux.HandleFunc("/api/retry/", m.retryTasks)

    // Metrics endpoint (Prometheus compatible)
    mux.HandleFunc("/metrics", m.prometheusMetrics)

    // Simple web UI
    mux.HandleFunc("/", m.webUI)

    m.server = &http.Server{
        Addr:    fmt.Sprintf(":%d", m.port),
        Handler: mux,
    }

    log.Printf("Queue monitor starting on port %d", m.port)
    return m.server.ListenAndServe()
}

func (m *QueueMonitor) listQueues(w http.ResponseWriter, r *http.Request) {
    metrics, err := m.manager.GetAllMetrics()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(metrics)
}

func (m *QueueMonitor) prometheusMetrics(w http.ResponseWriter, r *http.Request) {
    metrics, err := m.manager.GetAllMetrics()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "text/plain")
    for queueName, queueMetrics := range metrics {
        fmt.Fprintf(w, "queue_pending_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.PendingCount)
        fmt.Fprintf(w, "queue_processing_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.ProcessingCount)
        fmt.Fprintf(w, "queue_completed_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.CompletedCount)
        fmt.Fprintf(w, "queue_failed_tasks{queue=\"%s\"} %d\n", queueName, queueMetrics.FailedCount)
        fmt.Fprintf(w, "queue_total_processed{queue=\"%s\"} %d\n", queueName, queueMetrics.TotalProcessed)
    }
}
```

### Phase 5: Migration Strategy and Testing

#### 5.1 Parallel Implementation Strategy
```go
// Migration flag in configuration
type AppConfig struct {
    // ... existing fields
    Queue       QueueConfig `json:"queue"`
    UseRedisQueue bool       `json:"use_redis_queue"` // Temporary migration flag
}

// Adapter pattern for gradual migration
type TaskQueueAdapter interface {
    EnqueueComparison(imageFileID, scanPassID uint, hash decimal.Decimal, hashKind uint) error
    EnqueueClassification(imageFileID, scanPassID uint, filePath, fileName string) error
    GetMetrics() (interface{}, error)
    Start() error
    Stop() error
}

type RedisQueueAdapter struct {
    asynqClient *asynq.Client
    // ... existing Redis implementation
}

type BboltQueueAdapter struct {
    manager *queue.Manager
}

// Factory function
func NewTaskQueue(config *AppConfig) TaskQueueAdapter {
    if config.UseRedisQueue {
        return NewRedisQueueAdapter(config)
    }
    return NewBboltQueueAdapter(config)
}
```

#### 5.2 Testing Strategy
```go
// pkg/queue/queue_test.go - Unit tests
func TestBboltQueue(t *testing.T) {
    // Test with temporary bbolt database
    tempFile := filepath.Join(t.TempDir(), "test_queue.db")
    store, err := NewBboltStore(tempFile)
    require.NoError(t, err)
    defer store.Close()

    // Test basic queue operations
    t.Run("EnqueueDequeue", func(t *testing.T) {
        queue := NewQueue("test", store, QueueConfig{
            BufferSize: 10,
            WorkerCount: 1,
        })

        task := &TestTask{id: "test-1", priority: 100}
        err := queue.Enqueue(task)
        require.NoError(t, err)

        dequeued, err := queue.Dequeue()
        require.NoError(t, err)
        assert.Equal(t, "test-1", dequeued.ID())
    })

    t.Run("PriorityOrdering", func(t *testing.T) {
        // Test that higher priority tasks are dequeued first
    })

    t.Run("TaskPersistence", func(t *testing.T) {
        // Test that tasks survive store restart
    })

    t.Run("Recovery", func(t *testing.T) {
        // Test processing task recovery
    })
}

// Integration tests
func TestImageProcessingWorkflow(t *testing.T) {
    // Test complete workflow with bbolt queue
    tempDir := t.TempDir()
    config := &AppConfig{
        Queue: QueueConfig{
            StorePath: filepath.Join(tempDir, "queue.db"),
            DefaultWorkers: 2,
        },
    }

    // Setup test images and database
    // Run through scanning, classification, and comparison
    // Verify results match Redis-based implementation
}
```

## Migration Strategy

### Phase A: Parallel Implementation (Week 1-2)
1. **Add bbolt dependency**: `go get go.etcd.io/bbolt`
2. **Create pkg/queue package** alongside existing Redis code
3. **Implement core bbolt store and basic queue operations**
4. **Add configuration flag** (`UseRedisQueue`) to switch between systems
5. **Create TaskQueueAdapter interface** for gradual migration

### Phase B: Core Queue Implementation (Week 2-3)
1. **Implement bbolt-based queue manager**
2. **Add priority-based task ordering**
3. **Implement recovery mechanisms** for orphaned tasks
4. **Add comprehensive unit tests** for queue operations
5. **Test persistence and recovery** scenarios

### Phase C: Task Migration (Week 3-4)
1. **Migrate comparison tasks** first (CPU-bound, more predictable)
2. **Implement task factories** with dependency injection
3. **Test extensively** with large image datasets
4. **Monitor performance** and tune worker pool configurations
5. **Add integration tests** comparing bbolt vs Redis behavior

### Phase D: Classification Migration (Week 4-5)
1. **Migrate classification tasks** (more complex due to API interactions)
2. **Implement API rate limiting** considerations in bbolt queue
3. **Test with all classification providers** (OpenAI, Anthropic, Google, Ollama)
4. **Add monitoring and alerting** for queue health
5. **Performance optimization** and final tuning

### Phase E: Production Deployment (Week 5-6)
1. **Default to bbolt queue** in new installations
2. **Migration guide** for existing Redis deployments
3. **Remove Redis dependencies** from go.mod and configuration
4. **Remove Asynq code** and related packages
5. **Update documentation** and deployment instructions
6. **Remove Docker Compose Redis service**

## Performance Considerations

### bbolt-Specific Optimizations
- **Memory-mapped files**: Leverages OS page cache for performance
- **B+tree structure**: Efficient key ordering and range queries
- **Single writer model**: Eliminates write contention and locking overhead
- **Batch transactions**: Group multiple operations for better throughput

### Memory Usage
- **bbolt mmap**: Uses virtual memory efficiently, only loads active pages
- **Channel Buffers**: Configure based on available memory
- **Task Serialization**: JSON encoding adds minimal overhead
- **Worker Pools**: Configurable based on CPU cores

### Throughput Optimization
- **Priority-based keys**: Natural ordering eliminates expensive priority queue operations
- **Atomic operations**: bbolt transactions provide consistency without application-level locking
- **Concurrent readers**: Multiple workers can read different buckets simultaneously
- **Bulk operations**: Batch enqueue/dequeue for high-volume scenarios

### Storage Efficiency
- **Single file**: All queue data in one bbolt database file
- **Automatic compaction**: bbolt handles space reclamation
- **Configurable retention**: Automatic cleanup of old completed/failed tasks
- **Backup-friendly**: Simple file copy for queue state backup

## Testing Strategy

### Unit Tests
- **bbolt store operations** with temporary databases
- **Queue operations** (enqueue, dequeue, retry, recovery)
- **Task serialization/deserialization**
- **Worker pool** lifecycle and error handling
- **Priority ordering** and key management

### Integration Tests
- **End-to-end workflows** (scan → classify → compare)
- **Cross-queue coordination** between comparison and classification
- **Failure scenarios** (bbolt corruption, disk full, API failures)
- **Performance comparison** with Redis implementation
- **Concurrent access** patterns and race condition testing

### Load Testing
- **High-volume scanning** (10k+ images) with bbolt backend
- **Concurrent workers** stress testing (20+ workers)
- **Memory usage** under sustained load
- **Database file size** growth and cleanup effectiveness
- **Recovery testing** after application restart with large queues

## Monitoring and Alerting

### bbolt-Specific Metrics
- **Database file size**: Monitor disk usage
- **Transaction duration**: bbolt write performance
- **Bucket statistics**: Task distribution across status buckets
- **Cursor iteration time**: Queue scan performance

### Queue Health Metrics
- **Queue Depth**: Number of pending tasks per queue
- **Processing Rate**: Tasks completed per minute
- **Error Rate**: Failed task percentage
- **Worker Utilization**: Active workers percentage
- **Average Latency**: Task processing time from enqueue to completion

### Health Checks
- **bbolt database**: File accessibility and corruption detection
- **Queue Manager Status**: Healthy/degraded/failed
- **Worker Pool Health**: Individual worker status and heartbeat
- **Disk Space**: Available space for queue database growth

## Benefits of bbolt-Based Approach

### For Users
- **Zero Configuration**: No external services required
- **Faster Startup**: No waiting for network connections
- **Simpler Deployment**: Single binary with embedded queue
- **Better Resource Usage**: No Redis memory overhead
- **Offline Operation**: Works without network connectivity

### For Development
- **Simplified Testing**: No external dependencies in tests
- **Type Safety**: Compile-time task validation
- **Better Debugging**: Native Go error handling and stack traces
- **Consistent Patterns**: Aligns with existing worker pool usage
- **Cross-platform**: Pure Go implementation works everywhere

### For Operations
- **Reduced Complexity**: Fewer moving parts and failure modes
- **Better Observability**: Native monitoring integration
- **Easier Backup**: All queue state in single database file
- **Platform Independence**: No Redis installation or Docker required
- **Simplified Security**: No network service to secure or configure