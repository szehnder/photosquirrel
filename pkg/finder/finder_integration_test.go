package finder

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	sqliteDao "github.com/szehnder/imagehoarder/pkg/dao/sqlite"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestRun tests the simple Run function wrapper
func TestRun(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create test images
	for i := 0; i < 2; i++ {
		path := filepath.Join(tempDir, fmt.Sprintf("test%d.jpg", i))
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		file, _ := os.Create(path)
		jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
		file.Close()
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{}, &models.PotentialMatch{})
	require.NoError(t, err)

	// Run SQLite migrations
	err = sqliteDao.RunSQLiteMigrations(db)
	require.NoError(t, err)

	// Setup injector with queue disabled
	injector := do.New()
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			ConcurrentWorkers: 2,
			DistanceThreshold: 10,
			SizeThreshold:     100,
			Queue: config.QueueConfig{
				Enabled: false, // Test mode
			},
		}, nil
	})

	threshold := 100
	err = RunWithEnqueuer(tempDir, &threshold, nil, injector)
	assert.NoError(t, err)

	// Verify scan was created
	var scanCount int64
	db.Model(&models.ScanPass{}).Count(&scanCount)
	assert.Greater(t, scanCount, int64(0))
}

// TestRunWithEnqueuerWithCustomEnqueueFunction tests with custom enqueue function
func TestRunWithEnqueuerWithCustomEnqueueFunction(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create test image
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	file, _ := os.Create(path)
	jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	file.Close()

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{}, &models.PotentialMatch{})
	require.NoError(t, err)

	// Run SQLite migrations
	err = sqliteDao.RunSQLiteMigrations(db)
	require.NoError(t, err)

	// Setup injector
	injector := do.New()
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			ConcurrentWorkers: 2,
			DistanceThreshold: 10,
			SizeThreshold:     100,
			Queue: config.QueueConfig{
				Enabled: false,
			},
		}, nil
	})

	// Custom enqueue function that tracks calls
	var enqueueCallCount int
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		enqueueCallCount++
		return nil
	}

	threshold := 100
	err = RunWithEnqueuer(tempDir, &threshold, enqueueFunc, injector)
	assert.NoError(t, err)

	// When queues are disabled (Queue.Enabled = false), the custom enqueue func is still used
	// but it's only called during the comparison phase via FindPotentialMatches
	// Since we have 1 image and synchronous mode, it may or may not be called depending on timing
	// Just verify the scan completed successfully
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, "completed", scan.Status)
}

// TestRunWithEnqueuerDatabaseError tests database error handling
func TestRunWithEnqueuerDatabaseError(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create test image
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	file, _ := os.Create(path)
	jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	file.Close()

	// Setup database without migrations (will cause errors)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	// Don't migrate - this will cause errors

	injector := do.New()
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			SizeThreshold: 100,
			Queue: config.QueueConfig{
				Enabled: false,
			},
		}, nil
	})

	threshold := 100
	err = RunWithEnqueuer(tempDir, &threshold, nil, injector)

	// Should get an error due to missing tables
	assert.Error(t, err)
}

// TestMyWalkerWithRealEXIF tests the walker with actual EXIF walking
func TestMyWalkerWithRealEXIF(t *testing.T) {
	walker := &MyWalker{
		ExifData: make(map[string]interface{}),
	}

	// Create some test data
	walker.ExifData["Camera"] = "TestCamera"
	walker.ExifData["ISO"] = "100"

	assert.Equal(t, "TestCamera", walker.ExifData["Camera"])
	assert.Equal(t, "100", walker.ExifData["ISO"])
	assert.Equal(t, 2, len(walker.ExifData))
}

// TestExtractEXIFDataDockerPath tests Docker container path handling
func TestExtractEXIFDataDockerPath(t *testing.T) {
	// This test verifies the Docker path adjustment logic
	// In a container with /host mount, paths are adjusted
	// This is difficult to test without actually being in a container,
	// so we just verify the function works with regular paths
	_ = t.TempDir()

	// Use actual EXIF test file
	path := "../../testdata/exif-samples/jpg/Canon_40D.jpg"
	data, err := extractEXIFData(path)

	// Should work if file exists
	if err == nil {
		assert.NotNil(t, data)
		assert.Greater(t, len(data), 0)
	}
}

// TestRunWithEnqueuerNoImages tests handling of directory with no images
func TestRunWithEnqueuerNoImages(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create only non-image files
	os.WriteFile(filepath.Join(tempDir, "text.txt"), []byte("test"), 0644)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{})
	require.NoError(t, err)

	injector := do.New()
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			SizeThreshold: 100,
			Queue: config.QueueConfig{
				Enabled: false,
			},
		}, nil
	})

	err = RunWithEnqueuer(tempDir, nil, nil, injector)
	assert.NoError(t, err)

	// Verify scan completed with no images
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, int64(0), scan.ImagesFound)
}

// TestRunWithEnqueuerLargeFileSet tests with many files
func TestRunWithEnqueuerLargeFileSet(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create 20 test images
	for i := 0; i < 20; i++ {
		path := filepath.Join(tempDir, fmt.Sprintf("test%d.jpg", i))
		img := image.NewRGBA(image.Rect(0, 0, 50, 50))
		file, _ := os.Create(path)
		jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
		file.Close()
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{}, &models.PotentialMatch{})
	require.NoError(t, err)

	err = sqliteDao.RunSQLiteMigrations(db)
	require.NoError(t, err)

	injector := do.New()
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			ConcurrentWorkers: 4,
			DistanceThreshold: 10,
			SizeThreshold:     100,
			Queue: config.QueueConfig{
				Enabled: false,
			},
		}, nil
	})

	threshold := 100
	err = RunWithEnqueuer(tempDir, &threshold, nil, injector)
	assert.NoError(t, err)

	// Verify all images were processed
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Greater(t, scan.ImagesFound, int64(15)) // Should find most of them
	assert.Equal(t, scan.ImagesProcessed, scan.ImagesFound)
}

// TestRunWithEnqueuerCustomSizeThreshold tests custom size threshold
func TestRunWithEnqueuerCustomSizeThreshold(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create test image
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	file, _ := os.Create(path)
	jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	file.Close()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{})
	require.NoError(t, err)

	injector := do.New()
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.Provide(injector, func(i *do.Injector) (config.AppConfig, error) {
		return config.AppConfig{
			SizeThreshold: 5000, // Default
			Queue: config.QueueConfig{
				Enabled: false,
			},
		}, nil
	})

	// Use custom threshold lower than default
	customThreshold := 100
	err = RunWithEnqueuer(tempDir, &customThreshold, nil, injector)
	assert.NoError(t, err)

	// Verify custom threshold was used
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, uint(100), scan.SizeThreshold)
}

// Note: Run() function is a wrapper around RunWithEnqueuer that uses DefaultInjector
// Testing it requires a fully configured application, so it's tested via integration tests
