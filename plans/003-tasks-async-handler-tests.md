# Plan 003: Async Task Handler Tests (pkg/tasks)

## Objective

Add comprehensive test coverage for async task handlers in pkg/tasks. This is HIGH PRIORITY as 400 LOC handle all asynchronous image comparison and classification processing via Redis/Asynq queues.

## Priority: HIGH

- **Risk**: Task processing is core to async workflows
- **Lines of Code**: 400 LOC untested
- **File**: `pkg/tasks/comparison-task.go`
- **Dependencies**: Asynq, Redis, image-classifier, database

## Task Types to Test

### Image Comparison Tasks
- `TypeImageCompare` - "image:compare"
- `NewImageComparisonTask()` - Task creation
- `ImageComparator.ProcessTask()` - Task handler
- `ImageComparator.ImageComparisonHandler()` - Core comparison logic
- `ImageComparator.AdvancedConfidence()` - Confidence calculation
- `ImageComparator.Confidence()` - Legacy confidence
- `ImageComparator.ConfidenceFromDistance()` - Distance-based confidence
- `ImageComparator.updateScanProgress()` - Progress tracking

### Image Classification Tasks
- `TypeImageClassify` - "image:classify"
- `NewImageClassificationTask()` - Task creation
- `ImageClassifier.ProcessTask()` - Task handler
- `ImageClassifier.ImageClassificationHandler()` - Classification logic

## Key Components to Test

### Task Payloads
```go
type ImageComparePayload struct {
    ImageFileId uint
    ScanPassId  uint
    ImageHash   decimal.Decimal
    HashKind    uint
}

type ImageClassifyPayload struct {
    ImageFileId uint
    ScanPassId  uint
    FilePath    string
    FileName    string
}
```

### Handlers
```go
type ImageComparator struct {
    Conf            config.AppConfig
    DB              *gorm.DB
    processedCount  int
}

type ImageClassifier struct {
    Conf config.AppConfig
    DB   *gorm.DB
}
```

### Confidence Scoring Algorithm
- Hash distance (40% weight)
- Size ratio (20% weight)
- Dimension ratio (20% weight)
- Pixel ratio (15% weight)
- Name similarity (5% weight)
- Recommendation logic (identical, keep_target, keep_match, manual_review)

## Implementation Steps

### Step 1: Create Test Infrastructure

**File**: `pkg/tasks/task_test_utils.go`

```go
package tasks

import (
	"context"
	"testing"
	"github.com/hibiken/asynq"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/shopspring/decimal"
)

// setupTestDB creates an in-memory database for testing
func setupTestDB(t *testing.T) (*gorm.DB, func()) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Run migrations
	err = db.AutoMigrate(
		&models.ImageFile{},
		&models.ScanPass{},
		&models.PotentialMatch{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	// Create hash_distance_view (SQLite compatible version)
	db.Exec(`
		CREATE VIEW hash_distance_view AS
		SELECT
			a.id as target,
			b.id as comparison,
			a.scan_pass_id,
			ABS(CAST(a.image_hash AS INTEGER) - CAST(b.image_hash AS INTEGER)) as abs_distance,
			a.file_size as target_size,
			b.file_size as comparison_size,
			a.file_name as target_name,
			b.file_name as comparison_name,
			a.width as target_width,
			b.width as comparison_width,
			a.height as target_height,
			b.height as comparison_height
		FROM image_files a
		CROSS JOIN image_files b
		WHERE a.id != b.id
		AND a.scan_pass_id = b.scan_pass_id
	`)

	cleanup := func() {
		db.Migrator().DropTable(
			&models.ImageFile{},
			&models.ScanPass{},
			&models.PotentialMatch{},
		)
		db.Exec("DROP VIEW IF EXISTS hash_distance_view")
	}

	return db, cleanup
}

// createTestImageComparator creates a test ImageComparator
func createTestImageComparator(db *gorm.DB) *ImageComparator {
	return &ImageComparator{
		Conf: config.AppConfig{
			DistanceThreshold: 10,
		},
		DB:             db,
		processedCount: 0,
	}
}

// createTestImageClassifier creates a test ImageClassifier
func createTestImageClassifier(db *gorm.DB) *ImageClassifier {
	return &ImageClassifier{
		Conf: config.AppConfig{},
		DB:   db,
	}
}

// createTestScanPass creates a test scan pass
func createTestScanPass(db *gorm.DB) (*models.ScanPass, error) {
	scanPass := &models.ScanPass{
		DirectoryPath: "/test/path",
		Status:        "in_progress",
	}
	err := db.Create(scanPass).Error
	return scanPass, err
}

// createTestImageWithHash creates a test image with hash
func createTestImageWithHash(db *gorm.DB, scanPassID uint, hash string, fileSize int64, width, height int) (*models.ImageFile, error) {
	image := &models.ImageFile{
		ScanPassId: scanPassID,
		FilePath:   "/test/image.jpg",
		FileName:   "test.jpg",
		FileSize:   fileSize,
		ImageHash:  &hash,
		Width:      &width,
		Height:     &height,
	}
	err := db.Create(image).Error
	return image, err
}
```

