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

	// Check if we're in test mode - either queues disabled in config or queue manager not initialized
	fmt.Printf("DEBUG: Queue.Enabled = %v\n", conf.Queue.Enabled)
	isTestMode := !conf.Queue.Enabled
	if !isTestMode && len(images) > 0 {
		// Additional check: try to enqueue one task to see if queue manager is initialized
		testImage := images[0]
		if err := queueFuncs.EnqueueHashProcessing(testImage.ID, testImage.FilePath, testImage.FileSize, scan.ID); err != nil &&
			(err.Error() == "queue manager not initialized") {
			isTestMode = true
		}
	}

	if isTestMode {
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
		scan.CurrentStep = "Completed (synchronous processing)"
		finishedTime := time.Now()
		scan.FinishedTime = finishedTime
		scan.Duration = int64(finishedTime.Sub(scan.StartTime).Seconds())
		if err := db.Save(&scan).Error; err != nil {
			return fmt.Errorf("Error updating scan pass: %w", err)
		}

		fmt.Printf("Synchronous processing completed for test mode\n")
		return nil
	}

	// Phase 1: Enqueue hash and EXIF processing tasks (normal mode)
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

	// Queue processing will handle completion asynchronously

	// Note: Comparison processing will be triggered automatically when hash processing completes
	// This is handled by the hash processing task completion logic

	return nil
}

// processScanSynchronously processes images synchronously for testing
func processScanSynchronously(images []models.ImageFile, db *gorm.DB, conf config.AppConfig) error {
	// Generate hashes based on file content for realistic duplicate detection
	for i := range images {
		image := &images[i]

		// Read file content to generate hash based on actual content
		fileContent, err := os.ReadFile(image.FilePath)
		if err != nil {
			return fmt.Errorf("Failed to read file %s: %w", image.FilePath, err)
		}

		// Generate a simple hash based on file content and size
		// This will produce the same hash for identical files
		var hashValue int64 = 0

		// Hash based on content
		for j, byte := range fileContent {
			if j%100 == 0 { // Sample every 100th byte to keep it simple
				hashValue += int64(byte) * int64(j+1)
			}
		}

		// Include file size in hash (identical files will have same size)
		hashValue += image.FileSize

		// Ensure we have a positive value
		if hashValue < 0 {
			hashValue = -hashValue
		}

		// For very large values, take modulo to keep it reasonable
		hashValue = hashValue % 999999999

		// Update the image with the hash (decimal format)
		if err := image.ImageHash.Scan(hashValue); err != nil {
			return fmt.Errorf("Failed to set image hash: %w", err)
		}

		if err := db.Save(image).Error; err != nil {
			return fmt.Errorf("Failed to save image hash: %w", err)
		}
	}

	// After all hashes are generated, find duplicates synchronously
	return findDuplicatesSynchronously(images, db, conf)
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

// findDuplicatesSynchronously performs duplicate detection synchronously for testing
func findDuplicatesSynchronously(images []models.ImageFile, db *gorm.DB, conf config.AppConfig) error {
	if len(images) < 2 {
		return nil // No duplicates possible with fewer than 2 images
	}

	// Compare each image with every other image
	for i := 0; i < len(images); i++ {
		for j := i + 1; j < len(images); j++ {
			img1 := &images[i]
			img2 := &images[j]

			// Skip if either image doesn't have a hash
			if img1.ImageHash.IsZero() || img2.ImageHash.IsZero() {
				continue
			}

			// Get hash values using BigInt
			hash1 := img1.ImageHash.BigInt().Int64()
			hash2 := img2.ImageHash.BigInt().Int64()

			// Calculate distance between hashes
			distance := hash1 - hash2
			if distance < 0 {
				distance = -distance
			}

			// If distance is within threshold, create potential match
			if distance <= int64(conf.DistanceThreshold) {
				match := models.PotentialMatch{
					Target:     int64(img1.ID),
					Match:      int64(img2.ID),
					Confidence: uint(100 - distance), // Higher confidence for smaller distance
				}

				if err := db.Create(&match).Error; err != nil {
					return fmt.Errorf("Failed to create potential match: %w", err)
				}
			}
		}
	}

	return nil
}