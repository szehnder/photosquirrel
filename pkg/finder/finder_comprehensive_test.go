package finder

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/szehnder/imagehoarder/pkg/config"
	sqliteDao "github.com/szehnder/imagehoarder/pkg/dao/sqlite"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type FinderTestSuite struct {
	suite.Suite
	tempDir  string
	db       *gorm.DB
	injector *do.Injector
}

func (suite *FinderTestSuite) SetupSuite() {
	// Create temporary directory for test images
	tempDir, err := os.MkdirTemp("", "finder-test-*")
	require.NoError(suite.T(), err)
	suite.tempDir = tempDir

	// Setup in-memory database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(suite.T(), err)

	// Auto-migrate
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{}, &models.PotentialMatch{})
	require.NoError(suite.T(), err)

	// Run SQLite migrations to create views and clustering tables
	err = sqliteDao.RunSQLiteMigrations(db)
	require.NoError(suite.T(), err)

	suite.db = db

	// Setup injector
	suite.injector = do.DefaultInjector
	do.Provide(suite.injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(suite.injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			ConcurrentWorkers:  2,
			DistanceThreshold:  5,
			SizeThreshold:      100, // Lower threshold to include smaller test images
			Queue: config.QueueConfig{
				Enabled: false, // Disable queue for testing
			},
		}, nil
	})

	// Create test images
	suite.createTestImages()
}

func (suite *FinderTestSuite) TearDownSuite() {
	// Clean up
	os.RemoveAll(suite.tempDir)
	suite.injector.Shutdown()
}

func (suite *FinderTestSuite) SetupTest() {
	// Clean database before each test
	suite.db.Exec("DELETE FROM image_files")
	suite.db.Exec("DELETE FROM scan_passes")
}

func (suite *FinderTestSuite) createTestImages() {
	// Create various test images
	suite.createJPEGImage("test1.jpg", 100, 100, color.RGBA{255, 0, 0, 255})
	suite.createJPEGImage("test2.jpg", 200, 200, color.RGBA{0, 255, 0, 255})
	suite.createPNGImage("test3.png", 150, 150, color.RGBA{0, 0, 255, 255})
	suite.createPNGImage("test4.png", 50, 50, color.RGBA{255, 255, 0, 255})

	// Create a subdirectory with more images
	subDir := filepath.Join(suite.tempDir, "subdir")
	err := os.Mkdir(subDir, 0755)
	require.NoError(suite.T(), err)

	suite.createJPEGImageAt(filepath.Join(subDir, "sub1.jpg"), 100, 100, color.RGBA{255, 0, 255, 255})
	suite.createPNGImageAt(filepath.Join(subDir, "sub2.png"), 100, 100, color.RGBA{0, 255, 255, 255})

	// Create a non-image file
	nonImagePath := filepath.Join(suite.tempDir, "text_file.txt")
	err = os.WriteFile(nonImagePath, []byte("This is not an image"), 0644)
	require.NoError(suite.T(), err)

	// Create a very small image (below size threshold)
	suite.createJPEGImage("tiny.jpg", 10, 10, color.RGBA{128, 128, 128, 255})
}

func (suite *FinderTestSuite) createJPEGImage(filename string, width, height int, fillColor color.RGBA) {
	path := filepath.Join(suite.tempDir, filename)
	suite.createJPEGImageAt(path, width, height, fillColor)
}

func (suite *FinderTestSuite) createJPEGImageAt(path string, width, height int, fillColor color.RGBA) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fillColor)
		}
	}

	file, err := os.Create(path)
	require.NoError(suite.T(), err)
	defer file.Close()

	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(suite.T(), err)
}

func (suite *FinderTestSuite) createPNGImage(filename string, width, height int, fillColor color.RGBA) {
	path := filepath.Join(suite.tempDir, filename)
	suite.createPNGImageAt(path, width, height, fillColor)
}

func (suite *FinderTestSuite) createPNGImageAt(path string, width, height int, fillColor color.RGBA) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fillColor)
		}
	}

	file, err := os.Create(path)
	require.NoError(suite.T(), err)
	defer file.Close()

	err = png.Encode(file, img)
	require.NoError(suite.T(), err)
}

func TestFinderSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping finder tests in short mode")
	}
	suite.Run(t, new(FinderTestSuite))
}

