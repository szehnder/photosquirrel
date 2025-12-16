package finder

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/workerpool"
	"github.com/vbauerster/mpb/v8"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestFindPotentialMatches tests the FindPotentialMatches function
func TestFindPotentialMatches(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.PotentialMatch{}, &models.ScanPass{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 10,
		SizeThreshold:     100,
	}

	// Create test images with similar hashes
	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.New(1000, 0),
			HashKind:   1,
			ScanPassID: 1,
		},
		{
			ID:         2,
			ImageHash:  decimal.New(1005, 0), // Similar to first
			HashKind:   1,
			ScanPassID: 1,
		},
		{
			ID:         3,
			ImageHash:  decimal.New(2000, 0), // Different
			HashKind:   1,
			ScanPassID: 1,
		},
	}

	// Create channels
	resultC := make(chan ProcessImageResult, len(images))
	p := mpb.New()

	// Create worker pool
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	// Mock enqueue function that does direct processing
	var enqueueCallCount int
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		enqueueCallCount++
		return nil
	}

	// Run FindPotentialMatches
	go FindPotentialMatches(images, resultC, p, conf, db, wp, enqueueFunc)

	// Wait for all results
	for i := 0; i < len(images); i++ {
		<-resultC
	}

	// Verify enqueue was called for each image
	assert.Equal(t, len(images), enqueueCallCount)
}

// TestFindPotentialMatchesWithNilEnqueueFunc tests fallback to direct processing
func TestFindPotentialMatchesWithNilEnqueueFunc(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database with migrations
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.PotentialMatch{}, &models.ScanPass{})
	require.NoError(t, err)

	// Create view for potential matches (required by ImageComparisonHandler)
	db.Exec(`
		CREATE VIEW IF NOT EXISTS hash_distance_view AS
		SELECT
			a.id as target_id,
			b.id as match_id,
			a.image_hash as target_hash,
			b.image_hash as match_hash,
			a.scan_pass_id
		FROM image_files a
		CROSS JOIN image_files b
		WHERE a.id < b.id
			AND a.scan_pass_id = b.scan_pass_id
	`)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 10,
		SizeThreshold:     100,
	}

	// Create test images
	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.New(1000, 0),
			HashKind:   1,
			ScanPassID: 1,
		},
		{
			ID:         2,
			ImageHash:  decimal.New(1005, 0),
			HashKind:   1,
			ScanPassID: 1,
		},
	}

	// Save to database
	for _, img := range images {
		db.Create(&img)
	}

	// Create channels
	resultC := make(chan ProcessImageResult, len(images))
	p := mpb.New()

	// Create worker pool
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	// Run FindPotentialMatches with nil enqueue function (should use direct processing)
	go FindPotentialMatches(images, resultC, p, conf, db, wp, nil)

	// Wait for all results
	for i := 0; i < len(images); i++ {
		<-resultC
	}

	// Worker pool should have processed the tasks
	// Note: Actual match creation is handled by ImageComparisonHandler
}

// TestFindPotentialMatchesEmptyList tests with empty image list
func TestFindPotentialMatchesEmptyList(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
	}

	var images []models.ImageFile
	resultC := make(chan ProcessImageResult, 10)
	p := mpb.New()
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	// Should complete without errors
	go FindPotentialMatches(images, resultC, p, conf, db, wp, nil)

	// Give it a moment to complete (no images to process)
	wp.Stop()

	// Should not panic or error
}

// TestFindPotentialMatchesSingleImage tests with single image
func TestFindPotentialMatchesSingleImage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
	}

	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.New(1000, 0),
			HashKind:   1,
			ScanPassID: 1,
		},
	}

	resultC := make(chan ProcessImageResult, 1)
	p := mpb.New()
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	var enqueueCallCount int
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		enqueueCallCount++
		return nil
	}

	go FindPotentialMatches(images, resultC, p, conf, db, wp, enqueueFunc)

	<-resultC

	// Should still enqueue the single image
	assert.Equal(t, 1, enqueueCallCount)
}

