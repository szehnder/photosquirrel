# Plan 001: Database Layer Tests (pkg/dao/*)

## Objective

Add comprehensive test coverage for the database access object (DAO) layer supporting both SQLite and MongoDB implementations. This is CRITICAL as 1500+ LOC of database operations are currently untested.

## Priority: CRITICAL

- **Risk**: Database operations are the foundation of the application
- **Lines of Code**: 1500+ LOC untested
- **Files**: 13 DAO implementation files (8 SQLite, 5 MongoDB)

## Files to Test

### SQLite DAOs (pkg/dao/sqlite/)
- `image_file_dao.go` - Image CRUD operations, pagination, sorting
- `scan_pass_dao.go` - Scan session management
- `potential_match_dao.go` - Duplicate match operations
- `potential_match_details_dao.go` - Match detail queries
- `folder_scan_history_dao.go` - Folder tracking
- `flagged_image_dao.go` - Flagged image operations
- `connection.go` - Database connection setup
- `migrations.go` - Migration management

### MongoDB DAOs (pkg/dao/mongo/)
- `image_file_dao.go` - MongoDB image operations
- `scan_pass_dao.go` - MongoDB scan operations
- `potential_match_dao.go` - MongoDB match operations
- `potential_match_details_dao.go` - MongoDB detail queries
- `folder_scan_history_dao.go` - MongoDB folder tracking

## Implementation Steps

### Step 1: Create Test Infrastructure

**File**: `pkg/dao/sqlite/dao_test_utils.go`

```go
package sqlite

import (
	"testing"
	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) (*do.Injector, *gorm.DB) {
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
	)
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	// Setup DI injector
	injector := do.New()
	do.ProvideValue(injector, db)

	return injector, db
}

// createTestImageFile creates a test image file record
func createTestImageFile(db *gorm.DB, scanPassID uint) (*models.ImageFile, error) {
	image := &models.ImageFile{
		ScanPassId: scanPassID,
		FilePath:   "/test/path/image.jpg",
		FileName:   "image.jpg",
		FileSize:   1024,
	}
	err := db.Create(image).Error
	return image, err
}

// createTestScanPass creates a test scan pass record
func createTestScanPass(db *gorm.DB) (*models.ScanPass, error) {
	scanPass := &models.ScanPass{
		DirectoryPath: "/test/directory",
		Status:        "completed",
	}
	err := db.Create(scanPass).Error
	return scanPass, err
}
```

### Step 2: Test ImageFileDAO (SQLite)

**File**: `pkg/dao/sqlite/image_file_dao_test.go`

```go
package sqlite

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageFileDAO_Find(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Close()

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Create test scan pass
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Create test image
	testImage, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Test Find
	found, err := dao.Find(testImage.ID)
	require.NoError(t, err)
	assert.Equal(t, testImage.ID, found.ID)
	assert.Equal(t, testImage.FilePath, found.FilePath)

	// Test Find with non-existent ID
	_, err = dao.Find(99999)
	assert.Error(t, err)
}

func TestImageFileDAO_FindByScanPassId(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		sortBy     string
		sortOrder  string
		wantCount  int
		wantTotal  int64
	}{
		{
			name:      "first page",
			page:      1,
			pageSize:  10,
			sortBy:    "filename",
			sortOrder: "asc",
			wantCount: 10,
			wantTotal: 25,
		},
		{
			name:      "second page",
			page:      2,
			pageSize:  10,
			sortBy:    "file_size",
			sortOrder: "desc",
			wantCount: 10,
			wantTotal: 25,
		},
		{
			name:      "last page",
			page:      3,
			pageSize:  10,
			sortBy:    "created_at",
			sortOrder: "asc",
			wantCount: 5,
			wantTotal: 25,
		},
		{
			name:      "invalid sort field defaults",
			page:      1,
			pageSize:  10,
			sortBy:    "invalid_field",
			sortOrder: "invalid",
			wantCount: 10,
			wantTotal: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector, db := setupTestDB(t)
			defer db.Close()

			dao, err := NewImageFileDAO(injector)
			require.NoError(t, err)

			// Create test data (25 images)
			scanPass, err := createTestScanPass(db)
			require.NoError(t, err)

			for i := 0; i < 25; i++ {
				_, err := createTestImageFile(db, scanPass.ID)
				require.NoError(t, err)
			}

			// Test pagination
			images, total, err := dao.FindByScanPassId(scanPass.ID, tt.page, tt.pageSize, tt.sortBy, tt.sortOrder)
			require.NoError(t, err)
			assert.Len(t, images, tt.wantCount)
			assert.Equal(t, tt.wantTotal, total)
		})
	}
}

func TestImageFileDAO_Update(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Close()

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	testImage, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Update image
	classification := "photo"
	testImage.Classification = &classification
	err = dao.Update(testImage)
	require.NoError(t, err)

	// Verify update
	found, err := dao.Find(testImage.ID)
	require.NoError(t, err)
	assert.NotNil(t, found.Classification)
	assert.Equal(t, classification, *found.Classification)
}
```

