# Plan 002: Application Logic Tests (pkg/app)

## Objective

Add comprehensive test coverage for the main application logic in pkg/app. This is CRITICAL as 2250+ LOC orchestrate all Wails bindings, scan workflows, duplicate resolution, and frontend-backend communication.

## Priority: CRITICAL

- **Risk**: Core application orchestration untested
- **Lines of Code**: 2250+ LOC untested
- **Methods**: 75+ Wails-bound methods
- **File**: `pkg/app/app.go`

## Method Categories to Test

### Scan Management (High Priority)
- `GetScanPasses()` - List all scans
- `GetScanPassDetails(id)` - Scan details
- `DeleteScanPass(id)` - Delete scan
- `GetActiveScan()` - Active scan status
- `StartScan(folderPath, sizeThreshold, enableClassification)` - Start async scan
- `StartScanSync(folderPath, sizeThreshold, enableClassification)` - Start sync scan
- `GetScanPreview(folderPath)` - Preview before scan
- `StartIncrementalScan(folderPath, options)` - Incremental scan
- `runIncrementalScan()` - Incremental scan logic
- `runFullScan()` - Full scan logic
- `runSelectiveProcessing()` - Selective file processing
- `runClassificationReprocess()` - Reprocess classifications
- `runHashReprocess()` - Reprocess hashes
- `markScanAsComplete()` - Complete scan workflow

### Duplicate Detection (High Priority)
- `GetPotentialMatches(scanPassID)` - Get duplicates
- `GetPotentialMatchesWithFilter(scanPassID, includeResolved)` - Filtered duplicates
- `GetDuplicateClusters(scanPassID)` - Get clusters
- `GetDuplicateClustersWithFilter(scanPassID, includeResolved)` - Filtered clusters
- `GetClusterDetails(clusterID)` - Cluster detail view
- `HandleDuplicateDecision(matchID, decision)` - Resolve duplicate
- `HandleClusterDecision(clusterID, keepImageID, action)` - Resolve cluster
- `IgnorePotentialMatch(matchID)` - Ignore match
- `ArchivePotentialMatch(matchID)` - Archive match
- `triggerComparisonForScan(scanPassID)` - Trigger comparison workflow
- `triggerClusteringForScan(scanPassID, images, db)` - Trigger clustering

### Image Operations (Medium Priority)
- `GetScanImages(scanPassID, page, pageSize, sortBy, sortOrder)` - Paginated images
- `GetImageThumbnail(imageID)` - Base64 thumbnail
- `GetImageClassification(imageID)` - Get classification
- `ClassifyScanImages(scanPassID)` - Classify all images in scan
- `ClassifySelectedImages(imageIDs)` - Classify selected images
- `FlagImage(imageFileID, notes, tags)` - Flag image
- `UnflagImage(imageFileID)` - Remove flag
- `UpdateFlaggedImageNotes(imageFileID, notes)` - Update notes
- `UpdateFlaggedImageTags(imageFileID, tags)` - Update tags
- `GetFlaggedImages()` - List flagged images
- `GetFlaggedImagesCount()` - Count flagged
- `IsFlagged(imageFileID)` - Check if flagged
- `GetFlaggedImageDetails(imageFileID)` - Flagged details
- `ExportFlaggedImages(destinationPath, preserveStructure, includeMetadata)` - Export
- `ExportFlaggedImagesToDefault(includeMetadata)` - Export to default path
- `GetDefaultExportPath()` - Get export path
- `SetDefaultExportPath(path)` - Set export path

### Queue Management (Medium Priority)
- `initializeQueueManager(ctx)` - Initialize queue system
- `GetQueueMetrics()` - Queue metrics
- `GetQueueStatus()` - Queue status
- `GetOrderedQueueInfo()` - Ordered queue info
- `SetQueueWorkerCount(queueName, count)` - Set workers
- `ScaleQueueWorkers(queueName, delta)` - Scale workers
- `areAllQueuesIdle()` - Check queue idle state
- `EnqueueImageComparison(imageFileID, scanPassID, hash, hashKind)` - Queue comparison
- `EnqueueHashProcessing(imageFileID, filePath, fileSize, scanPassID)` - Queue hash
- `EnqueueExifProcessing(imageFileID, filePath, fileSize)` - Queue EXIF
- `EnqueueImageClassification(imageFileID, scanPassID, filePath, fileName)` - Queue classify

