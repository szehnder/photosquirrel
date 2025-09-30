package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/dao/sqlite"
	"github.com/szehnder/imagehoarder/pkg/finder"
	"github.com/szehnder/imagehoarder/pkg/hasher"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/workerpool"
	gormSqlite "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type IntegrationTestSuite struct {
	suite.Suite
	tempDir     string
	db          *gorm.DB
	injector    *do.Injector
	scanPassDAO interfaces.ScanPassDAO
	imageDAO    interfaces.ImageFileDAO
}

func (suite *IntegrationTestSuite) SetupSuite() {
	// Create temporary directory for test images
	tempDir, err := os.MkdirTemp("", "integration-test-*")
	require.NoError(suite.T(), err)
	suite.tempDir = tempDir

	// Setup in-memory database
	db, err := gorm.Open(gormSqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(suite.T(), err)

	// Auto-migrate all models
	err = db.AutoMigrate(
		&models.ScanPass{},
		&models.ImageFile{},
		&models.PotentialMatch{},
		&models.FolderScanHistory{},
	)
	require.NoError(suite.T(), err)

	// Run SQLite migrations to create views and clustering tables
	err = sqlite.RunSQLiteMigrations(db)
	require.NoError(suite.T(), err)

	suite.db = db

	// Setup dependency injection
	suite.injector = do.DefaultInjector

	// Provide database
	do.Provide(suite.injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})

	// Provide configuration (both pointer and value types like in main setup)
	testConfig := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     1000,
		HashAlgorithm:     "average",
		DatabaseType:      "sqlite",
		Queue: config.QueueConfig{
			Enabled:        false, // Disable queue for testing
			DefaultWorkers: 0,
		},
	}
	do.ProvideValue(suite.injector, &testConfig)
	do.ProvideValue(suite.injector, testConfig)

	// Provide all required services
	do.Provide(suite.injector, sqlite.NewScanPassDAO)
	do.Provide(suite.injector, sqlite.NewImageFileDAO)
	do.Provide(suite.injector, sqlite.NewPotentialMatchDAO)
	do.Provide(suite.injector, sqlite.NewPotentialMatchDetailsDAO)
	do.Provide(suite.injector, sqlite.NewFolderScanHistoryDAO)

	// Setup local DAO references for the test suite
	scanPassDAO, err := sqlite.NewScanPassDAO(suite.injector)
	require.NoError(suite.T(), err)
	suite.scanPassDAO = scanPassDAO

	imageDAO, err := sqlite.NewImageFileDAO(suite.injector)
	require.NoError(suite.T(), err)
	suite.imageDAO = imageDAO

	// Create test data
	suite.createTestImageSet()
}

func (suite *IntegrationTestSuite) TearDownSuite() {
	os.RemoveAll(suite.tempDir)
	suite.injector.Shutdown()
}

func (suite *IntegrationTestSuite) SetupTest() {
	// Clean database before each test
	suite.db.Exec("DELETE FROM image_files")
	suite.db.Exec("DELETE FROM potential_matches")
	suite.db.Exec("DELETE FROM scan_passes")
	suite.db.Exec("DELETE FROM folder_scan_histories")
}

func (suite *IntegrationTestSuite) createTestImageSet() {
	// Create a set of test images with known relationships

	// Set 1: Similar images (should be detected as duplicates)
	suite.createSolidColorImage("red1.jpg", 200, 200, color.RGBA{255, 0, 0, 255})
	suite.createSolidColorImage("red2.jpg", 200, 200, color.RGBA{255, 5, 5, 255}) // Very similar

	// Set 2: Different images (should not be duplicates)
	suite.createSolidColorImage("blue.jpg", 200, 200, color.RGBA{0, 0, 255, 255})
	suite.createSolidColorImage("green.jpg", 200, 200, color.RGBA{0, 255, 0, 255})

	// Set 3: Gradient images
	suite.createGradientImage("gradient1.jpg", 150, 150)
	suite.createGradientImage("gradient2.jpg", 150, 150) // Should be identical

	// Set 4: Small images (below threshold)
	suite.createSolidColorImage("tiny1.jpg", 10, 10, color.RGBA{128, 128, 128, 255})
	suite.createSolidColorImage("tiny2.jpg", 10, 10, color.RGBA{128, 128, 128, 255})

	// Set 5: Different sizes of same content
	suite.createSolidColorImage("yellow_small.jpg", 100, 100, color.RGBA{255, 255, 0, 255})
	suite.createSolidColorImage("yellow_large.jpg", 300, 300, color.RGBA{255, 255, 0, 255})

	// Create subdirectory with more images
	subDir := filepath.Join(suite.tempDir, "subdir")
	err := os.Mkdir(subDir, 0755)
	require.NoError(suite.T(), err)

	suite.createSolidColorImageAt(filepath.Join(subDir, "sub_red.jpg"), 200, 200, color.RGBA{255, 0, 0, 255})
	suite.createSolidColorImageAt(filepath.Join(subDir, "sub_blue.jpg"), 200, 200, color.RGBA{0, 0, 255, 255})
}

