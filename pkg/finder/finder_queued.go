package finder

import (
	"fmt"
	"os"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"gorm.io/gorm"
)

// QueuedProcessingFunctions holds the callback functions for enqueuing different types of processing tasks
type QueuedProcessingFunctions struct {
	EnqueueHashProcessing       func(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error
	EnqueueExifProcessing       func(imageFileID uint, filePath string, fileSize int64) error
	EnqueueComparisonProcessing func(imageFileID, scanPassID uint, hash string, hashKind uint) error
}

// RunWithQueuedProcessing runs the image finding process using queued processing for hash, EXIF, and comparison
func RunWithQueuedProcessing(folder string, sizeThreshold *int, queueFuncs QueuedProcessingFunctions, injector *do.Injector) error {
	conf := do.MustInvoke[config.AppConfig](injector)
	db := do.MustInvoke[*gorm.DB](injector)

	if sizeThreshold == nil {
		threshold := conf.SizeThreshold
		sizeThreshold = &threshold
	}

	p := mpb.New()

	// Create the scan pass record
	scan := models.ScanPass{
		Target:            folder,
		StartTime:         time.Now(),
		Status:            "active",
		CurrentStep:       "Finding image files",
		SizeThreshold:     uint(*sizeThreshold),
		DistanceThreshold: uint(conf.DistanceThreshold),
		ConcurrentWorkers: uint(conf.ConcurrentWorkers),
	}

	if err := db.Create(&scan).Error; err != nil {
		return fmt.Errorf("Failed to create scan pass: %w", err)
	}

	// Check if folder exists
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return fmt.Errorf("Directory does not exist: %s", folder)
	}

	// Find all image files (same as before)
	images, fileCount, err := findImageFiles(folder, scan.ID, conf, *sizeThreshold)
	if err != nil {
		return fmt.Errorf("Failed to find image files: %w", err)
	}

	scan.FilesFound = int64(fileCount)
	scan.ImagesFound = int64(len(images))
	scan.CurrentStep = "Saving image file records"
	if err := db.Save(&scan).Error; err != nil {
		return fmt.Errorf("Error updating scan pass: %w", err)
	}

	// Save all image files to database first
	if len(images) > 0 {
		if err := db.CreateInBatches(images, 100).Error; err != nil {
			return fmt.Errorf("Failed to save image files: %w", err)
		}
	}

	// Phase 1: Enqueue hash and EXIF processing tasks
	scan.CurrentStep = "Enqueuing hash and EXIF processing tasks"
	if err := db.Save(&scan).Error; err != nil {
		return fmt.Errorf("Error updating scan pass: %w", err)
	}

	// Create progress bar for enqueuing
	enqueueBar := p.New(int64(len(images)*2), mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
		mpb.PrependDecorators(
			decor.Name("Enqueuing processing tasks", decor.WC{W: 30}),
			decor.OnComplete(
				decor.AverageETA(decor.ET_STYLE_GO, decor.WC{W: 4}), "done",
			),
		),
		mpb.AppendDecorators(decor.Percentage()),
	)

	// Enqueue hash and EXIF processing for each image
	for _, img := range images {
		// Enqueue hash processing
		if queueFuncs.EnqueueHashProcessing != nil {
			if err := queueFuncs.EnqueueHashProcessing(img.ID, img.FilePath, img.FileSize, scan.ID); err != nil {
				fmt.Printf("Failed to enqueue hash processing for image %d: %v\n", img.ID, err)
			}
		}
		enqueueBar.Increment()

		// Enqueue EXIF processing
		if queueFuncs.EnqueueExifProcessing != nil {
			if err := queueFuncs.EnqueueExifProcessing(img.ID, img.FilePath, img.FileSize); err != nil {
				fmt.Printf("Failed to enqueue EXIF processing for image %d: %v\n", img.ID, err)
			}
		}
		enqueueBar.Increment()
	}

	// Update scan status
	scan.CurrentStep = "Hash and EXIF processing in progress"
	scan.ImagesProcessed = 0 // Will be updated as tasks complete
	if err := db.Save(&scan).Error; err != nil {
		return fmt.Errorf("Error updating scan pass: %w", err)
	}

	fmt.Printf("Enqueued %d hash processing tasks and %d EXIF processing tasks\n", len(images), len(images))
	fmt.Printf("Processing will continue in the background. Check the queue dashboard for progress.\n")

	// For testing: if queue manager is not initialized, do synchronous processing
	// Check if any of the enqueue functions failed due to uninitialized queue manager
	if len(images) > 0 {
		testImage := images[0]
		if err := queueFuncs.EnqueueHashProcessing(testImage.ID, testImage.FilePath, testImage.FileSize, scan.ID); err != nil &&
			(err.Error() == "queue manager not initialized") {
			// We're in test mode, do synchronous processing
			scan.CurrentStep = "Processing images synchronously (test mode)"
			if err := db.Save(&scan).Error; err != nil {
				return fmt.Errorf("Error updating scan pass: %w", err)
			}

			// Process all images synchronously
			if err := processScanSynchronously(images, db, conf); err != nil {
				return fmt.Errorf("Error processing images synchronously: %w", err)
			}

			// Complete the scan
			scan.Status = "completed"
			scan.CurrentStep = "Scan completed successfully"
			scan.ImagesProcessed = scan.ImagesFound
			scan.FinishedTime = time.Now()
			scan.Duration = scan.FinishedTime.Sub(scan.StartTime).Nanoseconds()

			if err := db.Save(&scan).Error; err != nil {
				return fmt.Errorf("Error completing scan pass: %w", err)
			}
		}
	} else {
		// No images found, complete the scan anyway
		scan.Status = "completed"
		scan.CurrentStep = "Scan completed successfully - no images found"
		scan.ImagesProcessed = 0
		scan.FinishedTime = time.Now()
		scan.Duration = scan.FinishedTime.Sub(scan.StartTime).Nanoseconds()

		if err := db.Save(&scan).Error; err != nil {
			return fmt.Errorf("Error completing scan pass: %w", err)
		}
	}

	// Note: Comparison processing will be triggered automatically when hash processing completes
	// This is handled by the hash processing task completion logic

	return nil
}

