package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/corona10/goimagehash"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/hasher"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/queue"
	"gorm.io/gorm"
)

// ScanCompletionOrchestrator manages scan completion notifications using channels
type ScanCompletionOrchestrator struct {
	notifications chan uint // Channel for task completion notifications
	db            *gorm.DB
	callback      func(scanPassID uint)
	done          chan struct{}
	// Track expected and completed tasks per scan
	scanTasks map[uint]*scanTaskTracker
}

// scanTaskTracker tracks task completion for a scan
type scanTaskTracker struct {
	expectedTasks  int
	completedTasks int
	triggered      bool
}

var globalOrchestrator *ScanCompletionOrchestrator

// InitScanOrchestrator initializes the global orchestrator
func InitScanOrchestrator(db *gorm.DB, callback func(scanPassID uint)) {
	if globalOrchestrator != nil {
		log.Printf("INFO: ScanOrchestrator already initialized, skipping")
		return // Already initialized
	}

	log.Printf("INFO: Initializing ScanCompletionOrchestrator")
	globalOrchestrator = &ScanCompletionOrchestrator{
		notifications: make(chan uint, 100), // Buffered channel
		db:            db,
		callback:      callback,
		done:          make(chan struct{}),
		scanTasks:     make(map[uint]*scanTaskTracker),
	}

	// Start orchestrator goroutine
	go globalOrchestrator.run()
	log.Printf("INFO: ScanCompletionOrchestrator started successfully")
}

// run processes completion notifications sequentially
func (o *ScanCompletionOrchestrator) run() {
	for {
		select {
		case scanPassID := <-o.notifications:
			tracker, exists := o.scanTasks[scanPassID]
			if !exists {
				// No tracking for this scan yet, skip
				continue
			}

			// Skip if we've already triggered for this scan
			if tracker.triggered {
				continue
			}

			// Check if all tasks are complete
			if tracker.completedTasks >= tracker.expectedTasks {
				log.Printf("Orchestrator: Scan %d complete (%d/%d tasks), triggering comparison",
					scanPassID, tracker.completedTasks, tracker.expectedTasks)
				tracker.triggered = true
				o.callback(scanPassID)
			} else {
				log.Printf("Orchestrator: Scan %d progress: %d/%d tasks completed",
					scanPassID, tracker.completedTasks, tracker.expectedTasks)
			}

		case <-o.done:
			return
		}
	}
}

// RegisterScan registers the expected number of hash tasks for a scan
func (o *ScanCompletionOrchestrator) RegisterScan(scanPassID uint, expectedTasks int) {
	if o == nil {
		return
	}
	o.scanTasks[scanPassID] = &scanTaskTracker{
		expectedTasks:  expectedTasks,
		completedTasks: 0,
		triggered:      false,
	}
	log.Printf("Orchestrator: Registered scan %d with %d expected hash tasks", scanPassID, expectedTasks)
}

// NotifyHashComplete notifies the orchestrator that a hash task completed
func (o *ScanCompletionOrchestrator) NotifyHashComplete(scanPassID uint) {
	if o == nil {
		return
	}

	tracker, exists := o.scanTasks[scanPassID]
	if !exists {
		// No tracking for this scan, skip
		return
	}

	tracker.completedTasks++

	select {
	case o.notifications <- scanPassID:
		// Notification sent
	default:
		// Channel full, skip (we'll check again on next hash completion)
	}
}

// Stop shuts down the orchestrator
func (o *ScanCompletionOrchestrator) Stop() {
	close(o.done)
}

// RegisterScanWithOrchestrator is a public wrapper to register a scan
func RegisterScanWithOrchestrator(scanPassID uint, expectedTasks int) {
	if globalOrchestrator != nil {
		globalOrchestrator.RegisterScan(scanPassID, expectedTasks)
	}
}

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
	return "hash_processing"
}

func (t *HashProcessingTask) Priority() int {
	return 80 // Higher priority than comparison
}

func (t *HashProcessingTask) MaxRetries() int {
	return 5 // Increased retries for better fault tolerance
}

func (t *HashProcessingTask) Marshal() ([]byte, error) {
	return json.Marshal(t)
}

func (t *HashProcessingTask) Unmarshal(data []byte) error {
	return json.Unmarshal(data, t)
}

