package finder

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/do"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestRunWithQueuedProcessing tests queued processing in test mode
func TestRunWithQueuedProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create test images
	for i := 0; i < 3; i++ {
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
				Enabled: false, // Test mode - synchronous processing
			},
		}, nil
	})

	// Mock queue functions (won't be called in test mode)
	queueFuncs := QueuedProcessingFunctions{
		EnqueueHashProcessing: func(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error {
			return fmt.Errorf("queue manager not initialized")
		},
		EnqueueExifProcessing: func(imageFileID uint, filePath string, fileSize int64) error {
			return fmt.Errorf("queue manager not initialized")
		},
		EnqueueComparisonProcessing: func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
			return fmt.Errorf("queue manager not initialized")
		},
	}

	threshold := 100
	err = RunWithQueuedProcessing(tempDir, &threshold, queueFuncs, injector)
	assert.NoError(t, err)

	// Verify scan was created and completed
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, "completed", scan.Status)
	assert.Greater(t, scan.ImagesFound, int64(0))

	// Verify images were processed
	var images []models.ImageFile
	err = db.Where("scan_pass_id = ?", scan.ID).Find(&images).Error
	require.NoError(t, err)
	assert.Greater(t, len(images), 0)
}

// TestRunWithQueuedProcessingForScan tests resuming an existing scan
func TestRunWithQueuedProcessingForScan(t *testing.T) {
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
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{})
	require.NoError(t, err)

	// Create existing scan pass
	scan := models.ScanPass{
		Target: tempDir,
		Status: "active",
	}
	err = db.Create(&scan).Error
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

	queueFuncs := QueuedProcessingFunctions{
		EnqueueHashProcessing: func(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error {
			return fmt.Errorf("queue manager not initialized")
		},
		EnqueueExifProcessing: func(imageFileID uint, filePath string, fileSize int64) error {
			return fmt.Errorf("queue manager not initialized")
		},
	}

	threshold := 100
	err = RunWithQueuedProcessingForScan(scan.ID, tempDir, &threshold, queueFuncs, injector)
	assert.NoError(t, err)

	// Verify scan was updated
	var updated models.ScanPass
	err = db.First(&updated, scan.ID).Error
	require.NoError(t, err)
	assert.Equal(t, "completed", updated.Status)
}

// TestRunWithQueuedProcessingNonExistentDirectory tests error handling
func TestRunWithQueuedProcessingNonExistentDirectory(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{})
	require.NoError(t, err)

	// Create scan for nonexistent directory
	scan := models.ScanPass{
		Target: "/nonexistent/directory",
		Status: "active",
	}
	err = db.Create(&scan).Error
	require.NoError(t, err)

	// Setup injector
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

	queueFuncs := QueuedProcessingFunctions{}
	threshold := 100

	err = RunWithQueuedProcessingForScan(scan.ID, "/nonexistent/directory", &threshold, queueFuncs, injector)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "does not exist")
}

// TestProcessScanSynchronously tests synchronous scan processing
func TestProcessScanSynchronously(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Create test images with different content
	for i := 0; i < 3; i++ {
		path := filepath.Join(tempDir, fmt.Sprintf("test%d.jpg", i))
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		// Different colors for different hashes
		c := color.RGBA{uint8(i * 50), uint8(i * 50), uint8(i * 50), 255}
		for y := 0; y < 100; y++ {
			for x := 0; x < 100; x++ {
				img.Set(x, y, c)
			}
		}
		file, _ := os.Create(path)
		jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
		file.Close()
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.PotentialMatch{})
	require.NoError(t, err)

	conf := config.AppConfig{
		DistanceThreshold: 100,
		SizeThreshold:     100,
	}

	// Create image records
	var images []models.ImageFile
	filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && filepath.Ext(path) == ".jpg" {
			images = append(images, models.ImageFile{
				FileName:   info.Name(),
				FilePath:   path,
				FileSize:   info.Size(),
				Extension:  ".jpg",
				ScanPassID: 1,
			})
		}
		return nil
	})

	for i := range images {
		db.Create(&images[i])
	}

	// Reload to get IDs
	db.Where("scan_pass_id = ?", 1).Find(&images)

	err = processScanSynchronously(images, db, conf)
	assert.NoError(t, err)

	// Verify images have hashes
	var updated []models.ImageFile
	db.Where("scan_pass_id = ?", 1).Find(&updated)
	for _, img := range updated {
		assert.False(t, img.ImageHash.IsZero(), "Image %s should have a hash", img.FileName)
	}
}

