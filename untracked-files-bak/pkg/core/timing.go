package core

import (
	"fmt"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

// TimingService manages performance metrics and timing data
type TimingService struct {
	db          *gorm.DB
	currentScan *models.ScanTiming
	mu          sync.RWMutex
	stepTimings map[string]*models.ProcessingStep
	errorCounts map[string]uint
	startTime   time.Time
}

// NewTimingService creates a new timing service
func NewTimingService(db *gorm.DB) *TimingService {
	return &TimingService{
		db:          db,
		stepTimings: make(map[string]*models.ProcessingStep),
		errorCounts: make(map[string]uint),
	}
}

// StartScan begins timing a new scan
func (ts *TimingService) StartScan(scanPassID uint, concurrentWorkers uint) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	ts.startTime = time.Now()
	ts.currentScan = &models.ScanTiming{
		ScanPassID:         scanPassID,
		ConcurrentWorkers:  concurrentWorkers,
		FileDiscoveryStart: ts.startTime,
	}
	ts.stepTimings = make(map[string]*models.ProcessingStep)
	ts.errorCounts = make(map[string]uint)

	return nil
}

// StartStep begins timing a specific processing step
func (ts *TimingService) StartStep(stepName string, imageCount uint) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	step := &models.ProcessingStep{
		StepName:   stepName,
		StartTime:  time.Now(),
		ImageCount: imageCount,
	}
	ts.stepTimings[stepName] = step
}

// EndStep ends timing for a specific processing step
func (ts *TimingService) EndStep(stepName string, errorCount uint) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if step, exists := ts.stepTimings[stepName]; exists {
		step.EndTime = time.Now()
		step.Duration = step.EndTime.Sub(step.StartTime).Nanoseconds()
		step.ErrorCount = errorCount

		if step.ImageCount > 0 {
			step.SuccessRate = float64(step.ImageCount-errorCount) / float64(step.ImageCount) * 100
		}

		// Update the current scan timing based on step name
		ts.updateScanTiming(stepName, step)
	}
}

// RecordError increments the error count for a specific step
func (ts *TimingService) RecordError(stepName string) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.errorCounts[stepName]++
}

// updateScanTiming updates the scan timing based on the step name
func (ts *TimingService) updateScanTiming(stepName string, step *models.ProcessingStep) {
	if ts.currentScan == nil {
		return
	}

	switch stepName {
	case "file_discovery":
		ts.currentScan.FileDiscoveryEnd = step.EndTime
		ts.currentScan.FileDiscoveryDuration = step.Duration
	case "db_enqueue":
		ts.currentScan.DbEnqueueStart = step.StartTime
		ts.currentScan.DbEnqueueEnd = step.EndTime
		ts.currentScan.DbEnqueueDuration = step.Duration
	case "processing":
		ts.currentScan.ProcessingStart = step.StartTime
		ts.currentScan.ProcessingEnd = step.EndTime
		ts.currentScan.ProcessingDuration = step.Duration
	case "hash_generation":
		ts.currentScan.HashGenerationStart = step.StartTime
		ts.currentScan.HashGenerationEnd = step.EndTime
		ts.currentScan.HashGenerationDuration = step.Duration
		ts.currentScan.HashErrors = step.ErrorCount
	case "exif_extraction":
		ts.currentScan.ExifExtractionStart = step.StartTime
		ts.currentScan.ExifExtractionEnd = step.EndTime
		ts.currentScan.ExifExtractionDuration = step.Duration
		ts.currentScan.ExifErrors = step.ErrorCount
	case "dimension_extraction":
		ts.currentScan.DimensionExtractionStart = step.StartTime
		ts.currentScan.DimensionExtractionEnd = step.EndTime
		ts.currentScan.DimensionExtractionDuration = step.Duration
		ts.currentScan.DimensionErrors = step.ErrorCount
	case "duplicate_detection":
		ts.currentScan.DuplicateDetectionStart = step.StartTime
		ts.currentScan.DuplicateDetectionEnd = step.EndTime
		ts.currentScan.DuplicateDetectionDuration = step.Duration
	case "classification":
		ts.currentScan.ClassificationStart = step.StartTime
		ts.currentScan.ClassificationEnd = step.EndTime
		ts.currentScan.ClassificationDuration = step.Duration
		ts.currentScan.ClassificationErrors = step.ErrorCount
	}
}