### Step 2: Test Task Creation Functions

**File**: `pkg/tasks/task_creation_test.go`

```go
package tasks

import (
	"encoding/json"
	"testing"
	"github.com/hibiken/asynq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewImageComparisonTask(t *testing.T) {
	hash := decimal.NewFromInt(12345)
	task, err := NewImageComparisonTask(1, 2, hash, 3)
	require.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, TypeImageCompare, task.Type())

	// Unmarshal and verify payload
	var payload ImageComparePayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, uint(1), payload.ImageFileId)
	assert.Equal(t, uint(2), payload.ScanPassId)
	assert.True(t, hash.Equal(payload.ImageHash))
	assert.Equal(t, uint(3), payload.HashKind)
}

func TestNewImageClassificationTask(t *testing.T) {
	task, err := NewImageClassificationTask(1, 2, "/path/to/image.jpg", "image.jpg")
	require.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, TypeImageClassify, task.Type())

	// Verify task uses classification queue
	opts := task.ResultWriter()
	// Note: Checking queue assignment might require reflection or other means

	// Unmarshal and verify payload
	var payload ImageClassifyPayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, uint(1), payload.ImageFileId)
	assert.Equal(t, uint(2), payload.ScanPassId)
	assert.Equal(t, "/path/to/image.jpg", payload.FilePath)
	assert.Equal(t, "image.jpg", payload.FileName)
}
```

### Step 3: Test ImageComparator Handler

**File**: `pkg/tasks/image_comparator_test.go`

```go
package tasks

import (
	"context"
	"encoding/json"
	"testing"
	"github.com/hibiken/asynq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageComparator_ProcessTask(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image1, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	image2, err := createTestImageWithHash(db, scanPass.ID, "1005", 1024, 800, 600)
	require.NoError(t, err)

	// Create task
	hash := decimal.NewFromInt(1000)
	task, err := NewImageComparisonTask(image1.ID, scanPass.ID, hash, 1)
	require.NoError(t, err)

	// Process task
	err = comparator.ProcessTask(context.Background(), task)
	require.NoError(t, err)

	// Verify potential match was created
	var matches []models.PotentialMatch
	err = db.Find(&matches).Error
	require.NoError(t, err)
	assert.Len(t, matches, 1)
}

func TestImageComparator_ProcessTask_InvalidPayload(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create task with invalid payload
	task := asynq.NewTask(TypeImageCompare, []byte("invalid json"))

	// Process task should fail
	err := comparator.ProcessTask(context.Background(), task)
	assert.Error(t, err)
}

func TestImageComparator_ImageComparisonHandler(t *testing.T) {
	tests := []struct {
		name           string
		hash1          string
		hash2          string
		distance       int64
		expectMatch    bool
		distThreshold  int
	}{
		{
			name:          "identical hashes",
			hash1:         "1000",
			hash2:         "1000",
			distance:      0,
			expectMatch:   true,
			distThreshold: 10,
		},
		{
			name:          "similar hashes within threshold",
			hash1:         "1000",
			hash2:         "1005",
			distance:      5,
			expectMatch:   true,
			distThreshold: 10,
		},
		{
			name:          "different hashes beyond threshold",
			hash1:         "1000",
			hash2:         "1050",
			distance:      50,
			expectMatch:   false,
			distThreshold: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)
			comparator.Conf.DistanceThreshold = tt.distThreshold

			// Create test data
			scanPass, err := createTestScanPass(db)
			require.NoError(t, err)

			image1, err := createTestImageWithHash(db, scanPass.ID, tt.hash1, 1024, 800, 600)
			require.NoError(t, err)

			image2, err := createTestImageWithHash(db, scanPass.ID, tt.hash2, 1024, 800, 600)
			require.NoError(t, err)

			// Create payload
			hash, _ := decimal.NewFromString(tt.hash1)
			payload := ImageComparePayload{
				ImageFileId: image1.ID,
				ScanPassId:  scanPass.ID,
				ImageHash:   hash,
				HashKind:    1,
			}

			// Execute handler
			err = comparator.ImageComparisonHandler(payload)
			require.NoError(t, err)

			// Verify results
			var matches []models.PotentialMatch
			db.Find(&matches)

			if tt.expectMatch {
				assert.Len(t, matches, 1)
			} else {
				assert.Len(t, matches, 0)
			}
		})
	}
}

func TestImageComparator_updateScanProgress(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	// Update progress
	comparator.updateScanProgress(scanPass.ID, image.ID)

	// Verify scan pass was updated
	var updatedScan models.ScanPass
	err = db.First(&updatedScan, scanPass.ID).Error
	require.NoError(t, err)
	assert.Contains(t, updatedScan.CurrentStep, "Comparing images")
}
```

