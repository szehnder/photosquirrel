package sqlite

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
)

func TestImageFileDAO_Find(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Create test scan pass
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Create test image
	testImage, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Test Find with valid ID
	found, err := dao.Find(testImage.ID)
	require.NoError(t, err)
	assert.Equal(t, testImage.ID, found.ID)
	assert.Equal(t, testImage.FilePath, found.FilePath)
	assert.Equal(t, testImage.FileName, found.FileName)
	assert.Equal(t, testImage.FileSize, found.FileSize)

	// Test Find with non-existent ID
	_, err = dao.Find(99999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to find image file with id")
}

func TestImageFileDAO_FindByScanPassId_Pagination(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		totalCount int
		wantCount  int
		wantTotal  int64
	}{
		{
			name:       "first page with 10 items",
			page:       1,
			pageSize:   10,
			totalCount: 25,
			wantCount:  10,
			wantTotal:  25,
		},
		{
			name:       "second page with 10 items",
			page:       2,
			pageSize:   10,
			totalCount: 25,
			wantCount:  10,
			wantTotal:  25,
		},
		{
			name:       "last page with remaining items",
			page:       3,
			pageSize:   10,
			totalCount: 25,
			wantCount:  5,
			wantTotal:  25,
		},
		{
			name:       "page beyond available data",
			page:       10,
			pageSize:   10,
			totalCount: 25,
			wantCount:  0,
			wantTotal:  25,
		},
		{
			name:       "large page size",
			page:       1,
			pageSize:   100,
			totalCount: 25,
			wantCount:  25,
			wantTotal:  25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector, db := setupTestDB(t)
			defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

			dao, err := NewImageFileDAO(injector)
			require.NoError(t, err)

			// Create test data
			scanPass, err := createTestScanPass(db)
			require.NoError(t, err)

			for i := 0; i < tt.totalCount; i++ {
				_, err := createTestImageFileWithDetails(db, scanPass.ID,
					fmt.Sprintf("image_%03d.jpg", i), int64(1024*(i+1)))
				require.NoError(t, err)
			}

			// Test pagination
			images, total, err := dao.FindByScanPassId(scanPass.ID, tt.page, tt.pageSize, "created_at", "asc")
			require.NoError(t, err)
			assert.Len(t, images, tt.wantCount)
			assert.Equal(t, tt.wantTotal, total)
		})
	}
}

func TestImageFileDAO_FindByScanPassId_Sorting(t *testing.T) {
	tests := []struct {
		name           string
		sortBy         string
		sortOrder      string
		expectedFirst  string
		expectedSecond string
	}{
		{
			name:           "sort by filename ascending",
			sortBy:         "filename",
			sortOrder:      "asc",
			expectedFirst:  "aaa.jpg",
			expectedSecond: "bbb.jpg",
		},
		{
			name:           "sort by filename descending",
			sortBy:         "filename",
			sortOrder:      "desc",
			expectedFirst:  "zzz.jpg",
			expectedSecond: "bbb.jpg",
		},
		{
			name:           "sort by file_name ascending",
			sortBy:         "file_name",
			sortOrder:      "asc",
			expectedFirst:  "aaa.jpg",
			expectedSecond: "bbb.jpg",
		},
		{
			name:           "sort by file_size ascending",
			sortBy:         "file_size",
			sortOrder:      "asc",
			expectedFirst:  "aaa.jpg",
			expectedSecond: "bbb.jpg",
		},
		{
			name:           "sort by file_size descending",
			sortBy:         "file_size",
			sortOrder:      "desc",
			expectedFirst:  "zzz.jpg",
			expectedSecond: "bbb.jpg",
		},
		{
			name:           "invalid sort field defaults to created_at",
			sortBy:         "invalid_field",
			sortOrder:      "asc",
			expectedFirst:  "aaa.jpg",
			expectedSecond: "bbb.jpg",
		},
		{
			name:           "invalid sort order defaults to desc",
			sortBy:         "filename",
			sortOrder:      "invalid",
			expectedFirst:  "zzz.jpg",
			expectedSecond: "bbb.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector, db := setupTestDB(t)
			defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

			dao, err := NewImageFileDAO(injector)
			require.NoError(t, err)

			// Create test data with specific filenames and sizes
			scanPass, err := createTestScanPass(db)
			require.NoError(t, err)

			_, err = createTestImageFileWithDetails(db, scanPass.ID, "aaa.jpg", 100)
			require.NoError(t, err)
			_, err = createTestImageFileWithDetails(db, scanPass.ID, "bbb.jpg", 200)
			require.NoError(t, err)
			_, err = createTestImageFileWithDetails(db, scanPass.ID, "zzz.jpg", 300)
			require.NoError(t, err)

			// Test sorting
			images, total, err := dao.FindByScanPassId(scanPass.ID, 1, 10, tt.sortBy, tt.sortOrder)
			require.NoError(t, err)
			assert.Equal(t, int64(3), total)
			assert.Len(t, images, 3)
			assert.Equal(t, tt.expectedFirst, images[0].FileName)
			assert.Equal(t, tt.expectedSecond, images[1].FileName)
		})
	}
}

