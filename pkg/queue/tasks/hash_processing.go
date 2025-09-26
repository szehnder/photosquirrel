package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/hasher"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/queue"
	"gorm.io/gorm"
)

// HashProcessingTask represents a task for processing image hashes
type HashProcessingTask struct {
	TaskID      string `json:"task_id"`
	ImageFileID uint   `json:"image_file_id"`
	FilePath    string `json:"file_path"`
	FileSize    int64  `json:"file_size"`
	ScanPassID  uint   `json:"scan_pass_id"`
	retryCount  int

	// Dependencies (injected at runtime)
	db   *gorm.DB        `json:"-"`
	conf config.AppConfig `json:"-"`
	// Callback to trigger comparison when all hashes are complete
	triggerComparisonCallback func(scanPassID uint) `json:"-"`
}

func NewHashProcessingTask(imageFileID uint, filePath string, fileSize int64, scanPassID uint) *HashProcessingTask {
	return &HashProcessingTask{
		TaskID:      fmt.Sprintf("hash_%d_%d", imageFileID, time.Now().UnixNano()),
		ImageFileID: imageFileID,
		FilePath:    filePath,
		FileSize:    fileSize,
		ScanPassID:  scanPassID,
	}
}

// Task interface implementation
func (t *HashProcessingTask) ID() string {
	return t.TaskID
}

func (t *HashProcessingTask) Type() string {
	return "hash_processing"
}

func (t *HashProcessingTask) QueueName() string {
	return "image_processing"
}

func (t *HashProcessingTask) Priority() int {
	return 80 // Higher priority than comparison
}

func (t *HashProcessingTask) MaxRetries() int {
	return 2
}

func (t *HashProcessingTask) Marshal() ([]byte, error) {
	return json.Marshal(t)
}

func (t *HashProcessingTask) Unmarshal(data []byte) error {
	return json.Unmarshal(data, t)
}

func (t *HashProcessingTask) Execute(ctx context.Context) error {
	log.Printf("DEBUG: Executing hash processing task %s for image %d", t.TaskID, t.ImageFileID)

	if t.db == nil {
		log.Printf("ERROR: database not injected for task %s", t.TaskID)
		return fmt.Errorf("database not injected")
	}

	// Load and hash the image using optimized loading for large files
	useOptimizations := t.FileSize > 1024*1024
	img, err := image_handler.LoadImageOptimized(t.FilePath, useOptimizations)
	if err != nil {
		return t.updateImageFileWithError(fmt.Sprintf("failed to load image: %v", err))
	}

	// Generate hash using the advanced hashing system
	hashManager := hasher.NewHashManager(t.conf)
	hash, err := hashManager.ComputeHash(img, t.FilePath, t.FileSize)
	if err != nil {
		return t.updateImageFileWithError(fmt.Sprintf("failed to compute hash: %v", err))
	}

	// Update the image file with the hash
	imageHash := decimal.New(int64(hash.GetHash()), 0)
	result := t.db.Model(&models.ImageFile{}).
		Where("id = ?", t.ImageFileID).
		Updates(map[string]interface{}{
			"image_hash": imageHash,
			"hash_kind":  hash.GetKind(),
			"hash_error": nil,
		})

	if result.Error != nil {
		log.Printf("ERROR: Failed to update image file hash for task %s: %v", t.TaskID, result.Error)
		return fmt.Errorf("failed to update image file hash: %w", result.Error)
	}

	log.Printf("SUCCESS: Hash processing completed for task %s, image %d", t.TaskID, t.ImageFileID)

	// Check if this was the last image to be processed for this scan pass
	// If so, trigger comparison tasks
	go t.checkAndTriggerComparison()

	return nil
}

func (t *HashProcessingTask) updateImageFileWithError(errorMsg string) error {
	result := t.db.Model(&models.ImageFile{}).
		Where("id = ?", t.ImageFileID).
		Update("hash_error", errorMsg)

	if result.Error != nil {
		return fmt.Errorf("failed to update image file hash error: %w", result.Error)
	}

	return fmt.Errorf(errorMsg)
}

// SetDependencies injects the required dependencies
func (t *HashProcessingTask) SetDependencies(db *gorm.DB, conf config.AppConfig) {
	t.db = db
	t.conf = conf
}

// SetTriggerComparisonCallback sets the callback function to trigger comparison tasks
func (t *HashProcessingTask) SetTriggerComparisonCallback(callback func(scanPassID uint)) {
	t.triggerComparisonCallback = callback
}

// checkAndTriggerComparison checks if all images in the scan pass have been hashed
// and triggers comparison tasks if so
func (t *HashProcessingTask) checkAndTriggerComparison() {
	if t.db == nil || t.triggerComparisonCallback == nil {
		return
	}

	// Count total images for this scan pass
	var totalImages int64
	if err := t.db.Model(&models.ImageFile{}).
		Where("scan_pass_id = ?", t.ScanPassID).
		Count(&totalImages).Error; err != nil {
		fmt.Printf("Error counting total images for scan %d: %v\n", t.ScanPassID, err)
		return
	}

	// Count images with hashes (successfully processed)
	var processedImages int64
	if err := t.db.Model(&models.ImageFile{}).
		Where("scan_pass_id = ? AND image_hash IS NOT NULL AND image_hash != ''", t.ScanPassID).
		Count(&processedImages).Error; err != nil {
		fmt.Printf("Error counting processed images for scan %d: %v\n", t.ScanPassID, err)
		return
	}

	// Update scan pass progress
	t.db.Model(&models.ScanPass{}).
		Where("id = ?", t.ScanPassID).
		Update("images_processed", processedImages)

	// If all images have been processed, trigger comparison phase
	if processedImages >= totalImages && totalImages > 0 {
		fmt.Printf("Hash processing complete for scan %d (%d/%d). Triggering comparison phase...\n",
			t.ScanPassID, processedImages, totalImages)

		// Update scan status
		t.db.Model(&models.ScanPass{}).
			Where("id = ?", t.ScanPassID).
			Update("current_step", "Starting duplicate comparison")

		// Trigger comparison tasks
		t.triggerComparisonCallback(t.ScanPassID)
	}
}

// Factory function for dependency injection
func HashProcessingTaskFactory(db *gorm.DB, conf config.AppConfig) queue.TaskFactory {
	return func() queue.Task {
		task := &HashProcessingTask{}
		task.SetDependencies(db, conf)
		return task
	}
}