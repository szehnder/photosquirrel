package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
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
	return "image_processing"
}

func (t *ExifProcessingTask) Priority() int {
	return 70 // Lower priority than hash processing
}

func (t *ExifProcessingTask) MaxRetries() int {
	return 2
}

func (t *ExifProcessingTask) Marshal() ([]byte, error) {
	return json.Marshal(t)
}

func (t *ExifProcessingTask) Unmarshal(data []byte) error {
	return json.Unmarshal(data, t)
}

func (t *ExifProcessingTask) Execute(ctx context.Context) error {
	if t.db == nil {
		return fmt.Errorf("database not injected")
	}

	// Extract EXIF data
	exifData, err := t.extractEXIFData(t.FilePath)
	if err != nil {
		return t.updateImageFileWithError(fmt.Sprintf("failed to extract EXIF: %v", err))
	}

	// Extract image dimensions
	width, height, err := t.extractImageDimensions(t.FilePath)
	if err != nil {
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

	return fmt.Errorf(errorMsg)
}

// SetDependencies injects the required dependencies
func (t *ExifProcessingTask) SetDependencies(db *gorm.DB, conf config.AppConfig) {
	t.db = db
	t.conf = conf
}

// Factory function for dependency injection
func ExifProcessingTaskFactory(db *gorm.DB, conf config.AppConfig) queue.TaskFactory {
	return func() queue.Task {
		task := &ExifProcessingTask{}
		task.SetDependencies(db, conf)
		return task
	}
}