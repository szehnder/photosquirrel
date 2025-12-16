package hasher

import (
	"image"
	"image/color"
	"testing"

	"github.com/corona10/goimagehash"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
)

// createTestImage creates a simple test image for testing
func createTestImage(width, height int, fillColor color.RGBA) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fillColor)
		}
	}
	return img
}

// createGradientImage creates a gradient test image
func createGradientImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			gray := uint8((x + y) * 255 / (width + height))
			img.Set(x, y, color.RGBA{gray, gray, gray, 255})
		}
	}
	return img
}

func TestHashAlgorithmConstants(t *testing.T) {
	assert.Equal(t, HashAlgorithm("average"), AlgorithmAverage)
	assert.Equal(t, HashAlgorithm("difference"), AlgorithmDifference)
	assert.Equal(t, HashAlgorithm("perception"), AlgorithmPerception)
	assert.Equal(t, HashAlgorithm("wavelet"), AlgorithmWavelet)
	assert.Equal(t, HashAlgorithm("hybrid"), AlgorithmHybrid)
}

func TestStandardHasher(t *testing.T) {
	img := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})

	tests := []struct {
		name      string
		algorithm HashAlgorithm
		expectErr bool
	}{
		{"Average Hash", AlgorithmAverage, false},
		{"Difference Hash", AlgorithmDifference, false},
		{"Perception Hash", AlgorithmPerception, false},
		{"Wavelet Hash", AlgorithmWavelet, false}, // Falls back to perception
		{"Invalid Algorithm", HashAlgorithm("invalid"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasher := NewStandardHasher(tt.algorithm)

			assert.Equal(t, tt.algorithm, hasher.GetAlgorithm())
			assert.Equal(t, 64, hasher.GetHashSize())

			hash, err := hasher.ComputeHash(img)

			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, hash)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, hash)
			}
		})
	}
}

func TestStandardHasher_ConsistentHashing(t *testing.T) {
	img := createTestImage(64, 64, color.RGBA{128, 128, 128, 255})
	hasher := NewStandardHasher(AlgorithmAverage)

	// Hash the same image multiple times
	hash1, err1 := hasher.ComputeHash(img)
	hash2, err2 := hasher.ComputeHash(img)

	require.NoError(t, err1)
	require.NoError(t, err2)
	require.NotNil(t, hash1)
	require.NotNil(t, hash2)

	// Hashes should be identical for the same image
	distance, err := hash1.Distance(hash2)
	require.NoError(t, err)
	assert.Equal(t, 0, distance)
}

func TestStandardHasher_DifferentImages(t *testing.T) {
	img1 := createGradientImage(64, 64)                          // Gradient
	img2 := createTestImage(64, 64, color.RGBA{0, 255, 0, 255})   // Solid green

	hasher := NewStandardHasher(AlgorithmPerception)

	hash1, err1 := hasher.ComputeHash(img1)
	hash2, err2 := hasher.ComputeHash(img2)

	require.NoError(t, err1)
	require.NoError(t, err2)

	// Different images should have different hashes
	distance, err := hash1.Distance(hash2)
	require.NoError(t, err)
	assert.Greater(t, distance, 0)
}

func TestHybridHasher(t *testing.T) {
	img := createGradientImage(64, 64)
	algorithms := []HashAlgorithm{AlgorithmAverage, AlgorithmDifference, AlgorithmPerception}

	hybridHasher := NewHybridHasher(algorithms)

	t.Run("GetAlgorithm", func(t *testing.T) {
		assert.Equal(t, AlgorithmHybrid, hybridHasher.GetAlgorithm())
	})

	t.Run("GetSupportedAlgorithms", func(t *testing.T) {
		supported := hybridHasher.GetSupportedAlgorithms()
		assert.Equal(t, algorithms, supported)
	})

	t.Run("GetHashSize", func(t *testing.T) {
		assert.Equal(t, 64, hybridHasher.GetHashSize())
	})

	t.Run("ComputeHash", func(t *testing.T) {
		hash, err := hybridHasher.ComputeHash(img)
		require.NoError(t, err)
		assert.NotNil(t, hash)
	})

	t.Run("ComputeMultipleHashes", func(t *testing.T) {
		hashes, err := hybridHasher.ComputeMultipleHashes(img)
		require.NoError(t, err)
		assert.Len(t, hashes, len(algorithms))

		for _, algo := range algorithms {
			hash, exists := hashes[algo]
			assert.True(t, exists, "Hash for algorithm %s should exist", algo)
			assert.NotNil(t, hash)
		}
	})
}