### Step 4: Test Advanced Confidence Scoring

**File**: `pkg/tasks/confidence_scoring_test.go`

```go
package tasks

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestImageComparator_AdvancedConfidence(t *testing.T) {
	tests := []struct {
		name               string
		result             DistanceResult
		expectedConfidence uint
		expectedRec        string
	}{
		{
			name: "identical images",
			result: DistanceResult{
				AbsDistance:      0,
				TargetSize:       1024,
				ComparisonSize:   1024,
				TargetName:       "image.jpg",
				ComparisonName:   "image.jpg",
				TargetWidth:      intPtr(800),
				TargetHeight:     intPtr(600),
				ComparisonWidth:  intPtr(800),
				ComparisonHeight: intPtr(600),
			},
			expectedConfidence: 100,
			expectedRec:        "identical",
		},
		{
			name: "similar with size difference - keep target",
			result: DistanceResult{
				AbsDistance:      5,
				TargetSize:       2048,
				ComparisonSize:   1024,
				TargetName:       "large.jpg",
				ComparisonName:   "small.jpg",
				TargetWidth:      intPtr(1600),
				TargetHeight:     intPtr(1200),
				ComparisonWidth:  intPtr(800),
				ComparisonHeight: intPtr(600),
			},
			expectedConfidence: 85, // Approximate
			expectedRec:        "keep_target",
		},
		{
			name: "different images",
			result: DistanceResult{
				AbsDistance:      20,
				TargetSize:       1024,
				ComparisonSize:   1024,
				TargetName:       "img1.jpg",
				ComparisonName:   "img2.jpg",
				TargetWidth:      intPtr(800),
				TargetHeight:     intPtr(600),
				ComparisonWidth:  intPtr(800),
				ComparisonHeight: intPtr(600),
			},
			expectedConfidence: 60, // Approximate
			expectedRec:        "manual_review",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)
			comparator.Conf.DistanceThreshold = 10

			result := comparator.AdvancedConfidence(tt.result)

			assert.InDelta(t, tt.expectedConfidence, result.Confidence, 10)
			assert.Equal(t, tt.expectedRec, result.Recommendation)
			assert.GreaterOrEqual(t, result.Breakdown.HashScore, 0)
			assert.LessOrEqual(t, result.Breakdown.HashScore, 40)
		})
	}
}

func TestImageComparator_Confidence_Legacy(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.Confidence(result)
	assert.Equal(t, uint(100), confidence)
}

func TestImageComparator_ConfidenceFromDistance(t *testing.T) {
	tests := []struct {
		name               string
		distance           int64
		threshold          int
		expectedConfidence uint
	}{
		{
			name:               "exact match",
			distance:           0,
			threshold:          10,
			expectedConfidence: 5,
		},
		{
			name:               "within half threshold",
			distance:           4,
			threshold:          10,
			expectedConfidence: 2,
		},
		{
			name:               "beyond half threshold",
			distance:           10,
			threshold:          10,
			expectedConfidence: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)
			comparator.Conf.DistanceThreshold = tt.threshold

			confidence := comparator.ConfidenceFromDistance(tt.distance)
			assert.Equal(t, tt.expectedConfidence, confidence)
		})
	}
}

// Helper function
func intPtr(i int) *int {
	return &i
}
```

### Step 5: Test ImageClassifier Handler

**File**: `pkg/tasks/image_classifier_test.go`

```go
package tasks

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageClassifier_ProcessTask(t *testing.T) {
	// Skip if no classification provider configured
	if os.Getenv("CLASSIFICATION_PROVIDER") == "" {
		t.Skip("No classification provider configured, skipping test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	classifier := createTestImageClassifier(db)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Create test image file
	testImagePath := filepath.Join(t.TempDir(), "test.jpg")
	// TODO: Create actual test image or use mock

	image, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	// Create task
	task, err := NewImageClassificationTask(image.ID, scanPass.ID, testImagePath, "test.jpg")
	require.NoError(t, err)

	// Process task (this will call real classification API)
	err = classifier.ProcessTask(context.Background(), task)

	// May need to mock the classification manager
	// For now, we expect error since test image doesn't exist
	assert.Error(t, err)
}

func TestImageClassifier_ProcessTask_InvalidPayload(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	classifier := createTestImageClassifier(db)

	// Create task with invalid payload
	task := asynq.NewTask(TypeImageClassify, []byte("invalid json"))

	// Process task should fail
	err := classifier.ProcessTask(context.Background(), task)
	assert.Error(t, err)
}

// TODO: Add tests with mocked classification manager
// TODO: Test classification update to database
```

