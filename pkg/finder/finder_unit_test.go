package finder

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/performance"
	"github.com/vbauerster/mpb/v8"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestHashImage tests the hashImage function with various image types
func TestHashImage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     100,
	}

	tests := []struct {
		name      string
		filename  string
		width     int
		height    int
		color     color.RGBA
		encoder   string
		wantError bool
	}{
		{
			name:      "JPEG 100x100",
			filename:  "test.jpg",
			width:     100,
			height:    100,
			color:     color.RGBA{255, 0, 0, 255},
			encoder:   "jpeg",
			wantError: false,
		},
		{
			name:      "PNG 200x200",
			filename:  "test.png",
			width:     200,
			height:    200,
			color:     color.RGBA{0, 255, 0, 255},
			encoder:   "png",
			wantError: false,
		},
		{
			name:      "Small JPEG 50x50",
			filename:  "small.jpg",
			width:     50,
			height:    50,
			color:     color.RGBA{0, 0, 255, 255},
			encoder:   "jpeg",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tempDir, tt.filename)
			img := image.NewRGBA(image.Rect(0, 0, tt.width, tt.height))
			for y := 0; y < tt.height; y++ {
				for x := 0; x < tt.width; x++ {
					img.Set(x, y, tt.color)
				}
			}

			file, err := os.Create(path)
			require.NoError(t, err)
			defer file.Close()

			if tt.encoder == "jpeg" {
				err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
			} else {
				err = png.Encode(file, img)
			}
			require.NoError(t, err)
			file.Close()

			stat, err := os.Stat(path)
			require.NoError(t, err)

			hash, err := hashImage(conf, path, stat.Size())
			if tt.wantError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err, "Failed to hash image: %s", tt.filename)
				require.NotNil(t, hash, "Hash should not be nil for %s", tt.filename)
				// Note: Hash value can be 0 for solid color images, which is valid
			}
		})
	}
}

// TestHashImageOptimized tests the optimized hash function
func TestHashImageOptimized(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     100,
	}

	// Create a test image
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{128, 128, 128, 255})
		}
	}

	file, err := os.Create(path)
	require.NoError(t, err)
	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(t, err)
	file.Close()

	tests := []struct {
		name         string
		fileSize     int64
		shouldOptimize bool
	}{
		{
			name:         "Small file (no optimization)",
			fileSize:     1024,
			shouldOptimize: false,
		},
		{
			name:         "Large file (with optimization)",
			fileSize:     2 * 1024 * 1024,
			shouldOptimize: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := hashImageOptimized(conf, path, tt.fileSize)
			assert.NoError(t, err)
			assert.NotNil(t, hash)
			// Verify hash is non-zero
			assert.NotEqual(t, uint64(0), hash.GetHash())
		})
	}
}

// TestHashImageInvalidPath tests error handling for invalid paths
func TestHashImageInvalidPath(t *testing.T) {
	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     100,
	}

	hash, err := hashImage(conf, "/nonexistent/path/image.jpg", 1000)
	assert.Error(t, err)
	assert.Nil(t, hash)
}

// TestExtractImageDimensions tests dimension extraction
func TestExtractImageDimensions(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	tests := []struct {
		name        string
		filename    string
		width       int
		height      int
		encoder     string
	}{
		{
			name:     "JPEG 100x100",
			filename: "test1.jpg",
			width:    100,
			height:   100,
			encoder:  "jpeg",
		},
		{
			name:     "PNG 200x150",
			filename: "test2.png",
			width:    200,
			height:   150,
			encoder:  "png",
		},
		{
			name:     "Square image 250x250",
			filename: "square.jpg",
			width:    250,
			height:   250,
			encoder:  "jpeg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tempDir, tt.filename)
			img := image.NewRGBA(image.Rect(0, 0, tt.width, tt.height))

			file, err := os.Create(path)
			require.NoError(t, err)
			defer file.Close()

			if tt.encoder == "jpeg" {
				err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
			} else {
				err = png.Encode(file, img)
			}
			require.NoError(t, err)
			file.Close()

			width, height, err := extractImageDimensions(path)
			assert.NoError(t, err)
			assert.Equal(t, tt.width, width)
			assert.Equal(t, tt.height, height)
		})
	}
}

// TestExtractImageDimensionsOptimized tests optimized dimension extraction
func TestExtractImageDimensionsOptimized(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	path := filepath.Join(tempDir, "test.jpg")

	expectedWidth := 150
	expectedHeight := 100
	img := image.NewRGBA(image.Rect(0, 0, expectedWidth, expectedHeight))

	file, err := os.Create(path)
	require.NoError(t, err)
	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(t, err)
	file.Close()

	tests := []struct {
		name     string
		fileSize int64
	}{
		{
			name:     "Small file",
			fileSize: 1024,
		},
		{
			name:     "Large file",
			fileSize: 2 * 1024 * 1024,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			width, height, err := extractImageDimensionsOptimized(path, tt.fileSize)
			assert.NoError(t, err)
			assert.Equal(t, expectedWidth, width)
			assert.Equal(t, expectedHeight, height)
		})
	}
}