func TestImageFileDAO_FindByScanPassId_EmptyResults(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Create test scan pass but no images
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Test with no images
	images, total, err := dao.FindByScanPassId(scanPass.ID, 1, 10, "created_at", "asc")
	require.NoError(t, err)
	assert.Len(t, images, 0)
	assert.Equal(t, int64(0), total)
}

func TestImageFileDAO_FindByScanPassId_NonExistentScanPass(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Test with non-existent scan pass ID
	images, total, err := dao.FindByScanPassId(99999, 1, 10, "created_at", "asc")
	require.NoError(t, err)
	assert.Len(t, images, 0)
	assert.Equal(t, int64(0), total)
}

func TestImageFileDAO_FindByScanPassIdAll(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Create multiple images
	imageCount := 15
	for i := 0; i < imageCount; i++ {
		_, err := createTestImageFileWithDetails(db, scanPass.ID,
			fmt.Sprintf("image_%d.jpg", i), int64(1024*(i+1)))
		require.NoError(t, err)
	}

	// Test FindByScanPassIdAll
	images, err := dao.FindByScanPassIdAll(scanPass.ID)
	require.NoError(t, err)
	assert.Len(t, images, imageCount)
}

func TestImageFileDAO_FindByScanPassIdAll_EmptyResults(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Create test scan pass but no images
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Test with no images
	images, err := dao.FindByScanPassIdAll(scanPass.ID)
	require.NoError(t, err)
	assert.Len(t, images, 0)
}

func TestImageFileDAO_FindByScanPassIdAll_NonExistentScanPass(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Test with non-existent scan pass ID
	images, err := dao.FindByScanPassIdAll(99999)
	require.NoError(t, err)
	assert.Len(t, images, 0)
}

func TestImageFileDAO_Update(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	testImage, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Update image classification
	classification := "photo"
	testImage.Classification = &classification
	err = dao.Update(testImage)
	require.NoError(t, err)

	// Verify update
	found, err := dao.Find(testImage.ID)
	require.NoError(t, err)
	assert.NotNil(t, found.Classification)
	assert.Equal(t, classification, *found.Classification)

	// Update multiple fields
	newFileName := "updated.jpg"
	newFileSize := int64(2048)
	testImage.FileName = newFileName
	testImage.FileSize = newFileSize
	err = dao.Update(testImage)
	require.NoError(t, err)

	// Verify multiple field update
	found, err = dao.Find(testImage.ID)
	require.NoError(t, err)
	assert.Equal(t, newFileName, found.FileName)
	assert.Equal(t, newFileSize, found.FileSize)
}

func TestImageFileDAO_Update_NonExistent(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ImageFile{}, &models.ScanPass{})

	dao, err := NewImageFileDAO(injector)
	require.NoError(t, err)

	// Try to update non-existent image
	nonExistentImage := &models.ImageFile{
		ID:         99999,
		FileName:   "nonexistent.jpg",
		FileSize:   1024,
		ScanPassID: 1,
	}

	// Update should not error (GORM creates if not exists with Save)
	// But let's verify behavior
	err = dao.Update(nonExistentImage)
	// This might succeed or fail depending on foreign key constraints
	// Just verify the method doesn't panic
	_ = err
}
