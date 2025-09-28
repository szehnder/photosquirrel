package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/szehnder/imagehoarder/pkg/config"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/queue"
	"gorm.io/gorm"
)

// ExifProcessingTask represents a task for processing image EXIF data
type ExifProcessingTask struct {
	TaskID      string `json:"task_id"`
	ImageFileID uint   `json:"image_file_id"`
	FilePath    string `json:"file_path"`
	FileSize    int64  `json:"file_size"`
	retryCount  int

	// Dependencies (injected at runtime)
	db   *gorm.DB        `json:"-"`
	conf config.AppConfig `json:"-"`
}

func NewExifProcessingTask(imageFileID uint, filePath string, fileSize int64) *ExifProcessingTask {
	return &ExifProcessingTask{
		TaskID:      fmt.Sprintf("exif_%d_%d", imageFileID, time.Now().UnixNano()),
		ImageFileID: imageFileID,
		FilePath:    filePath,
		FileSize:    fileSize,
	}
}

// Task interface implementation
func (t *ExifProcessingTask) ID() string {
	return t.TaskID
}

func (t *ExifProcessingTask) Type() string {
	return "exif_processing"
}

func (t *ExifProcessingTask) QueueName() string {
	return "exif_processing"
}

func (t *ExifProcessingTask) Priority() int {
	return 70 // Lower priority than hash processing
}

func (t *ExifProcessingTask) MaxRetries() int {
	return 5 // Increased retries for better fault tolerance
}

func (t *ExifProcessingTask) Marshal() ([]byte, error) {
	return json.Marshal(t)
}

func (t *ExifProcessingTask) Unmarshal(data []byte) error {
	return json.Unmarshal(data, t)
}

func (t *ExifProcessingTask) Execute(ctx context.Context) error {
	log.Printf("DEBUG: Executing EXIF processing task %s for image %d (file: %s, size: %d bytes)",
		t.TaskID, t.ImageFileID, t.FilePath, t.FileSize)

	if t.db == nil {
		log.Printf("ERROR: database not injected for task %s", t.TaskID)
		return fmt.Errorf("database not injected")
	}

	// Check context cancellation before starting
	select {
	case <-ctx.Done():
		log.Printf("DEBUG: Task %s cancelled before processing", t.TaskID)
		return ctx.Err()
	default:
	}

	// Validate file exists and is accessible
	if err := t.validateFile(); err != nil {
		log.Printf("ERROR: File validation failed for task %s: %v", t.TaskID, err)
		return t.updateImageFileWithError(fmt.Sprintf("file validation failed: %v", err))
	}

	// Extract EXIF data with timeout
	log.Printf("DEBUG: Extracting EXIF data from %s", t.FilePath)
	exifData, err := t.extractEXIFDataWithTimeout(ctx, t.FilePath)
	if err != nil {
		log.Printf("ERROR: Failed to extract EXIF for task %s: %v", t.TaskID, err)
		return t.updateImageFileWithError(fmt.Sprintf("failed to extract EXIF: %v", err))
	}

	// Check context cancellation after EXIF extraction
	select {
	case <-ctx.Done():
		log.Printf("DEBUG: Task %s cancelled after EXIF extraction", t.TaskID)
		return ctx.Err()
	default:
	}

	// Extract image dimensions with timeout
	log.Printf("DEBUG: Extracting dimensions for image %d", t.ImageFileID)
	width, height, err := t.extractImageDimensionsWithTimeout(ctx, t.FilePath)
	if err != nil {
		log.Printf("ERROR: Failed to extract dimensions for task %s: %v", t.TaskID, err)
		return t.updateImageFileWithError(fmt.Sprintf("failed to extract dimensions: %v", err))
	}

	// Update the image file with EXIF data and dimensions
	updates := map[string]interface{}{
		"exif_data":  exifData,
		"width":      width,
		"height":     height,
		"exif_error": nil,
	}

	result := t.db.Model(&models.ImageFile{}).
		Where("id = ?", t.ImageFileID).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("failed to update image file EXIF: %w", result.Error)
	}

	return nil
}