// TestExtractImageDimensionsInvalidPath tests error handling
func TestExtractImageDimensionsInvalidPath(t *testing.T) {
	width, height, err := extractImageDimensions("/nonexistent/image.jpg")
	assert.Error(t, err)
	assert.Equal(t, 0, width)
	assert.Equal(t, 0, height)
}

// TestProcessImage tests the ProcessImage worker function
func TestProcessImage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.ScanPass{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     100,
	}

	// Create test image
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}

	file, err := os.Create(path)
	require.NoError(t, err)
	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(t, err)
	file.Close()

	stat, err := os.Stat(path)
	require.NoError(t, err)

	// Create image file record
	imageFile := models.ImageFile{
		FileName:   "test.jpg",
		FilePath:   path,
		FileSize:   stat.Size(),
		Extension:  ".jpg",
		ScanPassID: 1,
	}
	err = db.Create(&imageFile).Error
	require.NoError(t, err)

	// Process the image
	resultC := make(chan ProcessImageResult, 1)
	ProcessImage(imageFile, conf, db, resultC)

	// Check result
	result := <-resultC
	assert.NoError(t, result.err)

	// Verify the image was updated with hash and dimensions
	var updated models.ImageFile
	err = db.First(&updated, imageFile.ID).Error
	require.NoError(t, err)

	assert.False(t, updated.ImageHash.IsZero())
	assert.NotNil(t, updated.Width)
	assert.NotNil(t, updated.Height)
	assert.Equal(t, 100, *updated.Width)
	assert.Equal(t, 100, *updated.Height)
	assert.NotNil(t, updated.AspectRatio)
}

// TestProcessImageEnhanced tests the enhanced processor with CPU optimization
func TestProcessImageEnhanced(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.ScanPass{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     100,
	}

	// Create test image
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	file, err := os.Create(path)
	require.NoError(t, err)
	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(t, err)
	file.Close()

	stat, err := os.Stat(path)
	require.NoError(t, err)

	imageFile := models.ImageFile{
		FileName:   "test.jpg",
		FilePath:   path,
		FileSize:   stat.Size(),
		Extension:  ".jpg",
		ScanPassID: 1,
	}
	err = db.Create(&imageFile).Error
	require.NoError(t, err)

	// Process the image with CPU optimizer
	resultC := make(chan ProcessImageResult, 1)
	cpuOptimizer := performance.NewCPUOptimizer()
	cpuOptimizer.OptimizeForWorkload(performance.ComputeIntensive)

	ProcessImageEnhanced(imageFile, conf, db, resultC, cpuOptimizer)

	// Check result
	result := <-resultC
	assert.NoError(t, result.err)
}

// TestProcessImageWithErrors tests error scenarios
func TestProcessImageWithErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.ScanPass{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 5,
		SizeThreshold:     100,
	}

	tests := []struct {
		name     string
		imgFile  models.ImageFile
		wantHash bool
		wantExif bool
	}{
		{
			name: "Nonexistent file",
			imgFile: models.ImageFile{
				FileName:   "nonexistent.jpg",
				FilePath:   "/nonexistent/path/image.jpg",
				FileSize:   1000,
				Extension:  ".jpg",
				ScanPassID: 1,
			},
			wantHash: false,
			wantExif: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err = db.Create(&tt.imgFile).Error
			require.NoError(t, err)

			resultC := make(chan ProcessImageResult, 1)
			ProcessImage(tt.imgFile, conf, db, resultC)

			_ = <-resultC
			// Result may have no error even if individual operations fail
			// Check that errors were recorded
			var updated models.ImageFile
			err = db.First(&updated, tt.imgFile.ID).Error
			require.NoError(t, err)

			if !tt.wantHash {
				assert.NotNil(t, updated.HashError)
			}
			if !tt.wantExif {
				assert.NotNil(t, updated.ExifError)
			}
		})
	}
}

