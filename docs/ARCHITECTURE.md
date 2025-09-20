# Architecture Guide

This document provides a comprehensive overview of Photo Squirrel's architecture, design patterns, and system components.

## System Overview

Photo Squirrel is built using a modern, layered architecture designed for performance, scalability, and maintainability. The system follows Domain-Driven Design (DDD) principles with clear separation of concerns.

```mermaid
graph TB
    subgraph "Presentation Layer"
        UI[Svelte Components]
        CP[Command Palette]
        VG[Virtual Grid]
        TH[Theme System]
        WS[WebSocket Client]
    end

    subgraph "Application Layer"
        API[Wails API Bindings]
        APP[Application Services]
        CMD[Command Handlers]
        QRY[Query Handlers]
        WS_SRV[WebSocket Server]
    end

    subgraph "Domain Layer"
        AGG[Aggregates]
        ENT[Entities]
        VO[Value Objects]
        DOM_SRV[Domain Services]
        SPEC[Specifications]
    end

    subgraph "Infrastructure Layer"
        REPO[Repositories]
        MSG[Message Bus]
        CACHE[Cache Layer]
        QUEUE[Queue System]
        PLUGIN[Plugin System]
        EVENT[Event Store]
    end

    subgraph "External Systems"
        DB[(Database)]
        REDIS[(Redis)]
        AI[AI Services]
        FS[File System]
    end

    UI --> API
    CP --> API
    VG --> API
    TH --> API
    WS --> WS_SRV

    API --> APP
    APP --> CMD
    APP --> QRY
    APP --> WS_SRV

    CMD --> DOM_SRV
    QRY --> DOM_SRV
    DOM_SRV --> AGG
    AGG --> ENT
    AGG --> VO
    DOM_SRV --> SPEC

    CMD --> REPO
    QRY --> REPO
    DOM_SRV --> MSG
    MSG --> CACHE
    MSG --> QUEUE
    MSG --> EVENT

    REPO --> DB
    CACHE --> REDIS
    QUEUE --> REDIS
    EVENT --> DB
    PLUGIN --> AI
    REPO --> FS
```

## Core Architectural Patterns

### 1. Command Query Responsibility Segregation (CQRS)

The system separates read and write operations to optimize performance and scalability:

**Command Side (Writes)**
- Handles state-changing operations
- Focuses on business logic validation
- Emits domain events
- Optimized for write performance

**Query Side (Reads)**
- Handles data retrieval operations
- Uses optimized read models
- Supports complex queries and projections
- Optimized for read performance

```go
// Command Handler Example
type StartScanCommand struct {
    Directory string
    Options   ScanOptions
}

type StartScanHandler struct {
    repo        ImageRepository
    eventBus    EventBus
    scanService ScanService
}

func (h *StartScanHandler) Handle(cmd StartScanCommand) error {
    // Validate command
    if err := h.validateDirectory(cmd.Directory); err != nil {
        return err
    }

    // Create scan aggregate
    scan := NewScanPass(cmd.Directory, cmd.Options)

    // Start scan process
    if err := h.scanService.StartScan(scan); err != nil {
        return err
    }

    // Emit event
    h.eventBus.Publish(ScanStartedEvent{ScanID: scan.ID})

    return h.repo.Save(scan)
}
```

### 2. Event-Driven Architecture

The system uses domain events to achieve loose coupling and enable reactive behavior:

```go
// Domain Event Example
type ImageProcessedEvent struct {
    ImageID     string    `json:"image_id"`
    Hash        string    `json:"hash"`
    ProcessedAt time.Time `json:"processed_at"`
    Metadata    ImageMetadata `json:"metadata"`
}

// Event Handler
type DuplicateDetectionHandler struct {
    detector DuplicateDetector
    queue    TaskQueue
}

func (h *DuplicateDetectionHandler) Handle(event ImageProcessedEvent) error {
    // Queue duplicate detection task
    task := DetectDuplicatesTask{
        ImageID: event.ImageID,
        Hash:    event.Hash,
    }

    return h.queue.Enqueue(task)
}
```

