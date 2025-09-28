package finder

import (
	"fmt"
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
func RunWithQueuedProcessing(folder string, sizeThreshold *int, queueFuncs QueuedProcessingFunctions) error {
	injector := do.DefaultInjector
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

	// Note: Comparison processing will be triggered automatically when hash processing completes
	// This is handled by the hash processing task completion logic

	return nil
}

// MonitorQueuedProcessingProgress can be called periodically to check progress and trigger comparison phase
func MonitorQueuedProcessingProgress(scanPassID uint, queueFuncs QueuedProcessingFunctions) error {
	injector := do.DefaultInjector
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