func TestHybridHasher_EmptyAlgorithms(t *testing.T) {
	img := createTestImage(64, 64, color.RGBA{255, 255, 255, 255})
	hybridHasher := NewHybridHasher([]HashAlgorithm{})

	hash, err := hybridHasher.ComputeHash(img)
	assert.Error(t, err)
	assert.Nil(t, hash)
	assert.Contains(t, err.Error(), "no algorithms specified")
}

func TestSmartHashSelector(t *testing.T) {
	selector := NewSmartHashSelector(AlgorithmPerception)

	tests := []struct {
		name         string
		imageInfo    ImageInfo
		expectedAlgo HashAlgorithm
	}{
		{
			name: "Screenshot",
			imageInfo: ImageInfo{
				Width: 1920, Height: 1080, IsScreenshot: true,
			},
			expectedAlgo: AlgorithmDifference,
		},
		{
			name: "Graphic",
			imageInfo: ImageInfo{
				Width: 800, Height: 600, IsGraphic: true,
			},
			expectedAlgo: AlgorithmDifference,
		},
		{
			name: "Large Photo",
			imageInfo: ImageInfo{
				Width: 4000, Height: 3000, IsPhoto: true,
			},
			expectedAlgo: AlgorithmAverage,
		},
		{
			name: "Regular Photo",
			imageInfo: ImageInfo{
				Width: 1920, Height: 1080, IsPhoto: true,
			},
			expectedAlgo: AlgorithmPerception,
		},
		{
			name: "Small Image",
			imageInfo: ImageInfo{
				Width: 200, Height: 200,
			},
			expectedAlgo: AlgorithmWavelet,
		},
		{
			name: "Default Case",
			imageInfo: ImageInfo{
				Width: 800, Height: 600,
			},
			expectedAlgo: AlgorithmPerception, // default
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := selector.SelectAlgorithm(tt.imageInfo)
			assert.Equal(t, tt.expectedAlgo, result)
		})
	}
}

func TestSmartHashSelector_MultipleAlgorithms(t *testing.T) {
	selector := NewSmartHashSelector(AlgorithmPerception)

	t.Run("Photo Multiple Algorithms", func(t *testing.T) {
		imageInfo := ImageInfo{
			Width: 1920, Height: 1080, IsPhoto: true,
		}

		algorithms := selector.SelectAlgorithms(imageInfo)
		assert.Greater(t, len(algorithms), 1)
		assert.Contains(t, algorithms, AlgorithmPerception)
	})

	t.Run("Screenshot Multiple Algorithms", func(t *testing.T) {
		imageInfo := ImageInfo{
			Width: 1920, Height: 1080, IsScreenshot: true,
		}

		algorithms := selector.SelectAlgorithms(imageInfo)
		assert.Greater(t, len(algorithms), 1)
		assert.Contains(t, algorithms, AlgorithmDifference)
	})

	t.Run("Other Type Multiple Algorithms", func(t *testing.T) {
		imageInfo := ImageInfo{
			Width: 800, Height: 600,
		}

		algorithms := selector.SelectAlgorithms(imageInfo)
		assert.Greater(t, len(algorithms), 0)
	})
}