### 3. Plugin Architecture

Extensible system supporting multiple classification providers and custom processing:

```go
// Plugin Interface
type ClassificationProvider interface {
    Name() string
    Classify(ctx context.Context, image Image) (Classification, error)
    SupportsImage(image Image) bool
    Configure(config ProviderConfig) error
}

// Plugin Manager
type PluginManager struct {
    providers map[string]ClassificationProvider
    config    PluginConfig
}

func (pm *PluginManager) GetProvider(name string) (ClassificationProvider, error) {
    provider, exists := pm.providers[name]
    if !exists {
        return nil, ErrProviderNotFound
    }
    return provider, nil
}
```

### 4. Repository Pattern with Multi-Database Support

Abstracted data access supporting both PostgreSQL and MongoDB:

```go
// Repository Interface
type ImageRepository interface {
    Save(image *Image) error
    FindByID(id string) (*Image, error)
    FindByHash(hash string) ([]*Image, error)
    FindSimilar(hash string, threshold int) ([]*Image, error)
    Delete(id string) error
}

// PostgreSQL Implementation
type PostgreSQLImageRepository struct {
    db *gorm.DB
}

func (r *PostgreSQLImageRepository) FindSimilar(hash string, threshold int) ([]*Image, error) {
    var images []*Image

    query := `
        SELECT * FROM image_files
        WHERE hamming_distance(average_hash, ?) <= ?
        ORDER BY hamming_distance(average_hash, ?) ASC
    `

    return images, r.db.Raw(query, hash, threshold, hash).Scan(&images).Error
}
```

## Component Deep Dive

### Image Processing Pipeline

The image processing pipeline is designed for high throughput and reliability:

```mermaid
sequenceDiagram
    participant Scanner as Directory Scanner
    participant Queue as Processing Queue
    participant Worker as Worker Pool
    participant Hasher as Hash Generator
    participant Classifier as AI Classifier
    participant Repo as Repository
    participant EventBus as Event Bus

    Scanner->>Queue: Enqueue image files
    Queue->>Worker: Distribute tasks

    par Parallel Processing
        Worker->>Hasher: Generate hashes
        Worker->>Classifier: Classify image
    end

    Worker->>Repo: Save image metadata
    Worker->>EventBus: Emit ImageProcessed event

    EventBus->>Queue: Trigger duplicate detection
```

### Duplicate Detection Engine

Advanced duplicate detection using multiple hashing algorithms and machine learning:

```go
type DuplicateDetector struct {
    hashers    []ImageHasher
    classifier MLClassifier
    config     DetectionConfig
}

type DetectionResult struct {
    ImagePair    ImagePair    `json:"image_pair"`
    Confidence   float64      `json:"confidence"`
    HashMatches  []HashMatch  `json:"hash_matches"`
    Similarity   Similarity   `json:"similarity"`
    Metadata     MatchMetadata `json:"metadata"`
}

func (d *DuplicateDetector) DetectDuplicates(ctx context.Context, image Image) ([]DetectionResult, error) {
    var results []DetectionResult

    // Generate hashes using multiple algorithms
    hashes := make(map[string]string)
    for _, hasher := range d.hashers {
        hash, err := hasher.ComputeHash(image)
        if err != nil {
            continue
        }
        hashes[hasher.Algorithm()] = hash
    }

    // Find similar images for each hash type
    for algorithm, hash := range hashes {
        similar, err := d.findSimilarByHash(ctx, hash, algorithm)
        if err != nil {
            continue
        }

        for _, candidate := range similar {
            confidence := d.calculateConfidence(image, candidate, hashes)
            if confidence >= d.config.MinConfidence {
                results = append(results, DetectionResult{
                    ImagePair:  ImagePair{Source: image, Target: candidate},
                    Confidence: confidence,
                    // ... other fields
                })
            }
        }
    }

    return results, nil
}
```

