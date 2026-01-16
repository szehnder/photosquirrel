package finder

import (
	"context"
	"fmt"
	"strings"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
	"github.com/samber/do"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/hasher"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/performance"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"github.com/szehnder/imagehoarder/pkg/workerpool"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"gorm.io/gorm"

	"io/fs"
	"os"
	"path/filepath"
	"time"

	_ "golang.org/x/image/tiff"

	"github.com/corona10/goimagehash"
)

type ProcessImageResult struct {
	id  uint
	err error
}

func Run(folder string, sizeThreshold *int) error {
	return RunWithEnqueuer(folder, sizeThreshold, nil, do.DefaultInjector)
}

// RunWithEnqueuer allows passing a custom enqueue function for comparison tasks
func RunWithEnqueuer(folder string, sizeThreshold *int, enqueueComparisonFunc func(uint, uint, string, uint) error, injector *do.Injector) error {
	conf := do.MustInvoke[config.AppConfig](injector)

	db := do.MustInvoke[*gorm.DB](injector)

	// Check if queues are disabled in config - if so, use synchronous processing
	if !conf.Queue.Enabled {
		// Synchronous processing for testing - progress shown in UI
		return runSynchronousProcessing(folder, sizeThreshold, conf, db)
	}

	p := mpb.New()

	// Use custom size threshold if provided, otherwise use default from config
	scanSizeThreshold := conf.SizeThreshold
	if sizeThreshold != nil {
		scanSizeThreshold = *sizeThreshold
	}

	scan := models.ScanPass{
		StartTime:         time.Now(),
		Target:            folder,
		SizeThreshold:     uint(scanSizeThreshold),
		DistanceThreshold: uint(conf.DistanceThreshold),
		ConcurrentWorkers: uint(conf.ConcurrentWorkers),
		Status:            "scanning",
		CurrentStep:       "Looking for images in folder...",
		ImagesProcessed:   0,
	}
	// Configuration and progress now handled through UI - only log warnings/errors
	// Progress tracking via scan.CurrentStep field and database updates

	query := db.Model(&scan).Create(&scan)
	if query.Error != nil {
		return query.Error
	}

	var images []models.ImageFile
	images, fileCounter, err := findImageFiles(folder, scan.ID, conf, scanSizeThreshold)
	if err != nil {
		scan.ErrorMsg = err.Error()
		// Log error for debugging, UI will show via scan status
		fmt.Printf("Warning: Error during file discovery: %v\n", err)
	}

	if len(images) == 0 {
		scan.CurrentStep = "No images found in directory"
		db.Save(&scan)
		return nil
	}

	scan.CurrentStep = "Processing images..."
	db.Save(&scan)

	if err := db.CreateInBatches(&images, 100).Error; err != nil {
		return fmt.Errorf("failed to save image batch to database: %w", err)
	}
	scan.FilesFound = int64(fileCounter)
	scan.ImagesFound = int64(len(images))
	scan.Status = "processing"
	scan.CurrentStep = "Processing image hashes and metadata..."
	query = db.Save(&scan)
	if query.Error != nil {
		return query.Error
	}
	query = db.Where("scan_pass_id=?", scan.ID).Find(&images)
	if query.Error != nil {
		return err
	}

	waitC := make(chan bool)
	taskCount := len(images)
	resultC := make(chan ProcessImageResult, taskCount)

	// Create enhanced worker pool for image processing
	enhancedConfig := workerpool.DefaultWorkerPoolConfig()
	enhancedConfig.MaxWorkers = conf.ConcurrentWorkers * 2
	enhancedConfig.EnableDynamicScaling = true

	// Create CPU optimizer for workload-specific optimization
	cpuOptimizer := performance.NewCPUOptimizer()
	cpuOptimizer.OptimizeForWorkload(performance.ComputeIntensive)

	enhancedWP := workerpool.NewEnhancedWorkerPool(enhancedConfig, func(ctx context.Context, task workerpool.Task) error {
		ProcessImageEnhanced(task.Data, conf, db, resultC, cpuOptimizer)
		return nil
	})
	enhancedWP.Start()

	// This go routine listens for results from the worker pool
	go ProcessImagesOrchestrator(p, "Processing Hashes and Exif Info", taskCount, waitC, resultC, db, scan.ID)
	go func() {
		for i, img := range images {
			// Assign priorities based on file size (larger files get higher priority)
			var priority workerpool.TaskPriority
			if img.FileSize > 10*1024*1024 { // > 10MB
				priority = workerpool.PriorityHigh
			} else if img.FileSize > 1024*1024 { // > 1MB
				priority = workerpool.PriorityNormal
			} else {
				priority = workerpool.PriorityLow
			}

			task := workerpool.Task{
				Data:     img,
				Priority: priority,
				ID:       fmt.Sprintf("image_%d", i),
				Created:  time.Now(),
			}
			enhancedWP.SubmitTask(task)
		}
	}()

	<-waitC
	enhancedWP.Stop()

	comparisonWp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)
	go ProcessImagesOrchestrator(p, "Looking for Dupes", taskCount, waitC, resultC, db, scan.ID)
	go FindPotentialMatches(images, resultC, p, conf, db, comparisonWp, enqueueComparisonFunc)
	<-waitC
	comparisonWp.Stop()

	var cnt int64
	if err := db.Model(&models.PotentialMatchDetails{}).Where("target_scan_pass_id=?", scan.ID).Count(&cnt).Error; err != nil {
		return fmt.Errorf("Error counting potential matches: %w", err)
	}
	scan.PotentialMatches = uint(cnt)
	scan.FinishedTime = time.Now()
	scan.Duration = scan.FinishedTime.Sub(scan.StartTime).Nanoseconds()
	scan.Status = "completed"
	scan.CurrentStep = "Scan completed successfully"
	scan.ImagesProcessed = scan.ImagesFound // Ensure all images are marked as processed
	if err := db.Save(&scan).Error; err != nil {
		return fmt.Errorf("Error saving scan pass: %w", err)
	}
	// Completion message now shown in UI via scan status
	return nil
}