### Configuration & Settings (Low Priority)
- `GetConfig()` - Get app config
- `GetSettings()` - Get settings
- `SaveSettings(settings)` - Save settings
- `GetClassificationConfig()` - Get classification config
- `SaveClassificationConfig(config)` - Save classification config
- `TestClassificationConnection()` - Test AI provider
- `GetClassificationProviders()` - List providers
- `GetDefaultModelsForProvider(provider)` - Get models
- `GetRuntimeConfig()` - Runtime config
- `GetDataResetInfo()` - Reset info
- `GetDataResetConfirmation(options)` - Reset preview
- `PerformDataReset(options)` - Execute reset

### Terminal/Monitoring (Low Priority)
- `StartFixedTerminalSession(command)` - Start PTY session
- `ReadFixedTerminalOutput(sessionID)` - Read PTY output
- `SendFixedTerminalInput(sessionID, input)` - Send PTY input
- `StopFixedTerminalSession(sessionID)` - Stop PTY
- `CheckGPUMonitoringAvailability()` - Check GPU tools
- `GetRecommendedGPUCommand()` - Get GPU command
- `CheckCPUMonitoringAvailability()` - Check CPU tools
- `GetRecommendedCPUCommand()` - Get CPU command
- `CheckServiceStatus()` - Service health
- `OpenAsyncMon()` - Open async monitor
- `ExecuteTerminalCommand(command)` - Execute command

### Lifecycle (Low Priority)
- `Startup(ctx)` - App startup
- `Shutdown(ctx)` - App shutdown
- `OpenDirectoryDialog()` - File picker

## Implementation Steps

### Step 1: Create Test Infrastructure

**File**: `pkg/app/app_test_utils.go`

```go
package app

import (
	"context"
	"testing"
	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestApp creates a test App instance with in-memory database
func setupTestApp(t *testing.T) (*App, *do.Injector, func()) {
	// Create in-memory database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Run migrations
	err = db.AutoMigrate(
		&models.ImageFile{},
		&models.ScanPass{},
		&models.PotentialMatch{},
		&models.FolderScanHistory{},
		&models.FlaggedImage{},
		&models.AppSettings{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	// Setup DI injector
	injector := do.New()
	do.ProvideValue(injector, db)

	// Create test config
	testConfig := config.AppConfig{
		ConcurrentWorkers:  2,
		DistanceThreshold:  10,
		SizeThreshold:      1024,
		DatabaseType:       "sqlite",
		SqlitePath:         ":memory:",
	}
	do.ProvideValue(injector, testConfig)

	// Create App instance
	app := &App{
		injector: injector,
		db:       db,
		conf:     testConfig,
		ctx:      context.Background(),
	}

	cleanup := func() {
		db.Migrator().DropTable(
			&models.ImageFile{},
			&models.ScanPass{},
			&models.PotentialMatch{},
			&models.FolderScanHistory{},
			&models.FlaggedImage{},
			&models.AppSettings{},
		)
	}

	return app, injector, cleanup
}

// createTestScanPass creates a test scan pass
func createTestScanPass(db *gorm.DB, status string) (*models.ScanPass, error) {
	scanPass := &models.ScanPass{
		DirectoryPath:     "/test/path",
		Status:           status,
		CurrentStep:      "Testing",
		TotalImages:      100,
		ProcessedImages:  50,
	}
	err := db.Create(scanPass).Error
	return scanPass, err
}

// createTestImageFiles creates multiple test images
func createTestImageFiles(db *gorm.DB, scanPassID uint, count int) ([]models.ImageFile, error) {
	images := make([]models.ImageFile, count)
	for i := 0; i < count; i++ {
		images[i] = models.ImageFile{
			ScanPassId: scanPassID,
			FilePath:   fmt.Sprintf("/test/image_%d.jpg", i),
			FileName:   fmt.Sprintf("image_%d.jpg", i),
			FileSize:   int64(1024 * (i + 1)),
		}
	}
	err := db.Create(&images).Error
	return images, err
}

// createTestPotentialMatch creates a test match
func createTestPotentialMatch(db *gorm.DB, targetID, matchID int64) (*models.PotentialMatch, error) {
	match := &models.PotentialMatch{
		Target:     targetID,
		Match:      matchID,
		Confidence: 95,
	}
	err := db.Create(match).Error
	return match, err
}
```