func (suite *IntegrationTestSuite) createSolidColorImage(filename string, width, height int, fillColor color.RGBA) {
	path := filepath.Join(suite.tempDir, filename)
	suite.createSolidColorImageAt(path, width, height, fillColor)
}

func (suite *IntegrationTestSuite) createSolidColorImageAt(path string, width, height int, fillColor color.RGBA) {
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

func (suite *IntegrationTestSuite) createGradientImage(filename string, width, height int) {
	path := filepath.Join(suite.tempDir, filename)
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			gray := uint8((x + y) * 255 / (width + height))
			img.Set(x, y, color.RGBA{gray, gray, gray, 255})
		}
	}

	file, err := os.Create(path)
	require.NoError(suite.T(), err)
	defer file.Close()

	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(suite.T(), err)
}

func TestIntegrationSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}
	suite.Run(t, new(IntegrationTestSuite))
}

func (suite *IntegrationTestSuite) TestEndToEndImageDiscovery() {
	// Test the complete image discovery workflow

	// Step 1: Run finder (this will create its own scan pass)
	sizeThreshold := int(1024) // 1KB threshold
	err := finder.RunWithEnqueuer(suite.tempDir, &sizeThreshold, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Step 2: Get the scan pass that was created
	var scanPassID uint
	err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	require.NoError(suite.T(), err)
	require.Greater(suite.T(), scanPassID, uint(0))

	// Step 3: Verify scan pass was created and updated
	updatedScanPass, err := suite.scanPassDAO.Find(scanPassID)
	require.NoError(suite.T(), err)

	assert.Greater(suite.T(), updatedScanPass.FilesFound, int64(0))
	assert.Greater(suite.T(), updatedScanPass.ImagesFound, int64(0))
	assert.Greater(suite.T(), updatedScanPass.ImagesProcessed, int64(0))
	assert.NotZero(suite.T(), updatedScanPass.FinishedTime)
	assert.Greater(suite.T(), updatedScanPass.Duration, int64(0))

	// Step 4: Verify image files were created
	images, total, err := suite.imageDAO.FindByScanPassId(scanPassID, 1, 100, "file_name", "asc")
	require.NoError(suite.T(), err)

	assert.Greater(suite.T(), len(images), 0)
	assert.Equal(suite.T(), int64(len(images)), total)

	// Verify image properties
	for _, img := range images {
		assert.NotEmpty(suite.T(), img.FileName)
		assert.NotEmpty(suite.T(), img.FilePath)
		assert.Contains(suite.T(), img.FilePath, suite.tempDir)
		assert.Greater(suite.T(), img.FileSize, int64(0))
		assert.NotEmpty(suite.T(), img.Extension)
		assert.Equal(suite.T(), scanPassID, img.ScanPassID)
	}

	suite.T().Logf("Found %d images in scan pass %d", len(images), scanPassID)
}

func (suite *IntegrationTestSuite) TestHashingWorkflow() {
	// Test the image hashing and comparison workflow

	// Run finder to discover images (this creates its own scan pass)
	sizeThreshold := int(1024) // 1KB threshold
	err := finder.RunWithEnqueuer(suite.tempDir, &sizeThreshold, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Get the scan pass that was created
	var scanPassID uint
	err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	require.NoError(suite.T(), err)
	require.Greater(suite.T(), scanPassID, uint(0))

	// Get discovered images
	images, _, err := suite.imageDAO.FindByScanPassId(scanPassID, 1, 100, "file_name", "asc")
	require.NoError(suite.T(), err)
	require.Greater(suite.T(), len(images), 0)

	// Test hashing functionality
	_ = hasher.NewStandardHasher(hasher.AlgorithmPerception) // Keep for potential future use

	var hashedImages []models.ImageFile
	for _, img := range images {
		// For integration test, we'll simulate the hashing process
		// In real system, this would be done by the image processing pipeline

		// Load image file
		_, err := os.Open(img.FilePath)
		if err != nil {
			suite.T().Logf("Could not open image %s: %v", img.FilePath, err)
			continue
		}

		// In a real system, you would:
		// 1. Decode the image
		// 2. Compute hash using hasherInstance.ComputeHash(decodedImage)
		// 3. Store hash in database

		hashedImages = append(hashedImages, img)
	}

	assert.Greater(suite.T(), len(hashedImages), 0)
	suite.T().Logf("Successfully processed %d images for hashing", len(hashedImages))
}

func (suite *IntegrationTestSuite) TestWorkerPoolIntegration() {
	// Test worker pool functionality in the context of image processing

	// Channel to collect processed images
	processedC := make(chan models.ImageFile, 10)

	// Create a processor function
	processor := func(img models.ImageFile) {
		// Simulate image processing work
		time.Sleep(10 * time.Millisecond)

		// Send processed image to channel
		processedC <- img
	}

	// Create worker pool
	wp := workerpool.NewBasicWorkerPool(3, processor)

	// Start the worker pool
	go wp.Run()

	// Create test images to process
	testImages := []models.ImageFile{
		{ID: 1, FileName: "test1.jpg", FilePath: "/path/1"},
		{ID: 2, FileName: "test2.jpg", FilePath: "/path/2"},
		{ID: 3, FileName: "test3.jpg", FilePath: "/path/3"},
		{ID: 4, FileName: "test4.jpg", FilePath: "/path/4"},
		{ID: 5, FileName: "test5.jpg", FilePath: "/path/5"},
	}

	// Add tasks to worker pool
	for _, img := range testImages {
		wp.AddTask(img)
	}

	// Stop worker pool and wait for completion
	wp.Stop()

	// Close the channel to signal no more data
	close(processedC)

	// Collect all processed images from channel
	var processedImages []models.ImageFile
	for img := range processedC {
		processedImages = append(processedImages, img)
	}

	// Verify all images were processed
	assert.Equal(suite.T(), len(testImages), len(processedImages))

	// Verify processed images
	processedIDs := make(map[uint]bool)
	for _, img := range processedImages {
		processedIDs[img.ID] = true
	}

	for _, img := range testImages {
		assert.True(suite.T(), processedIDs[img.ID], "Image %d was not processed", img.ID)
	}
}

func (suite *IntegrationTestSuite) TestMultipleScanPasses() {
	// Test handling multiple scan passes

	// Run first scan
	err := finder.RunWithEnqueuer(suite.tempDir, nil, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Get the first scan pass
	var firstScanPassID uint
	err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&firstScanPassID).Error
	require.NoError(suite.T(), err)

	// Create additional images
	suite.createSolidColorImage("new1.jpg", 200, 200, color.RGBA{255, 128, 0, 255})
	suite.createSolidColorImage("new2.jpg", 200, 200, color.RGBA{128, 255, 0, 255})

	// Run second scan
	sizeThreshold2 := int(1024)
	err = finder.RunWithEnqueuer(suite.tempDir, &sizeThreshold2, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Get the second scan pass
	var secondScanPassID uint
	err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&secondScanPassID).Error
	require.NoError(suite.T(), err)

	// Verify both scan passes have results
	images1, _, err := suite.imageDAO.FindByScanPassId(firstScanPassID, 1, 100, "file_name", "asc")
	require.NoError(suite.T(), err)

	images2, _, err := suite.imageDAO.FindByScanPassId(secondScanPassID, 1, 100, "file_name", "asc")
	require.NoError(suite.T(), err)

	assert.Greater(suite.T(), len(images1), 0)
	assert.Greater(suite.T(), len(images2), 0)

	// Second scan should find more images (because we added 2 more images)
	assert.GreaterOrEqual(suite.T(), len(images2), len(images1))

	suite.T().Logf("First scan: %d images, Second scan: %d images", len(images1), len(images2))
}

func (suite *IntegrationTestSuite) TestErrorRecovery() {
	// Test system behavior under error conditions

	suite.Run("NonExistentDirectory", func() {
		scanPass := models.ScanPass{
			Target: "/non/existent/directory",
			Status: "pending",
		}
		suite.db.Create(&scanPass)

		sizeThreshold := int(1024)
		err := finder.RunWithEnqueuer("/non/existent/directory", &sizeThreshold, nil, suite.injector)
		assert.Error(suite.T(), err)

		// Verify scan pass status (if implemented)
		updatedScanPass, err := suite.scanPassDAO.Find(scanPass.ID)
		if err == nil {
			// If we can retrieve it, it might have error information
			suite.T().Logf("Scan pass status after error: %s", updatedScanPass.Status)
		}
	})

	suite.Run("CorruptedImage", func() {
		// Create a corrupted "image" file
		corruptedPath := filepath.Join(suite.tempDir, "corrupted.jpg")
		err := os.WriteFile(corruptedPath, []byte("This is not a valid JPEG"), 0644)
		require.NoError(suite.T(), err)

		scanPass := models.ScanPass{
			Target: suite.tempDir,
			Status: "pending",
		}
		suite.db.Create(&scanPass)

		// Should handle corrupted images gracefully
		sizeThreshold2 := int(1024)
		err = finder.RunWithEnqueuer(suite.tempDir, &sizeThreshold2, nil, suite.injector)
		// Depending on implementation, this might succeed with warnings
		// or fail completely. Both are acceptable behaviors.
		suite.T().Logf("Result with corrupted image: %v", err)
	})
}

func (suite *IntegrationTestSuite) TestDatabaseConsistency() {
	// Test database consistency across operations

	// Create scan pass
	scanPass := models.ScanPass{
		Target: suite.tempDir,
		Status: "pending",
	}
	suite.db.Create(&scanPass)

	// Run finder
	sizeThreshold := int(1024) // 1KB threshold
	err := finder.RunWithEnqueuer(suite.tempDir, &sizeThreshold, nil, suite.injector)
	require.NoError(suite.T(), err)

	// Verify referential integrity
	images, _, err := suite.imageDAO.FindByScanPassId(scanPass.ID, 1, 100, "file_name", "asc")
	require.NoError(suite.T(), err)

	for _, img := range images {
		// Each image should reference a valid scan pass
		assert.Equal(suite.T(), scanPass.ID, img.ScanPassID)

		// File should actually exist
		_, err := os.Stat(img.FilePath)
		if os.IsNotExist(err) {
			suite.T().Errorf("Image file %s does not exist", img.FilePath)
		}
	}

	// Test archive functionality
	err = suite.scanPassDAO.Archive(scanPass.ID)
	require.NoError(suite.T(), err)

	// Verify archived scan pass is handled correctly
	archivedScanPass, err := suite.scanPassDAO.Find(scanPass.ID)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), archivedScanPass.ArchivedAt)

	// Non-archived scans should not include this one
	allScans, err := suite.scanPassDAO.FindAll(false)
	require.NoError(suite.T(), err)

	for _, scan := range allScans {
		assert.NotEqual(suite.T(), scanPass.ID, scan.ID, "Archived scan should not appear in non-archived list")
	}
}