func (t *ExifProcessingTask) extractEXIFData(path string) ([]byte, error) {
	// Handle Docker container file access
	adjustedPath := path
	if _, err := os.Stat("/host"); err == nil {
		// We're in a container with host filesystem mounted
		if !strings.HasPrefix(path, "/host") {
			adjustedPath = "/host" + path
		}
	}

	imageFile, err := os.Open(adjustedPath)
	if err != nil {
		return nil, err
	}
	defer imageFile.Close()

	x, err := exif.Decode(imageFile)
	if err != nil {
		// Handle common EXIF errors gracefully
		if err.Error() == "EOF" {
			// File has no EXIF data or is truncated - not an error
			log.Printf("DEBUG: No EXIF data found in %s", path)
			return []byte("{}"), nil // Return empty JSON object
		}
		if strings.Contains(err.Error(), "short read") || strings.Contains(err.Error(), "unexpected EOF") {
			// Corrupt or incomplete EXIF data
			log.Printf("DEBUG: Corrupt EXIF data in %s: %v", path, err)
			return []byte("{}"), nil // Return empty JSON object
		}
		return nil, err
	}
	return x.MarshalJSON()
}

func (t *ExifProcessingTask) extractImageDimensions(path string) (int, int, error) {
	// Use optimized image loading for files larger than 1MB
	useOptimizations := t.FileSize > 1024*1024
	img, err := image_handler.LoadImageOptimized(path, useOptimizations)
	if err != nil {
		return 0, 0, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	return width, height, nil
}

func (t *ExifProcessingTask) updateImageFileWithError(errorMsg string) error {
	result := t.db.Model(&models.ImageFile{}).
		Where("id = ?", t.ImageFileID).
		Update("exif_error", errorMsg)

	if result.Error != nil {
		return fmt.Errorf("failed to update image file EXIF error: %w", result.Error)
	}

	return fmt.Errorf("%s", errorMsg)
}

// SetDependencies injects the required dependencies
func (t *ExifProcessingTask) SetDependencies(db *gorm.DB, conf config.AppConfig) {
	t.db = db
	t.conf = conf
}

// validateFile checks if the file exists and is accessible
func (t *ExifProcessingTask) validateFile() error {
	// Check if file exists
	info, err := os.Stat(t.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", t.FilePath)
		}
		return fmt.Errorf("cannot access file %s: %v", t.FilePath, err)
	}

	// Check if it's a regular file
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", t.FilePath)
	}

	// Check if it's an image file by extension
	ext := strings.ToLower(filepath.Ext(t.FilePath))
	supportedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".tif", ".webp"}
	for _, supportedExt := range supportedExts {
		if ext == supportedExt {
			return nil // Valid image extension
		}
	}

	return fmt.Errorf("unsupported image format: %s", ext)
}

// extractEXIFDataWithTimeout extracts EXIF data with timeout and context cancellation support
func (t *ExifProcessingTask) extractEXIFDataWithTimeout(ctx context.Context, path string) ([]byte, error) {
	type result struct {
		data []byte
		err  error
	}

	resultChan := make(chan result, 1)

	go func() {
		data, err := t.extractEXIFData(path)
		resultChan <- result{data: data, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("EXIF extraction cancelled: %v", ctx.Err())
	case res := <-resultChan:
		return res.data, res.err
	case <-time.After(30 * time.Second): // Hard timeout for EXIF extraction
		return nil, fmt.Errorf("EXIF extraction timed out after 30 seconds")
	}
}

// extractImageDimensionsWithTimeout extracts image dimensions with timeout and context cancellation support
func (t *ExifProcessingTask) extractImageDimensionsWithTimeout(ctx context.Context, path string) (int, int, error) {
	type result struct {
		width  int
		height int
		err    error
	}

	resultChan := make(chan result, 1)

	go func() {
		width, height, err := t.extractImageDimensions(path)
		resultChan <- result{width: width, height: height, err: err}
	}()

	select {
	case <-ctx.Done():
		return 0, 0, fmt.Errorf("dimension extraction cancelled: %v", ctx.Err())
	case res := <-resultChan:
		return res.width, res.height, res.err
	case <-time.After(1 * time.Minute): // Hard timeout for dimension extraction
		return 0, 0, fmt.Errorf("dimension extraction timed out after 1 minute")
	}
}

// Factory function for dependency injection
func ExifProcessingTaskFactory(db *gorm.DB, conf config.AppConfig) queue.TaskFactory {
	return func() queue.Task {
		task := &ExifProcessingTask{}
		task.SetDependencies(db, conf)
		return task
	}
}