func (t *HashProcessingTask) Execute(ctx context.Context) error {
	log.Printf("DEBUG: Executing hash processing task %s for image %d (file: %s, size: %d bytes)",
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

	// Load and hash the image using optimized loading for large files
	useOptimizations := t.FileSize > 1024*1024
	log.Printf("DEBUG: Loading image %s (optimized: %v)", t.FilePath, useOptimizations)

	img, err := t.loadImageWithTimeout(ctx, useOptimizations)
	if err != nil {
		log.Printf("ERROR: Failed to load image for task %s: %v", t.TaskID, err)
		return t.updateImageFileWithError(fmt.Sprintf("failed to load image: %v", err))
	}

	// Check context cancellation after image loading
	select {
	case <-ctx.Done():
		log.Printf("DEBUG: Task %s cancelled after image loading", t.TaskID)
		return ctx.Err()
	default:
	}

	// Generate hash using the advanced hashing system
	log.Printf("DEBUG: Computing hash for image %d", t.ImageFileID)
	hashManager := hasher.NewHashManager(t.conf)
	hash, err := t.computeHashWithTimeout(ctx, hashManager, img)
	if err != nil {
		log.Printf("ERROR: Failed to compute hash for task %s: %v", t.TaskID, err)
		return t.updateImageFileWithError(fmt.Sprintf("failed to compute hash: %v", err))
	}

	// Update the image file with the hash (store as string to avoid constraint issues)
	hashValue := hash.GetHash()
	result := t.db.Model(&models.ImageFile{}).
		Where("id = ?", t.ImageFileID).
		Updates(map[string]interface{}{
			"image_hash": fmt.Sprintf("%d", hashValue), // Store as string
			"hash_kind":  hash.GetKind(),
			"hash_error": nil,
		})

	if result.Error != nil {
		log.Printf("ERROR: Failed to update image file hash for task %s: %v", t.TaskID, result.Error)
		return fmt.Errorf("failed to update image file hash: %w", result.Error)
	}

	log.Printf("SUCCESS: Hash processing completed for task %s, image %d", t.TaskID, t.ImageFileID)

	// Notify orchestrator that a hash was completed
	if globalOrchestrator != nil {
		log.Printf("DEBUG: Notifying orchestrator for scan %d", t.ScanPassID)
		globalOrchestrator.NotifyHashComplete(t.ScanPassID)
	} else {
		log.Printf("WARNING: globalOrchestrator is nil! Cannot notify completion for scan %d", t.ScanPassID)
	}

	return nil
}

func (t *HashProcessingTask) updateImageFileWithError(errorMsg string) error {
	result := t.db.Model(&models.ImageFile{}).
		Where("id = ?", t.ImageFileID).
		Update("hash_error", errorMsg)

	if result.Error != nil {
		return fmt.Errorf("failed to update image file hash error: %w", result.Error)
	}

	return fmt.Errorf("%s", errorMsg)
}

// SetDependencies injects the required dependencies
func (t *HashProcessingTask) SetDependencies(db *gorm.DB, conf config.AppConfig) {
	t.db = db
	t.conf = conf
}

// Note: Scan completion is now handled by ScanCompletionOrchestrator using channels
// No callback needed here - tasks just notify the orchestrator when they complete

// validateFile checks if the file exists and is accessible
func (t *HashProcessingTask) validateFile() error {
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

// loadImageWithTimeout loads an image with a timeout and context cancellation support
func (t *HashProcessingTask) loadImageWithTimeout(ctx context.Context, useOptimizations bool) (image.Image, error) {
	type result struct {
		img image.Image
		err error
	}

	resultChan := make(chan result, 1)

	go func() {
		img, err := image_handler.LoadImageOptimized(t.FilePath, useOptimizations)
		resultChan <- result{img: img, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("image loading cancelled: %v", ctx.Err())
	case res := <-resultChan:
		return res.img, res.err
	case <-time.After(2 * time.Minute): // Hard timeout for image loading
		return nil, fmt.Errorf("image loading timed out after 2 minutes")
	}
}

// computeHashWithTimeout computes hash with timeout and context cancellation support
func (t *HashProcessingTask) computeHashWithTimeout(ctx context.Context, hashManager *hasher.HashManager, img image.Image) (*goimagehash.ImageHash, error) {
	type result struct {
		hash *goimagehash.ImageHash
		err  error
	}

	resultChan := make(chan result, 1)

	go func() {
		hash, err := hashManager.ComputeHash(img, t.FilePath, t.FileSize)
		resultChan <- result{hash: hash, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("hash computation cancelled: %v", ctx.Err())
	case res := <-resultChan:
		return res.hash, res.err
	case <-time.After(1 * time.Minute): // Hard timeout for hash computation
		return nil, fmt.Errorf("hash computation timed out after 1 minute")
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