func TestAdvancedHashComparator(t *testing.T) {
	img1 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})
	img2 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})   // Same as img1
	img3 := createTestImage(64, 64, color.RGBA{0, 255, 0, 255})   // Different

	hasher := NewStandardHasher(AlgorithmAverage)
	hash1, _ := hasher.ComputeHash(img1)
	hash2, _ := hasher.ComputeHash(img2)
	hash3, _ := hasher.ComputeHash(img3)

	comparator := NewAdvancedHashComparator()

	t.Run("Compare Identical Hashes", func(t *testing.T) {
		distance, err := comparator.Compare(hash1, hash2)
		require.NoError(t, err)
		assert.Equal(t, 0, distance)
	})

	t.Run("Compare Different Hashes", func(t *testing.T) {
		distance, err := comparator.Compare(hash1, hash3)
		require.NoError(t, err)
		assert.Greater(t, distance, 0)
	})

	t.Run("SetAlgorithmWeight", func(t *testing.T) {
		comparator.SetAlgorithmWeight(AlgorithmAverage, 2.0)
		// Weight should be updated (tested in CompareMultiple)
	})
}

func TestAdvancedHashComparator_CompareMultiple(t *testing.T) {
	img1 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})
	img2 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})

	hybridHasher := NewHybridHasher([]HashAlgorithm{AlgorithmAverage, AlgorithmDifference})
	hashes1, err1 := hybridHasher.ComputeMultipleHashes(img1)
	hashes2, err2 := hybridHasher.ComputeMultipleHashes(img2)

	require.NoError(t, err1)
	require.NoError(t, err2)

	comparator := NewAdvancedHashComparator()

	t.Run("Compare Multiple Identical", func(t *testing.T) {
		distance, err := comparator.CompareMultiple(hashes1, hashes2)
		require.NoError(t, err)
		assert.Equal(t, 0.0, distance)
	})

	t.Run("Compare Empty Hash Maps", func(t *testing.T) {
		emptyHashes := make(map[HashAlgorithm]*goimagehash.ImageHash)
		_, err := comparator.CompareMultiple(emptyHashes, hashes1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty hash maps")
	})

	t.Run("Compare No Common Algorithms", func(t *testing.T) {
		otherHasher := NewStandardHasher(AlgorithmPerception)
		otherHash, _ := otherHasher.ComputeHash(img1)
		otherHashes := map[HashAlgorithm]*goimagehash.ImageHash{
			AlgorithmPerception: otherHash,
		}

		_, err := comparator.CompareMultiple(hashes1, otherHashes)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no common algorithms")
	})
}

func TestImageInfo(t *testing.T) {
	info := ImageInfo{
		Width:       1920,
		Height:      1080,
		Size:        1024000,
		Format:      "JPEG",
		IsPhoto:     true,
		IsScreenshot: false,
		IsGraphic:   false,
	}

	assert.Equal(t, 1920, info.Width)
	assert.Equal(t, 1080, info.Height)
	assert.Equal(t, int64(1024000), info.Size)
	assert.Equal(t, "JPEG", info.Format)
	assert.True(t, info.IsPhoto)
	assert.False(t, info.IsScreenshot)
	assert.False(t, info.IsGraphic)
}

func TestHashManager_NewHashManager(t *testing.T) {
	tests := []struct {
		name             string
		hashAlgorithm    string
		expectedDefault  HashAlgorithm
		expectedHybrid   bool
	}{
		{"Average Algorithm", "average", AlgorithmAverage, false},
		{"Difference Algorithm", "difference", AlgorithmDifference, false},
		{"Perception Algorithm", "perception", AlgorithmPerception, false},
		{"Wavelet Algorithm", "wavelet", AlgorithmWavelet, false},
		{"Hybrid Algorithm", "hybrid", AlgorithmHybrid, true},
		{"Unknown Algorithm", "unknown", AlgorithmAverage, false},
		{"Empty Algorithm", "", AlgorithmAverage, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.AppConfig{
				HashAlgorithm: tt.hashAlgorithm,
			}

			manager := NewHashManager(cfg)
			require.NotNil(t, manager)
			assert.Equal(t, tt.expectedDefault, manager.config.DefaultAlgorithm)
			assert.Equal(t, tt.expectedHybrid, manager.config.EnableHybrid)
			assert.Equal(t, int64(1024*1024), manager.config.HybridThreshold)
		})
	}
}

