package postgres_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/dao/postgres"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type PostgresDAOTestSuite struct {
	suite.Suite
	db       *gorm.DB
	injector *do.Injector
}

func (suite *PostgresDAOTestSuite) SetupSuite() {
	// Use SQLite in-memory database for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(suite.T(), err)

	// Auto-migrate the schema
	err = db.AutoMigrate(
		&models.ScanPass{},
		&models.ImageFile{},
		&models.PotentialMatch{},
		&models.FolderScanHistory{},
	)
	require.NoError(suite.T(), err)

	suite.db = db

	// Create injector for dependency injection
	suite.injector = do.DefaultInjector
	do.Provide(suite.injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
}

func (suite *PostgresDAOTestSuite) TearDownSuite() {
	// Clean up injector
	suite.injector.Shutdown()
}

func (suite *PostgresDAOTestSuite) SetupTest() {
	// Clean database before each test
	suite.db.Exec("DELETE FROM image_files")
	suite.db.Exec("DELETE FROM potential_matches")
	suite.db.Exec("DELETE FROM scan_passes")
	suite.db.Exec("DELETE FROM folder_scan_histories")
}

func TestPostgresDAOSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping DAO tests in short mode")
	}
	suite.Run(t, new(PostgresDAOTestSuite))
}

func (suite *PostgresDAOTestSuite) TestScanPassDAO() {
	dao, err := postgres.NewScanPassDAO(suite.injector)
	require.NoError(suite.T(), err)

	// Create test scan passes
	scanPass1 := models.ScanPass{
		Target:      "/path/to/test1",
		FilesFound:  10,
		ImagesFound: 8,
		StartTime:   time.Now().Add(-time.Hour),
		Status:      "completed",
	}

	scanPass2 := models.ScanPass{
		Target:      "/path/to/test2",
		FilesFound:  20,
		ImagesFound: 15,
		StartTime:   time.Now().Add(-30 * time.Minute),
		Status:      "pending",
	}

	// Save scan passes to database
	result1 := suite.db.Create(&scanPass1)
	require.NoError(suite.T(), result1.Error)

	result2 := suite.db.Create(&scanPass2)
	require.NoError(suite.T(), result2.Error)

	suite.Run("Find", func() {
		found, err := dao.Find(scanPass1.ID)
		require.NoError(err)
		assert.Equal(scanPass1.ID, found.ID)
		assert.Equal(scanPass1.Target, found.Target)
		assert.Equal(scanPass1.FilesFound, found.FilesFound)
		assert.Equal(scanPass1.Status, found.Status)
	})

	suite.Run("FindAll", func() {
		scanPasses, err := dao.FindAll(false)
		require.NoError(err)
		assert.Len(scanPasses, 2)

		// Sort by ID to ensure consistent order
		if scanPasses[0].ID > scanPasses[1].ID {
			scanPasses[0], scanPasses[1] = scanPasses[1], scanPasses[0]
		}

		assert.Equal(scanPass1.Target, scanPasses[0].Target)
		assert.Equal(scanPass2.Target, scanPasses[1].Target)
	})

	suite.Run("FindMostRecent", func() {
		recent, err := dao.FindMostRecent()
		require.NoError(err)
		// Should return scanPass2 as it has the later start time
		assert.Equal(scanPass2.ID, recent.ID)
		assert.Equal(scanPass2.Target, recent.Target)
	})

	suite.Run("Archive", func() {
		err := dao.Archive(scanPass1.ID)
		require.NoError(err)

		// Verify archived
		var archived models.ScanPass
		result := suite.db.First(&archived, scanPass1.ID)
		require.NoError(result.Error)
		assert.NotNil(archived.ArchivedAt)

		// FindAll should only return non-archived when includeArchive is false
		scanPasses, err := dao.FindAll(false)
		require.NoError(err)
		assert.Len(scanPasses, 1)
		assert.Equal(scanPass2.ID, scanPasses[0].ID)

		// FindAll should return all when includeArchive is true
		allScanPasses, err := dao.FindAll(true)
		require.NoError(err)
		assert.Len(allScanPasses, 2)
	})
}