### Step 3: Test ScanPassDAO (SQLite)

**File**: `pkg/dao/sqlite/scan_pass_dao_test.go`

Similar patterns testing:
- CRUD operations
- Status updates
- Query methods
- Progress tracking

### Step 4: Test PotentialMatchDAO (SQLite)

**File**: `pkg/dao/sqlite/potential_match_dao_test.go`

Test cases:
- Creating match pairs
- Duplicate prevention (OnConflict handling)
- Confidence scoring queries
- Match retrieval with pagination

### Step 5: Test MongoDB DAOs

**File**: `pkg/dao/mongo/dao_test_utils.go`

```go
package mongo

import (
	"context"
	"testing"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// setupTestMongoDB creates a test MongoDB connection
// Requires MongoDB running on localhost:27017 or use testcontainers
func setupTestMongoDB(t *testing.T) (*mongo.Database, func()) {
	// Option 1: Use real MongoDB (require in CI/CD)
	client, err := mongo.Connect(context.Background(),
		options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skip("MongoDB not available, skipping tests")
	}

	db := client.Database("photosquirrel_test")

	cleanup := func() {
		db.Drop(context.Background())
		client.Disconnect(context.Background())
	}

	return db, cleanup
}
```

**Files**:
- `pkg/dao/mongo/image_file_dao_test.go`
- `pkg/dao/mongo/scan_pass_dao_test.go`
- `pkg/dao/mongo/potential_match_dao_test.go`

### Step 6: Test Database Connection Management

**File**: `pkg/dao/sqlite/connection_test.go`

Test:
- Connection initialization
- Transaction handling
- Connection pooling
- Error scenarios

### Step 7: Test Migration System

**File**: `pkg/dao/sqlite/migrations_test.go`

Test:
- Migration up/down
- Schema validation
- Data integrity
- Index creation

## Testing Checklist

### SQLite DAOs
- [ ] ImageFileDAO.Find() - valid and invalid IDs
- [ ] ImageFileDAO.FindByScanPassId() - pagination, sorting
- [ ] ImageFileDAO.FindByScanPassIdAll() - fetch all
- [ ] ImageFileDAO.Update() - field updates
- [ ] ScanPassDAO - create, read, update, delete
- [ ] PotentialMatchDAO - match creation, conflict handling
- [ ] PotentialMatchDetailsDAO - detail queries
- [ ] FolderScanHistoryDAO - history tracking
- [ ] FlaggedImageDAO - flag operations
- [ ] Connection management - init, transactions
- [ ] Migrations - up, down, validation

### MongoDB DAOs
- [ ] ImageFileDAO (MongoDB) - CRUD operations
- [ ] ScanPassDAO (MongoDB) - CRUD operations
- [ ] PotentialMatchDAO (MongoDB) - match operations
- [ ] PotentialMatchDetailsDAO (MongoDB) - queries
- [ ] FolderScanHistoryDAO (MongoDB) - history

### Cross-Database Consistency
- [ ] Same queries return equivalent results (SQLite vs MongoDB)
- [ ] Both backends handle edge cases identically
- [ ] Error handling is consistent

### Error Scenarios
- [ ] Invalid IDs
- [ ] Database connection failures
- [ ] Constraint violations
- [ ] Transaction rollbacks
- [ ] Concurrent operations

## Completion Criteria

- [ ] All 13 DAO files have corresponding test files
- [ ] Test coverage > 80% for pkg/dao/*
- [ ] All CRUD operations tested
- [ ] Pagination and sorting validated
- [ ] Error scenarios covered
- [ ] Both SQLite and MongoDB implementations tested
- [ ] Test utilities are reusable
- [ ] Tests can run in CI/CD (no external dependencies or skip gracefully)
- [ ] All tests pass: `go test ./pkg/dao/...`

## Notes

- Use in-memory SQLite (`:memory:`) for fast tests
- For MongoDB tests, either use testcontainers or skip if MongoDB unavailable
- Follow existing test patterns from pkg/hasher and pkg/workerpool
- Use testify/assert for assertions
- Ensure tests are isolated (each test creates fresh DB)
- Mock external dependencies where appropriate

## Estimated Effort

**Time**: 2-3 days
**Complexity**: Medium-High
**Priority**: CRITICAL