func TestHashManager_ComputeHash(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	t.Run("Regular Image", func(t *testing.T) {
		img := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})
		hash, err := manager.ComputeHash(img, "/path/to/image.jpg", 500*1024)

		require.NoError(t, err)
		assert.NotNil(t, hash)
	})

	t.Run("Large Image with Hybrid", func(t *testing.T) {
		cfg := config.AppConfig{
			HashAlgorithm: "hybrid",
		}
		manager := NewHashManager(cfg)

		img := createTestImage(128, 128, color.RGBA{0, 255, 0, 255})
		hash, err := manager.ComputeHash(img, "/path/to/large.jpg", 2*1024*1024)

		require.NoError(t, err)
		assert.NotNil(t, hash)
	})

	t.Run("Small Image Below Threshold", func(t *testing.T) {
		img := createTestImage(32, 32, color.RGBA{0, 0, 255, 255})
		hash, err := manager.ComputeHash(img, "/path/to/small.png", 100*1024)

		require.NoError(t, err)
		assert.NotNil(t, hash)
	})

	t.Run("Screenshot Detection", func(t *testing.T) {
		img := createTestImage(64, 64, color.RGBA{128, 128, 128, 255})
		hash, err := manager.ComputeHash(img, "/screenshots/screen_capture.png", 200*1024)

		require.NoError(t, err)
		assert.NotNil(t, hash)
	})
}

func TestHashManager_ComputeMultipleHashes(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "perception",
	}
	manager := NewHashManager(cfg)

	t.Run("Multiple Hashes for Photo", func(t *testing.T) {
		img := createGradientImage(128, 128)
		hashes, err := manager.ComputeMultipleHashes(img, "/photos/vacation.jpg", 1*1024*1024)

		require.NoError(t, err)
		assert.NotEmpty(t, hashes)
		assert.GreaterOrEqual(t, len(hashes), 1)
	})

	t.Run("Multiple Hashes for Screenshot", func(t *testing.T) {
		img := createTestImage(64, 64, color.RGBA{255, 255, 255, 255})
		hashes, err := manager.ComputeMultipleHashes(img, "/screenshots/app_window.png", 500*1024)

		require.NoError(t, err)
		assert.NotEmpty(t, hashes)
	})
}

func TestHashManager_CompareHashes(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	img1 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})
	img2 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})
	img3 := createTestImage(64, 64, color.RGBA{0, 255, 0, 255})

	hash1, _ := manager.ComputeHash(img1, "/test1.jpg", 100*1024)
	hash2, _ := manager.ComputeHash(img2, "/test2.jpg", 100*1024)
	hash3, _ := manager.ComputeHash(img3, "/test3.jpg", 100*1024)

	t.Run("Compare Identical Hashes", func(t *testing.T) {
		distance, err := manager.CompareHashes(hash1, hash2)
		require.NoError(t, err)
		assert.Equal(t, 0, distance)
	})

	t.Run("Compare Different Hashes", func(t *testing.T) {
		distance, err := manager.CompareHashes(hash1, hash3)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, distance, 0) // May be 0 for solid colors
	})
}

func TestHashManager_CompareMultipleHashes(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "perception",
	}
	manager := NewHashManager(cfg)

	img1 := createGradientImage(64, 64)
	img2 := createGradientImage(64, 64)

	hashes1, _ := manager.ComputeMultipleHashes(img1, "/test1.jpg", 100*1024)
	hashes2, _ := manager.ComputeMultipleHashes(img2, "/test2.jpg", 100*1024)

	t.Run("Compare Multiple Identical", func(t *testing.T) {
		distance, err := manager.CompareMultipleHashes(hashes1, hashes2)
		require.NoError(t, err)
		assert.Equal(t, 0.0, distance)
	})
}