// TestFindDuplicatesSynchronously tests duplicate detection
func TestFindDuplicatesSynchronously(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.PotentialMatch{})
	require.NoError(t, err)

	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	tests := []struct {
		name          string
		images        []models.ImageFile
		expectMatches bool
	}{
		{
			name: "Two similar images",
			images: []models.ImageFile{
				{
					ID:         1,
					ImageHash:  decimal.New(1000, 0),
					ScanPassID: 1,
				},
				{
					ID:         2,
					ImageHash:  decimal.New(1005, 0), // Distance of 5, within threshold
					ScanPassID: 1,
				},
			},
			expectMatches: true,
		},
		{
			name: "Two different images",
			images: []models.ImageFile{
				{
					ID:         3,
					ImageHash:  decimal.New(1000, 0),
					ScanPassID: 1,
				},
				{
					ID:         4,
					ImageHash:  decimal.New(2000, 0), // Distance of 1000, beyond threshold
					ScanPassID: 1,
				},
			},
			expectMatches: false,
		},
		{
			name: "Single image",
			images: []models.ImageFile{
				{
					ID:         5,
					ImageHash:  decimal.New(1000, 0),
					ScanPassID: 1,
				},
			},
			expectMatches: false,
		},
		{
			name:          "No images",
			images:        []models.ImageFile{},
			expectMatches: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up
			db.Exec("DELETE FROM potential_matches")

			err := findDuplicatesSynchronously(tt.images, db, conf)
			assert.NoError(t, err)

			var matchCount int64
			db.Model(&models.PotentialMatch{}).Count(&matchCount)

			if tt.expectMatches {
				assert.Greater(t, matchCount, int64(0))
			} else {
				assert.Equal(t, int64(0), matchCount)
			}
		})
	}
}

// TestFindDuplicatesSynchronouslyWithZeroHash tests handling of zero hashes
func TestFindDuplicatesSynchronouslyWithZeroHash(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.PotentialMatch{})
	require.NoError(t, err)

	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	// Images with zero hash should be skipped
	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.Zero,
			ScanPassID: 1,
		},
		{
			ID:         2,
			ImageHash:  decimal.New(1000, 0),
			ScanPassID: 1,
		},
	}

	err = findDuplicatesSynchronously(images, db, conf)
	assert.NoError(t, err)

	// Should find no matches since one hash is zero
	var matchCount int64
	db.Model(&models.PotentialMatch{}).Count(&matchCount)
	assert.Equal(t, int64(0), matchCount)
}

// TestQueuedProcessingFunctionsStruct tests the struct
func TestQueuedProcessingFunctionsStruct(t *testing.T) {
	qf := QueuedProcessingFunctions{
		EnqueueHashProcessing: func(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error {
			return nil
		},
		EnqueueExifProcessing: func(imageFileID uint, filePath string, fileSize int64) error {
			return nil
		},
		EnqueueComparisonProcessing: func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
			return nil
		},
	}

	assert.NotNil(t, qf.EnqueueHashProcessing)
	assert.NotNil(t, qf.EnqueueExifProcessing)
	assert.NotNil(t, qf.EnqueueComparisonProcessing)

	// Test calling the functions
	err := qf.EnqueueHashProcessing(1, "/path", 1000, 1)
	assert.NoError(t, err)

	err = qf.EnqueueExifProcessing(1, "/path", 1000)
	assert.NoError(t, err)

	err = qf.EnqueueComparisonProcessing(1, 1, "123", 1)
	assert.NoError(t, err)
}

// TestRunWithQueuedProcessingEmptyDirectory tests empty directory handling
func TestRunWithQueuedProcessingEmptyDirectory(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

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

	queueFuncs := QueuedProcessingFunctions{
		EnqueueHashProcessing: func(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error {
			return fmt.Errorf("queue manager not initialized")
		},
	}

	err = RunWithQueuedProcessing(tempDir, nil, queueFuncs, injector)
	assert.NoError(t, err)

	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, "completed", scan.Status)
	assert.Equal(t, int64(0), scan.ImagesFound)
}

// TestRunWithQueuedProcessingNilSizeThreshold tests nil size threshold handling
func TestRunWithQueuedProcessingNilSizeThreshold(t *testing.T) {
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
			SizeThreshold: 1000, // Default from config
			Queue: config.QueueConfig{
				Enabled: false,
			},
		}, nil
	})

	queueFuncs := QueuedProcessingFunctions{
		EnqueueHashProcessing: func(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error {
			return fmt.Errorf("queue manager not initialized")
		},
	}

	// Pass nil size threshold - should use config default
	err = RunWithQueuedProcessing(tempDir, nil, queueFuncs, injector)
	assert.NoError(t, err)

	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, uint(1000), scan.SizeThreshold) // Should use config default
}