### Frontend Architecture

Modern Svelte 5 application with reactive state management:

```typescript
// Store Management
import { writable, derived } from 'svelte/store';

interface AppState {
    images: Image[];
    selectedImages: Set<string>;
    currentView: ViewMode;
    filters: FilterState;
    theme: ThemeConfig;
}

export const appState = writable<AppState>({
    images: [],
    selectedImages: new Set(),
    currentView: 'grid',
    filters: {},
    theme: getDefaultTheme()
});

// Derived stores for computed values
export const filteredImages = derived(
    [appState],
    ([$state]) => filterImages($state.images, $state.filters)
);

export const selectedCount = derived(
    [appState],
    ([$state]) => $state.selectedImages.size
);
```

### Performance Optimizations

#### 1. Worker Pool Concurrency

```go
type WorkerPool struct {
    workers    int
    taskQueue  chan Task
    resultChan chan Result
    wg         sync.WaitGroup
    ctx        context.Context
    cancel     context.CancelFunc
}

func (wp *WorkerPool) Start() {
    wp.ctx, wp.cancel = context.WithCancel(context.Background())

    for i := 0; i < wp.workers; i++ {
        wp.wg.Add(1)
        go wp.worker(i)
    }
}

func (wp *WorkerPool) worker(id int) {
    defer wp.wg.Done()

    for {
        select {
        case task := <-wp.taskQueue:
            result := task.Execute(wp.ctx)
            wp.resultChan <- result

        case <-wp.ctx.Done():
            return
        }
    }
}
```

#### 2. Multi-Layer Caching

```go
type CacheLayer struct {
    l1 *sync.Map          // In-memory cache
    l2 *redis.Client      // Redis cache
    l3 CDNCache          // CDN/External cache
}

func (c *CacheLayer) Get(key string) (interface{}, error) {
    // L1 Cache (fastest)
    if value, ok := c.l1.Load(key); ok {
        return value, nil
    }

    // L2 Cache (fast)
    if value, err := c.l2.Get(context.Background(), key).Result(); err == nil {
        c.l1.Store(key, value) // Populate L1
        return value, nil
    }

    // L3 Cache (fallback)
    if value, err := c.l3.Get(key); err == nil {
        c.l2.Set(context.Background(), key, value, time.Hour) // Populate L2
        c.l1.Store(key, value) // Populate L1
        return value, nil
    }

    return nil, ErrNotFound
}
```

#### 3. Virtual Scrolling

```svelte
<script lang="ts">
    import { onMount } from 'svelte';

    export let items: any[];
    export let itemHeight: number = 100;
    export let containerHeight: number = 600;

    let scrollTop = 0;
    let containerElement: HTMLElement;

    $: visibleStart = Math.floor(scrollTop / itemHeight);
    $: visibleEnd = Math.min(
        visibleStart + Math.ceil(containerHeight / itemHeight) + 1,
        items.length
    );
    $: visibleItems = items.slice(visibleStart, visibleEnd);
    $: totalHeight = items.length * itemHeight;
    $: offsetY = visibleStart * itemHeight;
</script>

<div
    class="virtual-container"
    style="height: {containerHeight}px; overflow-y: auto;"
    on:scroll={(e) => scrollTop = e.target.scrollTop}
    bind:this={containerElement}
>
    <div style="height: {totalHeight}px; position: relative;">
        <div style="transform: translateY({offsetY}px);">
            {#each visibleItems as item, index}
                <div class="virtual-item" style="height: {itemHeight}px;">
                    <slot {item} index={visibleStart + index} />
                </div>
            {/each}
        </div>
    </div>
</div>
```

## Database Design

### PostgreSQL Schema

Optimized for image metadata storage and fast similarity queries:

```sql
-- Core tables
CREATE TABLE image_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_path TEXT NOT NULL UNIQUE,
    file_name TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Hash fields for different algorithms
    average_hash TEXT,
    difference_hash TEXT,
    perception_hash TEXT,
    wavelet_hash TEXT,

    -- EXIF metadata
    exif_data JSONB,
    camera_make TEXT,
    camera_model TEXT,
    taken_at TIMESTAMP WITH TIME ZONE,
    gps_latitude DECIMAL(10, 8),
    gps_longitude DECIMAL(11, 8),

    -- Classification
    classification TEXT,
    classification_confidence DECIMAL(3, 2),
    tags TEXT[],

    -- Status
    processing_status TEXT DEFAULT 'pending',
    error_message TEXT
);

-- Indexes for performance
CREATE INDEX idx_image_files_average_hash ON image_files USING hash(average_hash);
CREATE INDEX idx_image_files_file_path ON image_files(file_path);
CREATE INDEX idx_image_files_classification ON image_files(classification);
CREATE INDEX idx_image_files_taken_at ON image_files(taken_at);
CREATE INDEX idx_image_files_gps ON image_files(gps_latitude, gps_longitude);

-- Custom function for Hamming distance
CREATE OR REPLACE FUNCTION hamming_distance(hash1 TEXT, hash2 TEXT)
RETURNS INTEGER AS $$
DECLARE
    result INTEGER := 0;
    i INTEGER;
BEGIN
    IF LENGTH(hash1) != LENGTH(hash2) THEN
        RETURN -1;
    END IF;

    FOR i IN 1..LENGTH(hash1) LOOP
        IF SUBSTRING(hash1, i, 1) != SUBSTRING(hash2, i, 1) THEN
            result := result + 1;
        END IF;
    END LOOP;

    RETURN result;
END;
$$ LANGUAGE plpgsql IMMUTABLE;
```

### Event Store Schema

For event sourcing and audit trail:

```sql
CREATE TABLE event_store (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id UUID NOT NULL,
    aggregate_type TEXT NOT NULL,
    event_type TEXT NOT NULL,
    event_data JSONB NOT NULL,
    metadata JSONB,
    version INTEGER NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(aggregate_id, version)
);

CREATE INDEX idx_event_store_aggregate ON event_store(aggregate_id, version);
CREATE INDEX idx_event_store_type ON event_store(aggregate_type, event_type);
CREATE INDEX idx_event_store_created ON event_store(created_at);
```

## Security Considerations

### 1. Input Validation
- Strict file path validation
- Image format verification
- Size and content limits

### 2. Authentication & Authorization
- API key management for external services
- Role-based access control
- Secure credential storage

### 3. Data Protection
- Encryption at rest for sensitive data
- Secure communication with external APIs
- Privacy-preserving image analysis options

## Monitoring & Observability

### Metrics Collection
```go
type MetricsCollector struct {
    processedImages   prometheus.Counter
    processingTime    prometheus.Histogram
    errorCount        prometheus.Counter
    queueSize         prometheus.Gauge
}

func (m *MetricsCollector) RecordImageProcessed(duration time.Duration) {
    m.processedImages.Inc()
    m.processingTime.Observe(duration.Seconds())
}
```

### Structured Logging
```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))

logger.Info("Image processed",
    slog.String("image_id", imageID),
    slog.Duration("processing_time", duration),
    slog.String("classification", classification),
)
```

## Deployment Architecture

### Container Orchestration
```yaml
# docker-compose.yml
version: '3.8'
services:
  app:
    build: .
    environment:
      - SZ_PSQL_HOST=postgres
      - SZ_REDIS_HOST=redis
    depends_on:
      - postgres
      - redis
    volumes:
      - ./data:/app/data

  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: imagehoarder
      POSTGRES_USER: user
      POSTGRES_PASSWORD: password
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

volumes:
  postgres_data:
  redis_data:
```

This architecture provides a solid foundation for scalable, maintainable, and performant image processing and duplicate detection while maintaining flexibility for future enhancements.