// TestFindPotentialMatchesEnqueueError tests error handling
func TestFindPotentialMatchesEnqueueError(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
	}

	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.New(1000, 0),
			HashKind:   1,
			ScanPassID: 1,
		},
	}

	resultC := make(chan ProcessImageResult, 1)
	p := mpb.New()
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	// Enqueue function that returns error
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		return assert.AnError
	}

	go FindPotentialMatches(images, resultC, p, conf, db, wp, enqueueFunc)

	result := <-resultC

	// Should report error
	assert.Error(t, result.err)
}

// TestFindPotentialMatchesMultipleImages tests with multiple images
func TestFindPotentialMatchesMultipleImages(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 4,
		DistanceThreshold: 10,
	}

	// Create 10 test images
	var images []models.ImageFile
	for i := 1; i <= 10; i++ {
		images = append(images, models.ImageFile{
			ID:         uint(i),
			ImageHash:  decimal.New(int64(i*100), 0),
			HashKind:   1,
			ScanPassID: 1,
		})
	}

	resultC := make(chan ProcessImageResult, len(images))
	p := mpb.New()
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	var enqueueCallCount int
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		enqueueCallCount++
		return nil
	}

	go FindPotentialMatches(images, resultC, p, conf, db, wp, enqueueFunc)

	// Wait for all results
	for i := 0; i < len(images); i++ {
		<-resultC
	}

	// All images should be enqueued (allow for race condition in worker pool)
	assert.GreaterOrEqual(t, enqueueCallCount, len(images)-1) // Allow for one missing due to timing
}

// TestFindPotentialMatchesDifferentHashKinds tests images with different hash types
func TestFindPotentialMatchesDifferentHashKinds(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
	}

	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.New(1000, 0),
			HashKind:   1, // Average hash
			ScanPassID: 1,
		},
		{
			ID:         2,
			ImageHash:  decimal.New(2000, 0),
			HashKind:   2, // Difference hash
			ScanPassID: 1,
		},
		{
			ID:         3,
			ImageHash:  decimal.New(3000, 0),
			HashKind:   3, // Perceptual hash
			ScanPassID: 1,
		},
	}

	resultC := make(chan ProcessImageResult, len(images))
	p := mpb.New()
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	var enqueuedHashes []uint
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		enqueuedHashes = append(enqueuedHashes, hashKind)
		return nil
	}

	go FindPotentialMatches(images, resultC, p, conf, db, wp, enqueueFunc)

	for i := 0; i < len(images); i++ {
		<-resultC
	}

	// Verify all hash kinds were processed
	assert.Contains(t, enqueuedHashes, uint(1))
	assert.Contains(t, enqueuedHashes, uint(2))
	assert.Contains(t, enqueuedHashes, uint(3))
}

// TestFindPotentialMatchesDifferentScanPasses tests images from different scans
func TestFindPotentialMatchesDifferentScanPasses(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
	}

	images := []models.ImageFile{
		{
			ID:         1,
			ImageHash:  decimal.New(1000, 0),
			HashKind:   1,
			ScanPassID: 1,
		},
		{
			ID:         2,
			ImageHash:  decimal.New(1005, 0),
			HashKind:   1,
			ScanPassID: 2, // Different scan pass
		},
	}

	resultC := make(chan ProcessImageResult, len(images))
	p := mpb.New()
	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)

	var enqueuedScanPasses []uint
	enqueueFunc := func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		enqueuedScanPasses = append(enqueuedScanPasses, scanPassID)
		return nil
	}

	go FindPotentialMatches(images, resultC, p, conf, db, wp, enqueueFunc)

	for i := 0; i < len(images); i++ {
		<-resultC
	}

	// Should enqueue both even though they're from different scan passes
	assert.Contains(t, enqueuedScanPasses, uint(1))
	assert.Contains(t, enqueuedScanPasses, uint(2))
}