func (suite *PostgresDAOTestSuite) TestImageFileDAO() {
	dao, err := postgres.NewImageFileDAO(suite.injector)
	require.NoError(suite.T(), err)

	// Create test scan pass
	scanPass := models.ScanPass{
		Target: "/test/path",
		Status: "completed",
	}
	result := suite.db.Create(&scanPass)
	require.NoError(suite.T(), result.Error)

	// Create test image files
	imageFile1 := models.ImageFile{
		FileName:   "image1.jpg",
		FilePath:   "/test/path/image1.jpg",
		FileSize:   1024,
		ScanPassID: scanPass.ID,
		Status:     "active",
	}

	imageFile2 := models.ImageFile{
		FileName:   "image2.jpg",
		FilePath:   "/test/path/image2.jpg",
		FileSize:   2048,
		ScanPassID: scanPass.ID,
		Status:     "active",
	}

	imageFile3 := models.ImageFile{
		FileName:   "image3.jpg",
		FilePath:   "/test/path/image3.jpg",
		FileSize:   512,
		ScanPassID: scanPass.ID,
		Status:     "active",
	}

	// Save to database
	suite.db.Create(&imageFile1)
	suite.db.Create(&imageFile2)
	suite.db.Create(&imageFile3)

	suite.Run("Find", func() {
		found, err := dao.Find(imageFile1.ID)
		require.NoError(err)
		assert.Equal(imageFile1.ID, found.ID)
		assert.Equal(imageFile1.FileName, found.FileName)
		assert.Equal(imageFile1.FilePath, found.FilePath)
		assert.Equal(imageFile1.ScanPassID, found.ScanPassID)
	})

	suite.Run("FindByScanPassId", func() {
		images, total, err := dao.FindByScanPassId(scanPass.ID, 1, 10, "file_name", "asc")
		require.NoError(err)
		assert.Len(images, 3)
		assert.Equal(int64(3), total)

		// Verify sorting by file_name
		assert.Equal("image1.jpg", images[0].FileName)
		assert.Equal("image2.jpg", images[1].FileName)
		assert.Equal("image3.jpg", images[2].FileName)
	})

	suite.Run("FindByScanPassId_Pagination", func() {
		images, total, err := dao.FindByScanPassId(scanPass.ID, 1, 2, "file_name", "asc")
		require.NoError(err)
		assert.Len(images, 2)
		assert.Equal(int64(3), total)

		// Second page
		images2, total2, err := dao.FindByScanPassId(scanPass.ID, 2, 2, "file_name", "asc")
		require.NoError(err)
		assert.Len(images2, 1)
		assert.Equal(int64(3), total2)
		assert.Equal("image3.jpg", images2[0].FileName)
	})

	suite.Run("FindByScanPassId_SortBySize", func() {
		images, _, err := dao.FindByScanPassId(scanPass.ID, 1, 10, "file_size", "desc")
		require.NoError(err)
		assert.Len(images, 3)

		// Should be sorted by file_size descending
		assert.Equal(int64(2048), images[0].FileSize)
		assert.Equal(int64(1024), images[1].FileSize)
		assert.Equal(int64(512), images[2].FileSize)
	})

	suite.Run("FindByScanPassIdAll", func() {
		images, err := dao.FindByScanPassIdAll(scanPass.ID)
		require.NoError(err)
		assert.Len(images, 3)
	})

	suite.Run("FindByScanPassId_NoResults", func() {
		images, total, err := dao.FindByScanPassId(999, 1, 10, "file_name", "asc")
		require.NoError(err)
		assert.Len(images, 0)
		assert.Equal(int64(0), total)
	})
}

func (suite *PostgresDAOTestSuite) TestPotentialMatchDAO() {
	dao, err := postgres.NewPotentialMatchDAO(suite.injector)
	require.NoError(suite.T(), err)

	// Create test potential match
	potentialMatch := models.PotentialMatch{
		Target:     100,
		Match:      200,
		Confidence: 85,
		IgnoredAt:  0,
	}

	result := suite.db.Create(&potentialMatch)
	require.NoError(suite.T(), result.Error)

	suite.Run("Ignore", func() {
		err := dao.Ignore(int64(potentialMatch.ID))
		require.NoError(err)

		// Verify ignored
		var ignored models.PotentialMatch
		result := suite.db.First(&ignored, potentialMatch.ID)
		require.NoError(result.Error)
		assert.Greater(ignored.IgnoredAt, int64(0))
	})

	suite.Run("Archive", func() {
		err := dao.Archive(int64(potentialMatch.ID))
		require.NoError(err)

		// Verify archived
		var archived models.PotentialMatch
		result := suite.db.First(&archived, potentialMatch.ID)
		require.NoError(result.Error)
		assert.NotNil(archived.ArchivedAt)
	})
}