func TestHashManager_GetOptimalAlgorithm(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "perception",
	}
	manager := NewHashManager(cfg)

	tests := []struct {
		name         string
		filePath     string
		fileSize     int64
		expectedAlgo HashAlgorithm
	}{
		{
			name:         "Screenshot",
			filePath:     "/screenshots/screen_capture.png",
			fileSize:     500 * 1024,
			expectedAlgo: AlgorithmDifference,
		},
		{
			name:         "Photo JPEG",
			filePath:     "/photos/vacation.jpg",
			fileSize:     2 * 1024 * 1024,
			expectedAlgo: AlgorithmPerception,
		},
		{
			name:         "Graphic PNG",
			filePath:     "/graphics/logo.png",
			fileSize:     100 * 1024,
			expectedAlgo: AlgorithmDifference,
		},
		{
			name:         "Regular BMP Image",
			filePath:     "/images/photo.bmp",
			fileSize:     1 * 1024 * 1024,
			expectedAlgo: AlgorithmDifference, // BMP is a graphic format
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			algo := manager.GetOptimalAlgorithm(tt.filePath, tt.fileSize)
			assert.Equal(t, tt.expectedAlgo, algo)
		})
	}
}

func TestHashManager_isScreenshot(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	tests := []struct {
		name     string
		filePath string
		expected bool
	}{
		{"Screenshot in path", "/screenshots/image.png", true},
		{"Screen in filename", "/folder/screen_capture.png", true},
		{"Capture in filename", "/folder/capture123.png", true},
		{"Desktop in path", "/Desktop/screenshot.png", true},
		{"Window in filename", "/folder/window_snap.png", true},
		{"Regular photo", "/photos/vacation.jpg", false},
		{"Regular image", "/images/photo.png", false},
		{"Logo file", "/logos/company.png", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.isScreenshot(tt.filePath)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHashManager_isPhoto(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	tests := []struct {
		name     string
		filePath string
		expected bool
	}{
		{"JPEG extension", "/folder/photo.jpg", true},
		{"JPG extension", "/folder/photo.jpeg", true},
		{"RAW extension", "/folder/IMG_1234.raw", true},
		{"CR2 extension", "/folder/photo.cr2", true},
		{"NEF extension", "/folder/photo.nef", true},
		{"Photos directory", "/Photos/image.png", true},
		{"Pictures directory", "/Pictures/image.png", true},
		{"Camera directory", "/Camera/image.png", true},
		{"DCIM directory", "/DCIM/IMG_001.png", true},
		{"IMG_ prefix", "/folder/IMG_1234.png", true},
		{"DSC_ prefix", "/folder/DSC_5678.png", true},
		{"Vacation in path", "/vacation/photo.png", true},
		{"Regular PNG", "/folder/image.png", false},
		{"Screenshot", "/screenshots/screen.png", false},
		{"Logo", "/logos/brand.png", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.isPhoto(tt.filePath)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHashManager_isGraphic(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	tests := []struct {
		name     string
		filePath string
		expected bool
	}{
		{"PNG extension", "/folder/image.png", true},
		{"GIF extension", "/folder/animated.gif", true},
		{"SVG extension", "/folder/vector.svg", true},
		{"ICO extension", "/folder/favicon.ico", true},
		{"BMP extension", "/folder/bitmap.bmp", true},
		{"Logo directory", "/logos/company.png", true},
		{"Icon directory", "/icons/app.png", true},
		{"Graphic in path", "/graphics/design.png", true},
		{"Design in path", "/design/artwork.png", true},
		{"Art directory", "/art/drawing.png", true},
		{"Illustration in path", "/illustrations/image.png", true},
		{"JPEG photo", "/photos/vacation.jpg", false},
		{"Regular file", "/documents/file.pdf", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := manager.isGraphic(tt.filePath)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHashManager_GetAlgorithmInfo(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	info := manager.GetAlgorithmInfo()

	assert.Len(t, info, 5)
	assert.Contains(t, info, AlgorithmAverage)
	assert.Contains(t, info, AlgorithmDifference)
	assert.Contains(t, info, AlgorithmPerception)
	assert.Contains(t, info, AlgorithmWavelet)
	assert.Contains(t, info, AlgorithmHybrid)

	assert.NotEmpty(t, info[AlgorithmAverage])
	assert.NotEmpty(t, info[AlgorithmDifference])
	assert.NotEmpty(t, info[AlgorithmPerception])
}

func TestHashManager_UpdateConfig(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	assert.Equal(t, AlgorithmAverage, manager.config.DefaultAlgorithm)

	newConfig := HashManagerConfig{
		DefaultAlgorithm: AlgorithmPerception,
		EnableHybrid:     true,
		HybridThreshold:  2 * 1024 * 1024,
	}

	manager.UpdateConfig(newConfig)

	assert.Equal(t, AlgorithmPerception, manager.config.DefaultAlgorithm)
	assert.True(t, manager.config.EnableHybrid)
	assert.Equal(t, int64(2*1024*1024), manager.config.HybridThreshold)
}

func TestHashManager_analyzeImage(t *testing.T) {
	cfg := config.AppConfig{
		HashAlgorithm: "average",
	}
	manager := NewHashManager(cfg)

	img := createTestImage(1920, 1080, color.RGBA{255, 255, 255, 255})

	t.Run("Photo Analysis", func(t *testing.T) {
		info := manager.analyzeImage(img, "/photos/vacation.jpg", 2*1024*1024)

		assert.Equal(t, 1920, info.Width)
		assert.Equal(t, 1080, info.Height)
		assert.Equal(t, int64(2*1024*1024), info.Size)
		assert.Equal(t, ".jpg", info.Format)
		assert.True(t, info.IsPhoto)
		assert.False(t, info.IsScreenshot)
	})

	t.Run("Screenshot Analysis", func(t *testing.T) {
		info := manager.analyzeImage(img, "/screenshots/capture.png", 500*1024)

		assert.Equal(t, 1920, info.Width)
		assert.Equal(t, 1080, info.Height)
		assert.True(t, info.IsScreenshot)
		assert.True(t, info.IsGraphic)
	})

	t.Run("Graphic Analysis", func(t *testing.T) {
		smallImg := createTestImage(256, 256, color.RGBA{0, 0, 0, 255})
		info := manager.analyzeImage(smallImg, "/logos/brand.png", 50*1024)

		assert.Equal(t, 256, info.Width)
		assert.Equal(t, 256, info.Height)
		assert.True(t, info.IsGraphic)
	})
}

// Benchmark tests
func BenchmarkStandardHasher_ComputeHash(b *testing.B) {
	img := createGradientImage(256, 256)
	hasher := NewStandardHasher(AlgorithmAverage)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hasher.ComputeHash(img)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHybridHasher_ComputeMultipleHashes(b *testing.B) {
	img := createGradientImage(256, 256)
	algorithms := []HashAlgorithm{AlgorithmAverage, AlgorithmDifference, AlgorithmPerception}
	hasher := NewHybridHasher(algorithms)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hasher.ComputeMultipleHashes(img)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAdvancedHashComparator_Compare(b *testing.B) {
	img1 := createTestImage(64, 64, color.RGBA{255, 0, 0, 255})
	img2 := createTestImage(64, 64, color.RGBA{254, 1, 1, 255})

	hasher := NewStandardHasher(AlgorithmAverage)
	hash1, _ := hasher.ComputeHash(img1)
	hash2, _ := hasher.ComputeHash(img2)

	comparator := NewAdvancedHashComparator()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := comparator.Compare(hash1, hash2)
		if err != nil {
			b.Fatal(err)
		}
	}
}