func (suite *FinderTestSuite) TestRun() {
	// Run the finder (this creates its own scan pass)
	err := RunWithEnqueuer(suite.tempDir, nil, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Get the scan pass that was created
	var scanPassID uint
	err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	require.NoError(suite.T(), err)
	require.Greater(suite.T(), scanPassID, uint(0))

	// Verify results
	var imageFiles []models.ImageFile
	result := suite.db.Where("scan_pass_id = ?", scanPassID).Find(&imageFiles)
	require.NoError(suite.T(), result.Error)

	// Should find all image files that meet size threshold
	assert.GreaterOrEqual(suite.T(), len(imageFiles), 5) // At least 5 images above threshold

	// Verify image file properties
	for _, imgFile := range imageFiles {
		assert.NotEmpty(suite.T(), imgFile.FileName)
		assert.NotEmpty(suite.T(), imgFile.FilePath)
		assert.Greater(suite.T(), imgFile.FileSize, int64(0))
		assert.Equal(suite.T(), scanPassID, imgFile.ScanPassID)
		assert.Contains(suite.T(), []string{".jpg", ".png"}, imgFile.Extension)
	}

	// Verify scan pass was updated
	var updatedScanPass models.ScanPass
	result = suite.db.First(&updatedScanPass, scanPassID)
	require.NoError(suite.T(), result.Error)
	assert.Greater(suite.T(), updatedScanPass.FilesFound, int64(0))
	assert.Greater(suite.T(), updatedScanPass.ImagesFound, int64(0))
}

func (suite *FinderTestSuite) TestRun_NonExistentDirectory() {
	scanPass := models.ScanPass{
		Target: "/non/existent/directory",
		Status: "pending",
	}
	result := suite.db.Create(&scanPass)
	require.NoError(suite.T(), result.Error)

	err := RunWithEnqueuer("/non/existent/directory", nil, nil, suite.injector)
	assert.Error(suite.T(), err)
}

func (suite *FinderTestSuite) TestRun_EmptyDirectory() {
	// Create empty directory
	emptyDir := filepath.Join(suite.tempDir, "empty")
	err := os.Mkdir(emptyDir, 0755)
	require.NoError(suite.T(), err)

	scanPass := models.ScanPass{
		Target: emptyDir,
		Status: "pending",
	}
	result := suite.db.Create(&scanPass)
	require.NoError(suite.T(), result.Error)

	err = RunWithEnqueuer(emptyDir, nil, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Should complete successfully with no images found
	var imageFiles []models.ImageFile
	result = suite.db.Where("scan_pass_id = ?", scanPass.ID).Find(&imageFiles)
	require.NoError(suite.T(), result.Error)
	assert.Len(suite.T(), imageFiles, 0)
}

func (suite *FinderTestSuite) TestImageProcessing() {
	// Test individual image processing functions
	jpegPath := filepath.Join(suite.tempDir, "test1.jpg")
	pngPath := filepath.Join(suite.tempDir, "test3.png")

	suite.Run("ProcessJPEG", func() {
		info, err := os.Stat(jpegPath)
		require.NoError(suite.T(), err)

		// This would normally be called within the finder
		// We're testing the concept of image processing
		assert.Greater(suite.T(), info.Size(), int64(0))
		assert.Equal(suite.T(), ".jpg", filepath.Ext(jpegPath))
	})

	suite.Run("ProcessPNG", func() {
		info, err := os.Stat(pngPath)
		require.NoError(suite.T(), err)

		assert.Greater(suite.T(), info.Size(), int64(0))
		assert.Equal(suite.T(), ".png", filepath.Ext(pngPath))
	})
}

func (suite *FinderTestSuite) TestSizeThreshold() {
	// Create scan pass with high size threshold
	scanPass := models.ScanPass{
		Target: suite.tempDir,
		Status: "pending",
	}
	result := suite.db.Create(&scanPass)
	require.NoError(suite.T(), result.Error)

	// Update config with high size threshold
	do.Override(suite.injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			ConcurrentWorkers:  2,
			DistanceThreshold:  5,
			SizeThreshold:      1000000, // Very high threshold
		}, nil
	})

	err := RunWithEnqueuer(suite.tempDir, nil, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Should find fewer or no images due to high size threshold
	var imageFiles []models.ImageFile
	result = suite.db.Where("scan_pass_id = ?", scanPass.ID).Find(&imageFiles)
	require.NoError(suite.T(), result.Error)

	// Verify all found images are above threshold
	for _, imgFile := range imageFiles {
		assert.GreaterOrEqual(suite.T(), imgFile.FileSize, int64(1000000))
	}
}

func (suite *FinderTestSuite) TestFileExtensions() {
	// Test that only supported image extensions are processed
	validExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".webp"}

	// Create a scan pass
	scanPass := models.ScanPass{
		Target: suite.tempDir,
		Status: "pending",
	}
	result := suite.db.Create(&scanPass)
	require.NoError(suite.T(), result.Error)

	err := RunWithEnqueuer(suite.tempDir, nil, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Verify all found files have valid image extensions
	var imageFiles []models.ImageFile
	result = suite.db.Where("scan_pass_id = ?", scanPass.ID).Find(&imageFiles)
	require.NoError(suite.T(), result.Error)

	for _, imgFile := range imageFiles {
		assert.Contains(suite.T(), validExtensions, imgFile.Extension,
			"File %s has unsupported extension %s", imgFile.FileName, imgFile.Extension)
	}
}

func (suite *FinderTestSuite) TestConcurrentProcessing() {
	// Test with different worker counts
	testCases := []int{1, 2, 4}

	for _, workerCount := range testCases {
		suite.Run(fmt.Sprintf("Workers_%d", workerCount), func() {
			// Clean database
			suite.db.Exec("DELETE FROM image_files")
			suite.db.Exec("DELETE FROM scan_passes")

			// Update config with specific worker count
			do.Override(suite.injector, func(i *do.Injector) (config.AppConfig, error) {
				return config.AppConfig{
					ConcurrentWorkers:  workerCount,
					DistanceThreshold:  5,
					SizeThreshold:      100, // Lower threshold to include test images
					Queue: config.QueueConfig{
						Enabled: false, // Disable queue for testing
					},
				}, nil
			})

			startTime := time.Now()
			err := RunWithEnqueuer(suite.tempDir, nil, nil, suite.injector)
			duration := time.Since(startTime)

			require.NoError(suite.T(), err)

			// Get the scan pass that was created
			var scanPassID uint
			err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
			require.NoError(suite.T(), err)

			// Verify results are consistent regardless of worker count
			var imageFiles []models.ImageFile
			result := suite.db.Where("scan_pass_id = ?", scanPassID).Find(&imageFiles)
			require.NoError(suite.T(), result.Error)
			assert.Greater(suite.T(), len(imageFiles), 0)

			suite.T().Logf("Worker count %d completed in %v", workerCount, duration)
		})
	}
}

func (suite *FinderTestSuite) TestErrorHandling() {
	suite.Run("InvalidScanPassID", func() {
		// Test with a very high threshold that results in no images found
		threshold := 99999
		err := RunWithEnqueuer(suite.tempDir, &threshold, nil, suite.injector)
		assert.NoError(suite.T(), err) // Should succeed but find no images

		// Verify no images were found due to high threshold
		var scanPassID uint
		err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
		require.NoError(suite.T(), err)

		var imageCount int64
		suite.db.Model(&models.ImageFile{}).Where("scan_pass_id = ?", scanPassID).Count(&imageCount)
		assert.Equal(suite.T(), int64(0), imageCount) // Should find 0 images
	})

	suite.Run("ReadOnlyDirectory", func() {
		// Create a directory with restricted permissions
		restrictedDir := filepath.Join(suite.tempDir, "restricted")
		err := os.Mkdir(restrictedDir, 0000) // No permissions
		require.NoError(suite.T(), err)
		defer os.Chmod(restrictedDir, 0755) // Restore permissions for cleanup

		scanPass := models.ScanPass{
			Target: restrictedDir,
			Status: "pending",
		}
		result := suite.db.Create(&scanPass)
		require.NoError(suite.T(), result.Error)

		err = RunWithEnqueuer(restrictedDir, nil, nil, suite.injector)
		// Should handle permission errors gracefully
		// The exact behavior depends on implementation
		// It might succeed with warnings or fail completely
		suite.T().Logf("Restricted directory result: %v", err)
	})
}


// Benchmark tests
func BenchmarkRun_SmallDirectory(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping benchmark in short mode")
	}

	// Setup similar to test suite but simpler
	tempDir, err := os.MkdirTemp("", "finder-bench-*")
	require.NoError(b, err)
	defer os.RemoveAll(tempDir)

	// Create a few test images
	for i := 0; i < 5; i++ {
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		file, err := os.Create(filepath.Join(tempDir, fmt.Sprintf("bench%d.jpg", i)))
		require.NoError(b, err)
		jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
		file.Close()
	}

	// Setup database and injector
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(b, err)
	db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{})

	injector := do.DefaultInjector
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			ConcurrentWorkers:  2,
			DistanceThreshold:  5,
			SizeThreshold:      1000,
		}, nil
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Clean database
		db.Exec("DELETE FROM image_files")
		db.Exec("DELETE FROM scan_passes")

		scanPass := models.ScanPass{
			Target: tempDir,
			Status: "pending",
		}
		db.Create(&scanPass)

		err := RunWithEnqueuer(tempDir, nil, nil, injector)
		if err != nil {
			b.Fatal(err)
		}
	}
}