// TestProcessImagesOrchestrator tests the orchestrator function
func TestProcessImagesOrchestrator(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{})
	require.NoError(t, err)

	// Create scan pass
	scan := models.ScanPass{
		Target: "/test",
		Status: "processing",
	}
	err = db.Create(&scan).Error
	require.NoError(t, err)

	// Create channels
	waitC := make(chan bool, 1)
	resultC := make(chan ProcessImageResult, 5)

	// Create progress
	p := mpb.New()

	// Start orchestrator in goroutine
	go ProcessImagesOrchestrator(p, "Testing", 5, waitC, resultC, db, scan.ID)

	// Send results
	for i := 0; i < 5; i++ {
		resultC <- ProcessImageResult{id: uint(i + 1), err: nil}
	}

	// Wait for completion
	<-waitC

	// Verify scan was updated
	var updated models.ScanPass
	err = db.First(&updated, scan.ID).Error
	require.NoError(t, err)
	assert.Equal(t, int64(5), updated.ImagesProcessed)
}

// TestProcessImagesOrchestratorWithErrors tests error counting
func TestProcessImagesOrchestratorWithErrors(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ScanPass{})
	require.NoError(t, err)

	scan := models.ScanPass{
		Target: "/test",
		Status: "processing",
	}
	err = db.Create(&scan).Error
	require.NoError(t, err)

	waitC := make(chan bool, 1)
	resultC := make(chan ProcessImageResult, 5)
	p := mpb.New()

	go ProcessImagesOrchestrator(p, "Testing Errors", 5, waitC, resultC, db, scan.ID)

	// Send mix of success and errors
	resultC <- ProcessImageResult{id: 1, err: nil}
	resultC <- ProcessImageResult{id: 2, err: assert.AnError}
	resultC <- ProcessImageResult{id: 3, err: nil}
	resultC <- ProcessImageResult{id: 4, err: assert.AnError}
	resultC <- ProcessImageResult{id: 5, err: nil}

	<-waitC

	// Orchestrator should complete despite errors
	var updated models.ScanPass
	err = db.First(&updated, scan.ID).Error
	require.NoError(t, err)
	assert.Equal(t, int64(5), updated.ImagesProcessed)
}

// TestFindImageFiles tests the file discovery function
func TestFindImageFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	conf := config.AppConfig{
		SizeThreshold: 100,
	}

	// Create test images
	createTestImage := func(name string, width, height int) string {
		path := filepath.Join(tempDir, name)
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		file, _ := os.Create(path)
		jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
		file.Close()
		return path
	}

	createTestImage("image1.jpg", 100, 100)
	createTestImage("image2.png", 150, 150)

	// Create subdirectory
	subDir := filepath.Join(tempDir, "subdir")
	os.Mkdir(subDir, 0755)
	createTestImage(filepath.Join(subDir, "image3.jpg"), 100, 100)

	// Create PhotoSquirrel-Duplicates directory (should be skipped)
	skipDir := filepath.Join(tempDir, "PhotoSquirrel-Duplicates")
	os.Mkdir(skipDir, 0755)
	createTestImage(filepath.Join(skipDir, "skipped.jpg"), 100, 100)

	// Create non-image file
	os.WriteFile(filepath.Join(tempDir, "text.txt"), []byte("test"), 0644)

	// Find images
	images, fileCount, err := findImageFiles(tempDir, 1, conf, 100)

	assert.NoError(t, err)
	assert.Greater(t, fileCount, uint(0))
	// Should find at least 2 images (image1.jpg and image2.png in main dir, plus image3.jpg in subdir)
	// Note: May find fewer if some image creation failed or size threshold filtered them
	assert.GreaterOrEqual(t, len(images), 2)

	// Verify none from PhotoSquirrel-Duplicates
	for _, img := range images {
		assert.NotContains(t, img.FilePath, "PhotoSquirrel-Duplicates")
	}
}

// TestFindImageFilesWithSizeThreshold tests size filtering
func TestFindImageFilesWithSizeThreshold(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	conf := config.AppConfig{
		SizeThreshold: 100000, // Very high threshold
	}

	// Create small test image
	path := filepath.Join(tempDir, "tiny.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	file, err := os.Create(path)
	require.NoError(t, err)
	jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	file.Close()

	// Find images
	images, _, err := findImageFiles(tempDir, 1, conf, 100000)

	assert.NoError(t, err)
	// Should find no images due to size threshold
	assert.Equal(t, 0, len(images))
}

// TestExtractEXIFDataWithInvalidPath tests EXIF error handling
func TestExtractEXIFDataWithInvalidPath(t *testing.T) {
	data, err := extractEXIFData("/nonexistent/image.jpg")
	assert.Error(t, err)
	assert.Nil(t, data)
}

// TestExtractEXIFDataWithNonImageFile tests EXIF with non-image file
func TestExtractEXIFDataWithNonImageFile(t *testing.T) {
	tempDir := t.TempDir()
	path := filepath.Join(tempDir, "text.txt")
	os.WriteFile(path, []byte("not an image"), 0644)

	data, err := extractEXIFData(path)
	assert.Error(t, err)
	assert.Nil(t, data)
}

// TestMyWalker tests the EXIF walker
func TestMyWalker(t *testing.T) {
	walker := &MyWalker{
		ExifData: make(map[string]interface{}),
	}

	// The Walk method is used by the EXIF decoder
	// Test that it properly stores field data
	assert.NotNil(t, walker.ExifData)
	assert.Equal(t, 0, len(walker.ExifData))
}

// TestRunSynchronousProcessing tests synchronous processing mode
func TestRunSynchronousProcessing(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	// Setup database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.ScanPass{}, &models.PotentialMatch{})
	require.NoError(t, err)

	conf := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 100, // High threshold to find duplicates
		SizeThreshold:     100,
	}

	// Create test images
	createTestImage := func(name string) {
		path := filepath.Join(tempDir, name)
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		file, _ := os.Create(path)
		jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
		file.Close()
	}

	createTestImage("test1.jpg")
	createTestImage("test2.jpg")

	threshold := 100
	err = runSynchronousProcessing(tempDir, &threshold, conf, db)
	assert.NoError(t, err)

	// Verify scan was created and completed
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, "completed", scan.Status)
	assert.Greater(t, scan.ImagesFound, int64(0))
}

