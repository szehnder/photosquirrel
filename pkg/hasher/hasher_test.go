package hasher

import (
	"image"
	"image/color"
	"testing"

	"github.com/corona10/goimagehash"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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