### Step 6: Integration Tests with Asynq

**File**: `pkg/tasks/integration_test.go`

```go
package tasks

import (
	"context"
	"testing"
	"time"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

// TestImageComparisonTaskIntegration tests full task lifecycle
func TestImageComparisonTaskIntegration(t *testing.T) {
	// Skip if no Redis available
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Setup Asynq client (requires Redis)
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: "localhost:6379"})
	defer client.Close()

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	// Enqueue task
	hash := decimal.NewFromInt(1000)
	task, err := NewImageComparisonTask(image.ID, scanPass.ID, hash, 1)
	require.NoError(t, err)

	info, err := client.Enqueue(task)
	require.NoError(t, err)
	require.NotNil(t, info)

	// Setup server and process task
	comparator := createTestImageComparator(db)
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: "localhost:6379"},
		asynq.Config{Concurrency: 1},
	)

	mux := asynq.NewServeMux()
	mux.Handle(TypeImageCompare, comparator)

	// Start server in goroutine
	go func() {
		srv.Run(mux)
	}()

	// Wait for task to complete (with timeout)
	time.Sleep(2 * time.Second)

	srv.Shutdown()

	// Verify results
	var matches []models.PotentialMatch
	db.Find(&matches)
	// Assert based on test data
}
```

## Testing Checklist

### Task Creation
- [ ] NewImageComparisonTask - payload serialization
- [ ] NewImageClassificationTask - queue assignment
- [ ] Invalid parameters handling

### ImageComparator
- [ ] ProcessTask - valid payload
- [ ] ProcessTask - invalid payload
- [ ] ImageComparisonHandler - identical hashes
- [ ] ImageComparisonHandler - similar hashes
- [ ] ImageComparisonHandler - different hashes
- [ ] ImageComparisonHandler - threshold boundary
- [ ] updateScanProgress - progress updates
- [ ] processedCount tracking

### Confidence Scoring
- [ ] AdvancedConfidence - identical images (100%)
- [ ] AdvancedConfidence - hash distance scoring (40% weight)
- [ ] AdvancedConfidence - size ratio scoring (20% weight)
- [ ] AdvancedConfidence - dimension ratio scoring (20% weight)
- [ ] AdvancedConfidence - pixel ratio scoring (15% weight)
- [ ] AdvancedConfidence - name similarity scoring (5% weight)
- [ ] AdvancedConfidence - "identical" recommendation
- [ ] AdvancedConfidence - "keep_target" recommendation
- [ ] AdvancedConfidence - "keep_match" recommendation
- [ ] AdvancedConfidence - "manual_review" recommendation
- [ ] Confidence - legacy function
- [ ] ConfidenceFromDistance - distance-based scoring

### ImageClassifier
- [ ] ProcessTask - valid payload
- [ ] ProcessTask - invalid payload
- [ ] ImageClassificationHandler - successful classification
- [ ] ImageClassificationHandler - classification failure
- [ ] Database update after classification
- [ ] Classification manager integration

### Database Integration
- [ ] PotentialMatch creation
- [ ] OnConflict handling (no duplicates)
- [ ] Match details JSON serialization
- [ ] Scan pass updates

### Error Handling
- [ ] Invalid JSON payload
- [ ] Database connection failures
- [ ] Missing image files
- [ ] Classification API failures
- [ ] Asynq.SkipRetry on fatal errors

## Completion Criteria

- [ ] All task types tested
- [ ] Test coverage > 80% for pkg/tasks
- [ ] Confidence scoring algorithm validated
- [ ] Database integration tested
- [ ] Error scenarios covered
- [ ] Mock classification provider for tests
- [ ] Integration tests with Asynq (optional, require Redis)
- [ ] All tests pass: `go test ./pkg/tasks/...`

## Notes

- Mock image-classifier for classification tests
- Use in-memory SQLite for fast tests
- Create hash_distance_view for SQLite tests
- Integration tests require Redis (skip if unavailable)
- Test all confidence scoring edge cases
- Verify PotentialMatch uniqueness (OnConflict)
- Test progress tracking logic

## Estimated Effort

**Time**: 2-3 days
**Complexity**: Medium
**Priority**: HIGH