// EndScan finalizes the scan timing and saves to database
func (ts *TimingService) EndScan(totalImages uint) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if ts.currentScan == nil {
		return fmt.Errorf("no active scan to end")
	}

	endTime := time.Now()
	ts.currentScan.TotalDuration = endTime.Sub(ts.startTime).Nanoseconds()

	// Calculate performance metrics
	if ts.currentScan.ProcessingDuration > 0 && totalImages > 0 {
		processingSeconds := float64(ts.currentScan.ProcessingDuration) / 1e9
		ts.currentScan.ImagesPerSecond = float64(totalImages) / processingSeconds
	}

	// Calculate average times per image
	if totalImages > 0 {
		ts.currentScan.AverageHashTime = ts.currentScan.HashGenerationDuration / int64(totalImages)
		ts.currentScan.AverageExifTime = ts.currentScan.ExifExtractionDuration / int64(totalImages)
		ts.currentScan.AverageDimensionTime = ts.currentScan.DimensionExtractionDuration / int64(totalImages)
		if ts.currentScan.ClassificationDuration > 0 {
			ts.currentScan.AverageClassificationTime = ts.currentScan.ClassificationDuration / int64(totalImages)
		}
	}

	// Calculate worker utilization (simplified)
	ts.currentScan.WorkerUtilization = 85.0 // Placeholder - would need more detailed tracking

	// Save to database
	if err := ts.db.Create(ts.currentScan).Error; err != nil {
		return fmt.Errorf("failed to save scan timing: %w", err)
	}

	return nil
}

// GetScanTiming retrieves timing data for a specific scan
func (ts *TimingService) GetScanTiming(scanPassID uint) (*models.ScanTiming, error) {
	var timing models.ScanTiming
	if err := ts.db.Where("scan_pass_id = ?", scanPassID).First(&timing).Error; err != nil {
		return nil, err
	}
	return &timing, nil
}

// GetScanTimingSummary retrieves a summary of timing data for a scan
func (ts *TimingService) GetScanTimingSummary(scanPassID uint) (*models.ScanTimingSummary, error) {
	timing, err := ts.GetScanTiming(scanPassID)
	if err != nil {
		return nil, err
	}

	summary := &models.ScanTimingSummary{
		ScanPassID:         scanPassID,
		TotalDuration:      time.Duration(timing.TotalDuration),
		FileDiscovery:      time.Duration(timing.FileDiscoveryDuration),
		Processing:         time.Duration(timing.ProcessingDuration),
		DuplicateDetection: time.Duration(timing.DuplicateDetectionDuration),
		Classification:     time.Duration(timing.ClassificationDuration),
		ImagesPerSecond:    timing.ImagesPerSecond,
		TotalImages:        uint(timing.ScanPass.ImagesFound),
	}

	// Calculate error rate
	totalErrors := timing.HashErrors + timing.ExifErrors + timing.DimensionErrors + timing.ClassificationErrors
	if summary.TotalImages > 0 {
		summary.ErrorRate = float64(totalErrors) / float64(summary.TotalImages) * 100
	}

	return summary, nil
}

// GetRecentScans retrieves timing data for recent scans
func (ts *TimingService) GetRecentScans(limit int) ([]models.ScanTiming, error) {
	var timings []models.ScanTiming
	if err := ts.db.Preload("ScanPass").Order("created_at DESC").Limit(limit).Find(&timings).Error; err != nil {
		return nil, err
	}
	return timings, nil
}

// PrintTimingReport prints a formatted timing report
func (ts *TimingService) PrintTimingReport(scanPassID uint) error {
	summary, err := ts.GetScanTimingSummary(scanPassID)
	if err != nil {
		return err
	}

	fmt.Printf("\n📊 Scan Performance Report (Scan #%d)\n", scanPassID)
	fmt.Printf("==========================================\n")
	fmt.Printf("Total Duration:     %v\n", summary.TotalDuration)
	fmt.Printf("File Discovery:     %v\n", summary.FileDiscovery)
	fmt.Printf("Processing:         %v\n", summary.Processing)
	fmt.Printf("Duplicate Detection: %v\n", summary.DuplicateDetection)
	if summary.Classification > 0 {
		fmt.Printf("Classification:     %v\n", summary.Classification)
	}
	fmt.Printf("\nPerformance Metrics:\n")
	fmt.Printf("Images Processed:   %d\n", summary.TotalImages)
	fmt.Printf("Images/Second:      %.2f\n", summary.ImagesPerSecond)
	fmt.Printf("Error Rate:         %.2f%%\n", summary.ErrorRate)
	fmt.Printf("==========================================\n\n")

	return nil
}
