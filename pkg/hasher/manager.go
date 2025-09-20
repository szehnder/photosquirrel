package hasher

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"

	"github.com/corona10/goimagehash"
	"github.com/szehnder/imagehoarder/pkg/config"
)

// HashManager provides a unified interface for image hashing
type HashManager struct {
	selector   HashSelector
	comparator HashComparator
	config     HashManagerConfig
}

// HashManagerConfig holds configuration for the hash manager
type HashManagerConfig struct {
	DefaultAlgorithm HashAlgorithm
	EnableHybrid     bool
	HybridThreshold  int64 // File size threshold for using hybrid hashing
}

// NewHashManager creates a new hash manager
func NewHashManager(appConfig config.AppConfig) *HashManager {
	// Convert string algorithm to HashAlgorithm
	var defaultAlgorithm HashAlgorithm
	switch strings.ToLower(appConfig.HashAlgorithm) {
	case "difference":
		defaultAlgorithm = AlgorithmDifference
	case "perception":
		defaultAlgorithm = AlgorithmPerception
	case "wavelet":
		defaultAlgorithm = AlgorithmWavelet
	case "hybrid":
		defaultAlgorithm = AlgorithmHybrid
	default:
		defaultAlgorithm = AlgorithmAverage
	}

	config := HashManagerConfig{
		DefaultAlgorithm: defaultAlgorithm,
		EnableHybrid:     defaultAlgorithm == AlgorithmHybrid,
		HybridThreshold:  1024 * 1024, // 1MB threshold for hybrid hashing
	}

	return &HashManager{
		selector:   NewSmartHashSelector(defaultAlgorithm),
		comparator: NewAdvancedHashComparator(),
		config:     config,
	}
}

// ComputeHash computes the hash for an image using intelligent algorithm selection
func (m *HashManager) ComputeHash(img image.Image, filePath string, fileSize int64) (*goimagehash.ImageHash, error) {
	imageInfo := m.analyzeImage(img, filePath, fileSize)

	// Choose algorithm based on configuration and image characteristics
	var algorithm HashAlgorithm
	if m.config.EnableHybrid && fileSize > m.config.HybridThreshold {
		algorithm = AlgorithmHybrid
	} else {
		algorithm = m.selector.SelectAlgorithm(imageInfo)
	}

	// Create appropriate hasher
	var hasher ImageHasher
	if algorithm == AlgorithmHybrid {
		algorithms := m.selector.SelectAlgorithms(imageInfo)
		hasher = NewHybridHasher(algorithms)
	} else {
		hasher = NewStandardHasher(algorithm)
	}

	return hasher.ComputeHash(img)
}

// ComputeMultipleHashes computes multiple hashes for enhanced comparison
func (m *HashManager) ComputeMultipleHashes(img image.Image, filePath string, fileSize int64) (map[HashAlgorithm]*goimagehash.ImageHash, error) {
	imageInfo := m.analyzeImage(img, filePath, fileSize)
	algorithms := m.selector.SelectAlgorithms(imageInfo)

	hybridHasher := NewHybridHasher(algorithms)
	return hybridHasher.ComputeMultipleHashes(img)
}

// CompareHashes compares two hashes and returns the distance
func (m *HashManager) CompareHashes(hash1, hash2 *goimagehash.ImageHash) (int, error) {
	return m.comparator.Compare(hash1, hash2)
}

// CompareMultipleHashes compares multiple hash pairs and returns a weighted score
func (m *HashManager) CompareMultipleHashes(hashes1, hashes2 map[HashAlgorithm]*goimagehash.ImageHash) (float64, error) {
	return m.comparator.CompareMultiple(hashes1, hashes2)
}

// GetOptimalAlgorithm returns the optimal algorithm for given image characteristics
func (m *HashManager) GetOptimalAlgorithm(filePath string, fileSize int64) HashAlgorithm {
	// Basic analysis without loading the image
	imageInfo := ImageInfo{
		Size:         fileSize,
		Format:       strings.ToLower(filepath.Ext(filePath)),
		IsScreenshot: m.isScreenshot(filePath),
		IsPhoto:      m.isPhoto(filePath),
		IsGraphic:    m.isGraphic(filePath),
	}

	return m.selector.SelectAlgorithm(imageInfo)
}

// analyzeImage extracts characteristics from an image for algorithm selection
func (m *HashManager) analyzeImage(img image.Image, filePath string, fileSize int64) ImageInfo {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	return ImageInfo{
		Width:        width,
		Height:       height,
		Size:         fileSize,
		Format:       strings.ToLower(filepath.Ext(filePath)),
		IsPhoto:      m.isPhoto(filePath),
		IsScreenshot: m.isScreenshot(filePath),
		IsGraphic:    m.isGraphic(filePath),
	}
}

// isScreenshot determines if a file is likely a screenshot based on path and name
func (m *HashManager) isScreenshot(filePath string) bool {
	pathLower := strings.ToLower(filePath)
	name := strings.ToLower(filepath.Base(filePath))

	// Check for screenshot indicators in path or filename
	screenshotKeywords := []string{
		"screenshot", "screen", "capture", "shot", "desktop",
		"window", "app", "ui", "interface", "snap",
	}

	for _, keyword := range screenshotKeywords {
		if strings.Contains(pathLower, keyword) || strings.Contains(name, keyword) {
			return true
		}
	}

	return false
}

// isPhoto determines if a file is likely a photograph
func (m *HashManager) isPhoto(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	pathLower := strings.ToLower(filePath)

	// Common photo extensions
	photoExts := []string{".jpg", ".jpeg", ".raw", ".cr2", ".nef", ".arw", ".dng"}
	for _, photoExt := range photoExts {
		if ext == photoExt {
			return true
		}
	}

	// Check for photo directories
	photoKeywords := []string{
		"photos", "pictures", "camera", "dcim", "img_", "dsc_",
		"vacation", "family", "wedding", "portrait",
	}

	for _, keyword := range photoKeywords {
		if strings.Contains(pathLower, keyword) {
			return true
		}
	}

	return false
}

// isGraphic determines if a file is likely a graphic/logo/icon
func (m *HashManager) isGraphic(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	pathLower := strings.ToLower(filePath)

	// Common graphic extensions
	graphicExts := []string{".png", ".gif", ".svg", ".ico", ".bmp"}
	for _, graphicExt := range graphicExts {
		if ext == graphicExt {
			return true
		}
	}

	// Check for graphic directories or names
	graphicKeywords := []string{
		"logo", "icon", "graphic", "design", "art", "drawing",
		"illustration", "badge", "symbol", "banner",
	}

	for _, keyword := range graphicKeywords {
		if strings.Contains(pathLower, keyword) {
			return true
		}
	}

	return false
}

// GetAlgorithmInfo returns information about available algorithms
func (m *HashManager) GetAlgorithmInfo() map[HashAlgorithm]string {
	return map[HashAlgorithm]string{
		AlgorithmAverage:    "Fast general-purpose hashing, good for most images",
		AlgorithmDifference: "Excellent for screenshots and UI elements, detects mirrored images",
		AlgorithmPerception: "Best for photographs, robust against compression and scaling",
		AlgorithmWavelet:    "High precision for small images and detailed graphics",
		AlgorithmHybrid:     "Combines multiple algorithms for maximum accuracy",
	}
}

// UpdateConfig updates the hash manager configuration
func (m *HashManager) UpdateConfig(config HashManagerConfig) {
	m.config = config
	m.selector = NewSmartHashSelector(config.DefaultAlgorithm)
}