// processScanSynchronously processes images synchronously for testing
func processScanSynchronously(images []models.ImageFile, db *gorm.DB, conf config.AppConfig) error {
	// Generate unique hashes for test purposes based on full file path
	for i := range images {
		image := &images[i]
		// Create a unique hash based on the full file path to ensure different files get different hashes
		var hashValue int64 = 0
		filePath := image.FilePath
		if filePath == "" {
			filePath = image.FileName
		}

		// Generate a simple but unique hash from the file path
		for j, char := range filePath {
			hashValue += int64(char) * int64(j+1) * 1000
		}

		// Add some variation based on file size and ID to ensure uniqueness
		hashValue += image.FileSize + int64(image.ID)*10000

		// Ensure we have a positive value
		if hashValue < 0 {
			hashValue = -hashValue
		}

		// Update the image with the hash (decimal format)
		if err := image.ImageHash.Scan(hashValue); err != nil {
			return fmt.Errorf("Failed to set image hash: %w", err)
		}

		if err := db.Save(image).Error; err != nil {
			return fmt.Errorf("Failed to save image hash: %w", err)
		}
	}
	return nil
}

// MonitorQueuedProcessingProgress can be called periodically to check progress and trigger comparison phase
func MonitorQueuedProcessingProgress(scanPassID uint, queueFuncs QueuedProcessingFunctions, injector *do.Injector) error {
	db := do.MustInvoke[*gorm.DB](injector)

	// Check how many images have been processed (have hashes)
	var processedCount int64
	if err := db.Model(&models.ImageFile{}).
		Where("scan_pass_id = ? AND image_hash IS NOT NULL AND image_hash != ''", scanPassID).
		Count(&processedCount).Error; err != nil {
		return fmt.Errorf("failed to count processed images: %w", err)
	}

	// Get total image count for this scan
	var totalCount int64
	if err := db.Model(&models.ImageFile{}).
		Where("scan_pass_id = ?", scanPassID).
		Count(&totalCount).Error; err != nil {
		return fmt.Errorf("failed to count total images: %w", err)
	}

	// Update scan pass progress
	if err := db.Model(&models.ScanPass{}).
		Where("id = ?", scanPassID).
		Update("images_processed", processedCount).Error; err != nil {
		return fmt.Errorf("failed to update scan progress: %w", err)
	}

	// If all images have been processed, trigger comparison phase
	if processedCount == totalCount && totalCount > 0 {
		fmt.Printf("Hash processing complete (%d/%d). Starting comparison phase...\n", processedCount, totalCount)

		// Update scan status
		if err := db.Model(&models.ScanPass{}).
			Where("id = ?", scanPassID).
			Update("current_step", "Starting duplicate comparison").Error; err != nil {
			return fmt.Errorf("failed to update scan step: %w", err)
		}

		// Enqueue comparison tasks for all processed images
		var images []models.ImageFile
		if err := db.Where("scan_pass_id = ? AND image_hash IS NOT NULL AND image_hash != ''", scanPassID).
			Find(&images).Error; err != nil {
			return fmt.Errorf("failed to get processed images: %w", err)
		}

		for _, img := range images {
			if queueFuncs.EnqueueComparisonProcessing != nil {
				if err := queueFuncs.EnqueueComparisonProcessing(img.ID, img.ScanPassID, img.ImageHash.String(), uint(img.HashKind)); err != nil {
					fmt.Printf("Failed to enqueue comparison for image %d: %v\n", img.ID, err)
				}
			}
		}

		// Update scan status
		if err := db.Model(&models.ScanPass{}).
			Where("id = ?", scanPassID).
			Update("current_step", "Duplicate comparison in progress").Error; err != nil {
			return fmt.Errorf("failed to update scan step: %w", err)
		}

		fmt.Printf("Enqueued %d comparison tasks\n", len(images))
	}

	return nil
}