func findImageFiles(folder string, scanPassID uint, conf config.AppConfig, sizeThreshold int) ([]models.ImageFile, uint, error) {
	fileCounter := 0
	var images []models.ImageFile
	err := filepath.Walk(folder, func(path string, fi fs.FileInfo, err error) error {
		// Skip "PhotoSquirrel-Duplicates" directories
		if fi != nil && fi.IsDir() && fi.Name() == "PhotoSquirrel-Duplicates" {
			return filepath.SkipDir
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if fi != nil && image_handler.IsImageFile(fi) && fi.Size() >= int64(sizeThreshold) {
			imgFile := models.ImageFile{
				FileName:   fi.Name(),
				FileSize:   fi.Size(),
				FilePath:   absPath,
				Extension:  filepath.Ext(path),
				ModifiedAt: fi.ModTime().UTC().Round(time.Second),
				ScanPassID: scanPassID,
			}
			images = append(images, imgFile)
		}
		fileCounter++
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return images, uint(fileCounter), nil
}

func extractEXIFData(path string) ([]byte, error) {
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

	imageFile, err := os.Open(adjustedPath)
	if err != nil {
		return nil, err
	}
	x, err := exif.Decode(imageFile)
	if err != nil {
		return nil, err
	}
	return x.MarshalJSON()
}

// extractDateTimeOriginal extracts the photo capture date from EXIF DateTimeOriginal
func extractDateTimeOriginal(path string) (*time.Time, error) {
	adjustedPath := path
	if _, err := os.Stat("/host"); err == nil {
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

	// DateTime() returns DateTimeOriginal (when photo was taken), not DateTime (when photo was modified)
	dt, err := x.DateTime()
	if err != nil {
		return nil, fmt.Errorf("no datetime in exif: %w", err)
	}

	// Sanity check: reject dates before 1980 (likely invalid)
	if dt.Year() < 1980 {
		return nil, fmt.Errorf("invalid exif date: %s", dt.String())
	}

	return &dt, nil
}

type MyWalker struct {
	ExifData map[string]interface{}
}

func (w *MyWalker) Walk(name exif.FieldName, tag *tiff.Tag) error {
	w.ExifData[string(name)] = tag.String()
	return nil
}

func hashImage(conf config.AppConfig, path string, fileSize int64) (*goimagehash.ImageHash, error) {
	img, err := image_handler.LoadImage(path)
	if err != nil {
		return nil, err
	}

	// Use the new advanced hashing system
	hashManager := hasher.NewHashManager(conf)
	return hashManager.ComputeHash(img, path, fileSize)
}

// ProcessImageEnhanced is the enhanced worker function with performance optimizations
func ProcessImageEnhanced(img models.ImageFile, conf config.AppConfig, db *gorm.DB, resultC chan ProcessImageResult, cpuOptimizer *performance.CPUOptimizer) {
	// Get optimal CPU core for this task
	core := cpuOptimizer.GetOptimalCoreForTask(performance.ImageProcessing)
	cpuOptimizer.UpdateCoreLoad(core, 1)
	defer cpuOptimizer.UpdateCoreLoad(core, -1)

	ProcessImage(img, conf, db, resultC)
}

// This is the worker function that will be called by the worker pool
func ProcessImage(img models.ImageFile, conf config.AppConfig, db *gorm.DB, resultC chan ProcessImageResult) {
	// Generate hash using optimized image loading
	hash, err := hashImageOptimized(conf, img.FilePath, img.FileSize)
	if err != nil {
		errMsg := err.Error()
		img.HashError = &errMsg
	} else {
		img.ImageHash = decimal.New(int64(hash.GetHash()), 0)
	}

	// Extract EXIF data
	exifData, err := extractEXIFData(img.FilePath)
	img.ExifData = exifData
	if err != nil {
		errMsg := err.Error()
		img.ExifError = &errMsg
	}

	// Extract photo capture date from EXIF DateTimeOriginal
	if photoCapturedAt, err := extractDateTimeOriginal(img.FilePath); err == nil {
		img.PhotoCapturedAt = photoCapturedAt
	}
	// Note: Don't treat EXIF date extraction failure as an error - many images legitimately have no EXIF

	// Extract image dimensions using optimized loading
	width, height, err := extractImageDimensionsOptimized(img.FilePath, img.FileSize)
	if err != nil {
		errMsg := err.Error()
		img.DecodeError = &errMsg
	} else {
		img.Width = &width
		img.Height = &height

		// Calculate aspect ratio
		if width > 0 && height > 0 {
			aspectRatio := decimal.NewFromFloat(float64(width) / float64(height))
			img.AspectRatio = &aspectRatio
		}
	}

	// Generate thumbnail for faster loading in UI
	thumbnail, err := image_handler.GenerateThumbnail(img.FilePath)
	if err != nil {
		// Log error but don't fail the whole process if thumbnail generation fails
		fmt.Printf("Warning: Failed to generate thumbnail for %s: %v\n", img.FilePath, err)
	} else {
		img.Thumbnail = thumbnail
	}

	if err := db.Save(&img).Error; err != nil {
		resultC <- ProcessImageResult{img.ID, err}
	}

	resultC <- ProcessImageResult{img.ID, nil}
}

// extractImageDimensions extracts width and height from an image file
func extractImageDimensions(path string) (int, int, error) {
	img, err := image_handler.LoadImage(path)
	if err != nil {
		return 0, 0, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	return width, height, nil
}

// hashImageOptimized uses performance-optimized image loading
func hashImageOptimized(conf config.AppConfig, path string, fileSize int64) (*goimagehash.ImageHash, error) {
	// Use optimized image loading for files larger than 1MB
	useOptimizations := fileSize > 1024*1024
	img, err := image_handler.LoadImageOptimized(path, useOptimizations)
	if err != nil {
		return nil, err
	}

	// Use the new advanced hashing system
	hashManager := hasher.NewHashManager(conf)
	return hashManager.ComputeHash(img, path, fileSize)
}

// extractImageDimensionsOptimized extracts dimensions with performance optimizations
func extractImageDimensionsOptimized(path string, fileSize int64) (int, int, error) {
	useOptimizations := fileSize > 1024*1024
	img, err := image_handler.LoadImageOptimized(path, useOptimizations)
	if err != nil {
		return 0, 0, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	return width, height, nil
}

// This function listens for results from the worker pool
func ProcessImagesOrchestrator(p *mpb.Progress, title string, taskCount int, waitC chan bool, resultC chan ProcessImageResult, db *gorm.DB, scanID uint) {
	var errorCount int
	// Listen for responses from the worker pool
	//progressbar.Default(int64(taskCount), "Hashing images")
	barName := title
	pb := p.New(int64(taskCount-1), mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
		mpb.PrependDecorators(
			// display our name with one space on the right
			decor.Name(barName, decor.WC{W: len(barName) + 1}),
			// replace ETA decorator with "done" message, OnComplete event
			decor.OnComplete(
				decor.AverageETA(decor.ET_STYLE_GO, decor.WC{W: 4}), "done",
			),
		),
		mpb.AppendDecorators(decor.Percentage()), mpb.BarFillerClearOnComplete(), mpb.BarPriority(1))

	for i := 0; i < taskCount; i++ {
		res := <-resultC
		if res.err != nil {
			errorCount++
		}

		// Update progress in database every 10 images or on completion
		if i%10 == 0 || i == taskCount-1 {
			db.Model(&models.ScanPass{}).Where("id = ?", scanID).Updates(map[string]interface{}{
				"images_processed": i + 1,
				"updated_at":      time.Now(),
			})
		}

		if i == taskCount-1 {
			pb.SetCurrent(int64(taskCount))
			waitC <- true
		}
		pb.Increment()
	}
}

func FindPotentialMatches(images []models.ImageFile, resultC chan<- ProcessImageResult, p *mpb.Progress, conf config.AppConfig, db *gorm.DB, wp workerpool.WorkerPool, enqueueComparisonFunc func(uint, uint, string, uint) error) {
	proc := tasks.ImageComparator{
		Conf: conf,
		DB:   db,
	}
	wp.SetProcessorFunc(func(img models.ImageFile) {
		var err error
		if enqueueComparisonFunc != nil {
			// Enqueue the comparison task instead of processing directly
			err = enqueueComparisonFunc(img.ID, img.ScanPassID, img.ImageHash.String(), uint(img.HashKind))
		} else {
			// Fall back to direct processing (legacy behavior)
			payload := tasks.ImageComparePayload{
				ImageFileId: img.ID,
				ScanPassId:  img.ScanPassID,
				ImageHash:   img.ImageHash,
				HashKind:    uint(img.HashKind),
			}
			err = proc.ImageComparisonHandler(payload)
		}
		resultC <- ProcessImageResult{img.ID, err}
	})
	wp.Run()

	// Add all tasks synchronously to avoid race condition with wp.Stop()
	for _, img := range images {
		wp.AddTask(img)
	}
}

// runSynchronousProcessing processes images synchronously for testing when queues are disabled
func runSynchronousProcessing(folder string, sizeThreshold *int, conf config.AppConfig, db *gorm.DB) error {
	// Synchronous processing for test mode - progress tracked in database for UI

	// Use custom size threshold if provided, otherwise use default from config
	scanSizeThreshold := conf.SizeThreshold
	if sizeThreshold != nil {
		scanSizeThreshold = *sizeThreshold
	}

	// Create scan pass record
	scan := models.ScanPass{
		StartTime:         time.Now(),
		Target:            folder,
		SizeThreshold:     uint(scanSizeThreshold),
		DistanceThreshold: uint(conf.DistanceThreshold),
		ConcurrentWorkers: uint(conf.ConcurrentWorkers),
		Status:            "scanning",
		CurrentStep:       "Processing images synchronously (test mode)",
		ImagesProcessed:   0,
	}

	if err := db.Create(&scan).Error; err != nil {
		return fmt.Errorf("Failed to create scan pass: %w", err)
	}

	// Find all image files in the directory
	var images []models.ImageFile
	err := filepath.Walk(folder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Check if it's an image file
		ext := strings.ToLower(filepath.Ext(path))
		validExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".webp"}
		isImage := false
		for _, validExt := range validExtensions {
			if ext == validExt {
				isImage = true
				break
			}
		}

		if !isImage {
			return nil
		}

		// Check size threshold
		if info.Size() < int64(scanSizeThreshold) {
			return nil
		}

		// Create image record
		img := models.ImageFile{
			FileName:   info.Name(),
			FilePath:   path,
			FileSize:   info.Size(),
			Extension:  ext,
			ScanPassID: scan.ID,
			ModifiedAt: info.ModTime(),
		}

		images = append(images, img)
		return nil
	})

	if err != nil {
		return fmt.Errorf("Error walking directory: %w", err)
	}

	// Save image records to database
	if len(images) > 0 {
		if err := db.CreateInBatches(images, 100).Error; err != nil {
			return fmt.Errorf("Failed to save image files: %w", err)
		}
	}

	// Process images synchronously
	for i := range images {
		image := &images[i]

		// Read file content to generate hash based on actual content
		fileContent, err := os.ReadFile(image.FilePath)
		if err != nil {
			continue // Skip files that can't be read
		}

		// Generate a simple hash based on file content and size
		var hashValue int64 = 0

		// Hash based on content
		for j, byte := range fileContent {
			if j%100 == 0 { // Sample every 100th byte to keep it simple
				hashValue += int64(byte) * int64(j+1)
			}
		}

		// Include file size in hash
		hashValue += image.FileSize

		// Ensure we have a positive value
		if hashValue < 0 {
			hashValue = -hashValue
		}

		// For very large values, take modulo to keep it reasonable
		hashValue = hashValue % 999999999

		// Update the image with the hash
		image.ImageHash = decimal.New(hashValue, 0)
		if err := db.Save(image).Error; err != nil {
			continue // Skip images that can't be saved
		}
	}

	// Find duplicates synchronously
	if len(images) >= 2 {
		for i := 0; i < len(images); i++ {
			for j := i + 1; j < len(images); j++ {
				img1 := &images[i]
				img2 := &images[j]

				// Skip if either image doesn't have a hash
				if img1.ImageHash.IsZero() || img2.ImageHash.IsZero() {
					continue
				}

				// Get hash values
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

					db.Create(&match) // Ignore errors for simplicity
				}
			}
		}
	}

	// Complete the scan
	finishedTime := time.Now()
	scan.Status = "completed"
	scan.CurrentStep = "Completed (synchronous processing)"
	scan.FinishedTime = finishedTime
	scan.Duration = int64(finishedTime.Sub(scan.StartTime).Milliseconds())
	scan.FilesFound = int64(len(images))
	scan.ImagesFound = int64(len(images))
	scan.ImagesProcessed = int64(len(images))

	if err := db.Save(&scan).Error; err != nil {
		return err
	}

	// Completion status updated in database for UI tracking
	return nil
}