### Step 2: Test Scan Management Workflows

**File**: `pkg/app/scan_management_test.go`

```go
package app

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApp_GetScanPasses(t *testing.T) {
	app, _, cleanup := setupTestApp(t)
	defer cleanup()

	// Create test scans
	_, err := createTestScanPass(app.db, "completed")
	require.NoError(t, err)
	_, err = createTestScanPass(app.db, "in_progress")
	require.NoError(t, err)

	// Test GetScanPasses
	scans, err := app.GetScanPasses()
	require.NoError(t, err)
	assert.Len(t, scans, 2)
}

func TestApp_GetScanPassDetails(t *testing.T) {
	app, _, cleanup := setupTestApp(t)
	defer cleanup()

	scan, err := createTestScanPass(app.db, "completed")
	require.NoError(t, err)

	// Test GetScanPassDetails
	details, err := app.GetScanPassDetails(scan.ID)
	require.NoError(t, err)
	assert.Equal(t, scan.ID, details.ID)
	assert.Equal(t, "completed", details.Status)

	// Test non-existent scan
	_, err = app.GetScanPassDetails(99999)
	assert.Error(t, err)
}

func TestApp_DeleteScanPass(t *testing.T) {
	app, _, cleanup := setupTestApp(t)
	defer cleanup()

	scan, err := createTestScanPass(app.db, "completed")
	require.NoError(t, err)

	// Delete scan
	err = app.DeleteScanPass(scan.ID)
	require.NoError(t, err)

	// Verify deletion
	_, err = app.GetScanPassDetails(scan.ID)
	assert.Error(t, err)
}

func TestApp_GetActiveScan(t *testing.T) {
	app, _, cleanup := setupTestApp(t)
	defer cleanup()

	// No active scan
	activeScan, err := app.GetActiveScan()
	require.NoError(t, err)
	assert.Nil(t, activeScan)

	// Create active scan
	scan, err := createTestScanPass(app.db, "in_progress")
	require.NoError(t, err)

	// Get active scan
	activeScan, err = app.GetActiveScan()
	require.NoError(t, err)
	assert.NotNil(t, activeScan)
	assert.Equal(t, scan.ID, activeScan.ID)
}

// TODO: Test StartScan (requires mocking finder.Run)
// TODO: Test StartIncrementalScan
// TODO: Test GetScanPreview
```

### Step 3: Test Duplicate Detection Workflows

**File**: `pkg/app/duplicate_detection_test.go`

```go
package app

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApp_GetPotentialMatches(t *testing.T) {
	app, _, cleanup := setupTestApp(t)
	defer cleanup()

	// Create test data
	scan, err := createTestScanPass(app.db, "completed")
	require.NoError(t, err)

	images, err := createTestImageFiles(app.db, scan.ID, 5)
	require.NoError(t, err)

	// Create matches
	_, err = createTestPotentialMatch(app.db, int64(images[0].ID), int64(images[1].ID))
	require.NoError(t, err)

	// Get matches
	matches, err := app.GetPotentialMatches(scan.ID)
	require.NoError(t, err)
	assert.Len(t, matches, 1)
}

func TestApp_HandleDuplicateDecision(t *testing.T) {
	tests := []struct {
		name     string
		decision string
		wantErr  bool
	}{
		{
			name:     "keep_target",
			decision: "keep_target",
			wantErr:  false,
		},
		{
			name:     "keep_match",
			decision: "keep_match",
			wantErr:  false,
		},
		{
			name:     "ignore",
			decision: "ignore",
			wantErr:  false,
		},
		{
			name:     "invalid_decision",
			decision: "invalid",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, _, cleanup := setupTestApp(t)
			defer cleanup()

			// Create test match
			scan, _ := createTestScanPass(app.db, "completed")
			images, _ := createTestImageFiles(app.db, scan.ID, 2)
			match, _ := createTestPotentialMatch(app.db, int64(images[0].ID), int64(images[1].ID))

			// Handle decision
			err := app.HandleDuplicateDecision(match.ID, tt.decision)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TODO: Test GetDuplicateClusters
// TODO: Test HandleClusterDecision
// TODO: Test IgnorePotentialMatch
// TODO: Test ArchivePotentialMatch
```

