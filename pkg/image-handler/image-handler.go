package image_handler

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"strings"

	"github.com/szehnder/imagehoarder/pkg/io"
	"github.com/szehnder/imagehoarder/pkg/memory"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

var (
	globalIOOptimizer *io.IOOptimizer
	globalMemoryManager *memory.ImageMemoryManager
)

// Initialize optimizers
func init() {
	globalIOOptimizer = io.NewIOOptimizer(io.DefaultIOConfig())
	globalMemoryManager = memory.NewImageMemoryManager(512) // 512MB limit
}

func LoadImage(path string) (image.Image, error) {
	return LoadImageOptimized(path, false)
}

// LoadImageOptimized loads an image with performance optimizations
func LoadImageOptimized(path string, useOptimizations bool) (image.Image, error) {
	// Handle Docker container file access
	// If running in Docker, the host filesystem is mounted at /host
	// Check if we're in a container and need to adjust the path
	adjustedPath := path
	if _, err := os.Stat("/host"); err == nil {
		// We're in a container with host filesystem mounted
		// If the path doesn't already start with /host, prepend it
		if !strings.HasPrefix(path, "/host") {
			adjustedPath = "/host" + path
		}
	}

	if useOptimizations {
		return loadImageWithOptimizations(adjustedPath)
	}

	// Legacy loading method
	imgFile, err := os.Open(adjustedPath)
	if err != nil {
		return nil, err
	}
	defer imgFile.Close()

	img, _, err := image.Decode(imgFile)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// loadImageWithOptimizations uses optimized I/O and memory management
func loadImageWithOptimizations(path string) (image.Image, error) {
	// Get file info for memory estimation
	fileInfo, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	fileSize := fileInfo.Size()

	// Estimate memory needed (file size * 4 for RGBA decoding)
	estimatedMemory := fileSize * 4

	// Allocate memory through memory manager
	buffer, err := globalMemoryManager.AllocateForImage(estimatedMemory)
	if err != nil {
		return nil, fmt.Errorf("memory allocation failed: %w", err)
	}
	defer globalMemoryManager.ReleaseForImage(buffer, estimatedMemory)

	// Read file using optimized I/O
	data, err := globalIOOptimizer.OptimizedRead(path)
	if err != nil {
		return nil, fmt.Errorf("optimized read failed: %w", err)
	}

	// Decode image from memory
	reader := bytes.NewReader(data)
	img, _, err := image.Decode(reader)
	if err != nil {
		return nil, fmt.Errorf("image decode failed: %w", err)
	}

	return img, nil
}

// SupportedFormats returns a list of supported image formats
func SupportedFormats() []string {
	return []string{
		".png", ".jpg", ".jpeg", ".gif", ".tiff", ".tif",
		".bmp", ".webp", ".heic", ".heif", ".avif",
	}
}

// IsImageFile checks if a file is a supported image format
func IsImageFile(fi fs.FileInfo) bool {
	if !fi.Mode().IsRegular() {
		return false
	}

	name := strings.ToLower(fi.Name())
	for _, ext := range SupportedFormats() {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

// GetImageFormat determines the format of an image file
func GetImageFormat(filename string) string {
	ext := strings.ToLower(strings.TrimPrefix(strings.ToLower(filename), "."))

	// Normalize common variations
	switch ext {
	case "jpg":
		return "jpeg"
	case "tif":
		return "tiff"
	case "heif":
		return "heic"
	default:
		return ext
	}
}

// IsRawFormat checks if the file is a camera RAW format
func IsRawFormat(filename string) bool {
	rawFormats := []string{
		".cr2", ".cr3", ".nef", ".arw", ".dng", ".raf",
		".orf", ".rw2", ".pef", ".srw", ".x3f",
	}

	name := strings.ToLower(filename)
	for _, format := range rawFormats {
		if strings.HasSuffix(name, format) {
			return true
		}
	}
	return false
}

// LoadImageWithFormat attempts to load an image and returns both the image and detected format
func LoadImageWithFormat(path string) (image.Image, string, error) {
	img, err := LoadImage(path)
	if err != nil {
		return nil, "", err
	}

	format := GetImageFormat(path)
	return img, format, nil
}

// ValidateImageFile performs comprehensive validation of an image file
func ValidateImageFile(path string) error {
	// Check if file exists
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("file does not exist: %w", err)
	}

	// Check if it's a regular file
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}

	// Check if it has a supported extension
	if !IsImageFile(info) {
		return fmt.Errorf("unsupported image format: %s", path)
	}

	// Try to load the image to verify it's valid
	_, err = LoadImage(path)
	if err != nil {
		return fmt.Errorf("invalid image file: %w", err)
	}

	return nil
}

// GetIOOptimizer returns the global I/O optimizer for external use
func GetIOOptimizer() *io.IOOptimizer {
	return globalIOOptimizer
}

// GetMemoryManager returns the global memory manager for external use
func GetMemoryManager() *memory.ImageMemoryManager {
	return globalMemoryManager
}

// ConfigureOptimizations allows customization of optimization settings
func ConfigureOptimizations(ioConfig io.IOConfig, maxMemoryMB int) {
	globalIOOptimizer = io.NewIOOptimizer(ioConfig)
	globalMemoryManager = memory.NewImageMemoryManager(maxMemoryMB)
}

// StreamingImageProcessor processes images in chunks to minimize memory usage
type StreamingImageProcessor struct {
	memoryManager *memory.ImageMemoryManager
	ioOptimizer   *io.IOOptimizer
	chunkSize     int
}

// NewStreamingImageProcessor creates a new streaming processor
func NewStreamingImageProcessor(maxMemoryMB int, chunkSizeKB int) *StreamingImageProcessor {
	return &StreamingImageProcessor{
		memoryManager: memory.NewImageMemoryManager(maxMemoryMB),
		ioOptimizer:   io.NewIOOptimizer(io.DefaultIOConfig()),
		chunkSize:     chunkSizeKB * 1024,
	}
}

// ProcessInChunks processes an image file in chunks
func (sip *StreamingImageProcessor) ProcessInChunks(path string, processor func([]byte) error) error {
	// Read file data
	data, err := sip.ioOptimizer.OptimizedRead(path)
	if err != nil {
		return err
	}

	// Process in chunks
	for i := 0; i < len(data); i += sip.chunkSize {
		end := i + sip.chunkSize
		if end > len(data) {
			end = len(data)
		}

		chunk := data[i:end]
		if err := processor(chunk); err != nil {
			return err
		}
	}

	return nil
}

// GetOptimizationStats returns performance statistics
func GetOptimizationStats() (io.IOStats, memory.MemoryUsage) {
	ioStats := globalIOOptimizer.GetStats()
	memoryUsage := globalMemoryManager.GetMemoryUsage()
	return ioStats, memoryUsage
}