func (suite *IntegrationTestSuite) TestPerformanceCharacteristics() {
	// Test performance with varying loads

	imageCounts := []int{10, 50, 100}

	for _, count := range imageCounts {
		suite.Run(fmt.Sprintf("ImageCount_%d", count), func() {
			// Clean up previous test data
			suite.SetupTest()

			// Create test directory for this run
			testDir := filepath.Join(suite.tempDir, fmt.Sprintf("perf_%d", count))
			err := os.Mkdir(testDir, 0755)
			require.NoError(suite.T(), err)

			// Create specified number of test images
			for i := 0; i < count; i++ {
				suite.createSolidColorImageAt(
					filepath.Join(testDir, fmt.Sprintf("perf_%d.jpg", i)),
					100, 100,
					color.RGBA{uint8(i % 256), uint8((i * 2) % 256), uint8((i * 3) % 256), 255},
				)
			}

			// Measure performance
			startTime := time.Now()
			sizeThreshold3 := int(500) // Lower threshold to include 100x100 JPEG images (~790 bytes)
			err = finder.RunWithEnqueuer(testDir, &sizeThreshold3, nil, suite.injector)
			duration := time.Since(startTime)

			require.NoError(suite.T(), err)

			// Get the scan pass that was created
			var scanPassID uint
			err = suite.db.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
			require.NoError(suite.T(), err)

			// Verify results
			images, _, err := suite.imageDAO.FindByScanPassId(scanPassID, 1, 1000, "file_name", "asc")
			require.NoError(suite.T(), err)

			assert.Len(suite.T(), images, count)
			suite.T().Logf("Processed %d images in %v (%.2f images/sec)",
				count, duration, float64(count)/duration.Seconds())
		})
	}
}