func (suite *PostgresDAOTestSuite) TestFolderScanHistoryDAO() {
	dao, err := postgres.NewFolderScanHistoryDAO(suite.injector)
	require.NoError(suite.T(), err)

	testPath := "/test/folder/path"

	suite.Run("Find_NotExists", func() {
		history, err := dao.Find(testPath)
		require.NoError(err)
		assert.Nil(history)
	})

	suite.Run("CreateOrUpdate_Create", func() {
		history := &models.FolderScanHistory{
			FolderPath:     testPath,
			LastScannedAt:  time.Now(),
			FileCount:      10,
			TotalSize:      1024000,
		}

		err := dao.CreateOrUpdate(history)
		require.NoError(err)
		assert.NotZero(history.ID)
	})

	suite.Run("Find_Exists", func() {
		history, err := dao.Find(testPath)
		require.NoError(err)
		require.NotNil(history)
		assert.Equal(testPath, history.FolderPath)
		assert.Equal(int64(10), history.FileCount)
		assert.Equal(int64(1024000), history.TotalSize)
	})

	suite.Run("CreateOrUpdate_Update", func() {
		history := &models.FolderScanHistory{
			FolderPath:     testPath,
			LastScannedAt:  time.Now(),
			FileCount:      20,
			TotalSize:      2048000,
		}

		err := dao.CreateOrUpdate(history)
		require.NoError(err)

		// Verify updated
		updated, err := dao.Find(testPath)
		require.NoError(err)
		require.NotNil(updated)
		assert.Equal(int64(20), updated.FileCount)
		assert.Equal(int64(2048000), updated.TotalSize)
	})

	suite.Run("Delete", func() {
		err := dao.Delete(testPath)
		require.NoError(err)

		// Verify deleted
		history, err := dao.Find(testPath)
		require.NoError(err)
		assert.Nil(history)
	})

	suite.Run("Delete_NotExists", func() {
		err := dao.Delete("/non/existent/path")
		require.NoError(err) // Should not error even if doesn't exist
	})
}

// Test error conditions
func (suite *PostgresDAOTestSuite) TestErrorConditions() {
	suite.Run("ScanPassDAO_FindNonExistent", func() {
		dao, err := postgres.NewScanPassDAO(suite.injector)
		require.NoError(suite.T(), err)

		_, err = dao.Find(99999)
		assert.Error(err)
		assert.Contains(err.Error(), "record not found")
	})

	suite.Run("ImageFileDAO_FindNonExistent", func() {
		dao, err := postgres.NewImageFileDAO(suite.injector)
		require.NoError(suite.T(), err)

		_, err = dao.Find(99999)
		assert.Error(err)
		assert.Contains(err.Error(), "record not found")
	})

	suite.Run("ScanPassDAO_FindMostRecent_Empty", func() {
		dao, err := postgres.NewScanPassDAO(suite.injector)
		require.NoError(suite.T(), err)

		_, err = dao.FindMostRecent()
		assert.Error(err)
		assert.Contains(err.Error(), "record not found")
	})
}

// Test concurrent access
func (suite *PostgresDAOTestSuite) TestConcurrentAccess() {
	if os.Getenv("SKIP_CONCURRENT_TESTS") != "" {
		suite.T().Skip("Skipping concurrent tests")
	}

	dao, err := postgres.NewScanPassDAO(suite.injector)
	require.NoError(suite.T(), err)

	// Create multiple scan passes concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			scanPass := models.ScanPass{
				Target: fmt.Sprintf("/concurrent/test/%d", id),
				Status: "completed",
			}

			result := suite.db.Create(&scanPass)
			assert.NoError(suite.T(), result.Error)
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all scan passes were created
	scanPasses, err := dao.FindAll(false)
	require.NoError(suite.T(), err)
	assert.Len(scanPasses, 10)
}