### Step 4: Test Image Operations

**File**: `pkg/app/image_operations_test.go`

Test:
- GetScanImages with pagination/sorting
- GetImageThumbnail
- GetImageClassification
- FlagImage operations
- Export operations

### Step 5: Test Queue Management

**File**: `pkg/app/queue_management_test.go`

Test:
- GetQueueMetrics
- GetQueueStatus
- SetQueueWorkerCount
- ScaleQueueWorkers
- EnqueueImageComparison (with mocked queue)
- areAllQueuesIdle

### Step 6: Test Configuration & Settings

**File**: `pkg/app/configuration_test.go`

Test:
- GetConfig
- GetSettings / SaveSettings
- GetClassificationConfig / SaveClassificationConfig
- TestClassificationConnection (with mock)
- GetRuntimeConfig

### Step 7: Test PTY Terminal Sessions

**File**: `pkg/app/terminal_test.go`

Test:
- StartFixedTerminalSession
- ReadFixedTerminalOutput
- SendFixedTerminalInput
- StopFixedTerminalSession
- Session lifecycle and cleanup

### Step 8: Mock External Dependencies

**File**: `pkg/app/mocks_test.go`

Create mocks for:
- finder.Run (scan execution)
- Queue operations
- File system operations
- External commands

## Testing Checklist

### Scan Management
- [ ] GetScanPasses - empty, multiple scans
- [ ] GetScanPassDetails - valid, invalid ID
- [ ] DeleteScanPass - cascade delete
- [ ] GetActiveScan - no active, active scan
- [ ] StartScan - valid path, invalid path
- [ ] GetScanPreview - directory preview
- [ ] markScanAsComplete - workflow completion

### Duplicate Detection
- [ ] GetPotentialMatches - with/without matches
- [ ] GetPotentialMatchesWithFilter - filtering
- [ ] GetDuplicateClusters - cluster formation
- [ ] HandleDuplicateDecision - all decisions
- [ ] HandleClusterDecision - cluster resolution
- [ ] IgnorePotentialMatch / ArchivePotentialMatch

### Image Operations
- [ ] GetScanImages - pagination, sorting
- [ ] GetImageThumbnail - valid, missing image
- [ ] GetImageClassification - classified, unclassified
- [ ] ClassifyScanImages - full scan classification
- [ ] ClassifySelectedImages - selective classification
- [ ] FlagImage / UnflagImage
- [ ] UpdateFlaggedImageNotes / UpdateFlaggedImageTags
- [ ] ExportFlaggedImages - various options

### Queue Management
- [ ] initializeQueueManager - initialization
- [ ] GetQueueMetrics - metrics retrieval
- [ ] GetQueueStatus - status check
- [ ] SetQueueWorkerCount - scaling
- [ ] EnqueueImageComparison - task enqueue
- [ ] areAllQueuesIdle - idle detection

### Configuration
- [ ] GetConfig / GetSettings
- [ ] SaveSettings - persistence
- [ ] GetClassificationConfig / SaveClassificationConfig
- [ ] TestClassificationConnection - provider test

### Terminal
- [ ] StartFixedTerminalSession - session creation
- [ ] ReadFixedTerminalOutput - output reading
- [ ] SendFixedTerminalInput - input sending
- [ ] StopFixedTerminalSession - cleanup
- [ ] Session concurrency handling

### Error Scenarios
- [ ] Invalid IDs
- [ ] Missing files
- [ ] Database errors
- [ ] Queue failures
- [ ] Concurrent operations
- [ ] Resource cleanup

## Completion Criteria

- [ ] All critical Wails binding methods tested
- [ ] Test coverage > 70% for pkg/app
- [ ] All workflow tests passing
- [ ] External dependencies mocked
- [ ] Error scenarios covered
- [ ] Integration with DAOs validated
- [ ] Queue operations tested
- [ ] Terminal sessions tested
- [ ] All tests pass: `go test ./pkg/app/...`

## Notes

- Mock external dependencies (finder, queue, file system)
- Use table-driven tests for similar operations
- Test Wails runtime interactions where possible
- Focus on business logic, not framework code
- Ensure proper cleanup of PTY sessions in tests
- Test concurrent access to shared state (sessions map)

## Estimated Effort

**Time**: 3-4 days
**Complexity**: High
**Priority**: CRITICAL