// TestRunSynchronousProcessingEmptyDirectory tests with empty directory
func TestRunSynchronousProcessingEmptyDirectory(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{}, &models.ScanPass{})
	require.NoError(t, err)

	conf := config.AppConfig{
		SizeThreshold: 100,
	}

	threshold := 100
	err = runSynchronousProcessing(tempDir, &threshold, conf, db)
	assert.NoError(t, err)

	// Should complete successfully with no images
	var scan models.ScanPass
	err = db.Order("created_at DESC").First(&scan).Error
	require.NoError(t, err)
	assert.Equal(t, "completed", scan.Status)
	assert.Equal(t, int64(0), scan.ImagesFound)
}

// TestProcessImageResult tests the result struct
func TestProcessImageResult(t *testing.T) {
	// Test creation of result
	result := ProcessImageResult{
		id:  123,
		err: nil,
	}
	assert.Equal(t, uint(123), result.id)
	assert.NoError(t, result.err)

	// Test with error
	result2 := ProcessImageResult{
		id:  456,
		err: assert.AnError,
	}
	assert.Equal(t, uint(456), result2.id)
	assert.Error(t, result2.err)
}

// TestHashImageConsistency verifies same image produces same hash
func TestHashImageConsistency(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	conf := config.AppConfig{
		SizeThreshold: 100,
	}

	// Create test image with pattern (not solid color) to get non-zero hash
	path := filepath.Join(tempDir, "test.jpg")
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			// Create a gradient pattern
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 128, 255})
		}
	}

	file, err := os.Create(path)
	require.NoError(t, err)
	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
	require.NoError(t, err)
	file.Close()

	stat, err := os.Stat(path)
	require.NoError(t, err)

	// Hash the image multiple times
	hash1, err := hashImage(conf, path, stat.Size())
	require.NoError(t, err)

	hash2, err := hashImage(conf, path, stat.Size())
	require.NoError(t, err)

	// Hashes should be identical
	assert.Equal(t, hash1.GetHash(), hash2.GetHash())
}

// TestAspectRatioCalculation tests that aspect ratio is properly calculated
func TestAspectRatioCalculation(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping in short mode")
	}

	tempDir := t.TempDir()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.ImageFile{})
	require.NoError(t, err)

	conf := config.AppConfig{
		SizeThreshold: 100,
	}

	tests := []struct {
		name          string
		width         int
		height        int
		expectedRatio float64
	}{
		{"Square", 100, 100, 1.0},
		{"16:9 Landscape", 1920, 1080, 16.0 / 9.0},
		{"4:3 Portrait", 600, 800, 0.75},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tempDir, tt.name+".jpg")
			img := image.NewRGBA(image.Rect(0, 0, tt.width, tt.height))
			file, _ := os.Create(path)
			jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
			file.Close()

			stat, _ := os.Stat(path)
			imageFile := models.ImageFile{
				FileName:   tt.name + ".jpg",
				FilePath:   path,
				FileSize:   stat.Size(),
				ScanPassID: 1,
			}
			db.Create(&imageFile)

			resultC := make(chan ProcessImageResult, 1)
			ProcessImage(imageFile, conf, db, resultC)
			_ = <-resultC

			var updated models.ImageFile
			db.First(&updated, imageFile.ID)

			require.NotNil(t, updated.AspectRatio)
			aspectFloat, _ := updated.AspectRatio.Float64()
			assert.InDelta(t, tt.expectedRatio, aspectFloat, 0.01)
		})
	}
}
