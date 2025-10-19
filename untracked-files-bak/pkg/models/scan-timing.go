package models

import (
	"time"
)

// ScanTiming tracks detailed timing metrics for each step of the image processing pipeline
type ScanTiming struct {
	ID         uint `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ScanPassID uint     `json:"scan_pass_id" gorm:"index"`
	ScanPass   ScanPass `json:"scan_pass" gorm:"foreignKey:ScanPassID"`

	// Overall scan timing
	TotalDuration int64 `json:"total_duration"` // nanoseconds

	// File discovery phase
	FileDiscoveryStart    time.Time `json:"file_discovery_start"`
	FileDiscoveryEnd      time.Time `json:"file_discovery_end"`
	FileDiscoveryDuration int64     `json:"file_discovery_duration"` // nanoseconds

	// Database operations
	DbEnqueueStart    time.Time `json:"db_enqueue_start"`
	DbEnqueueEnd      time.Time `json:"db_enqueue_end"`
	DbEnqueueDuration int64     `json:"db_enqueue_duration"` // nanoseconds

	// Image processing phase
	ProcessingStart    time.Time `json:"processing_start"`
	ProcessingEnd      time.Time `json:"processing_end"`
	ProcessingDuration int64     `json:"processing_duration"` // nanoseconds

	// Hash generation timing
	HashGenerationStart    time.Time `json:"hash_generation_start"`
	HashGenerationEnd      time.Time `json:"hash_generation_end"`
	HashGenerationDuration int64     `json:"hash_generation_duration"` // nanoseconds

	// EXIF extraction timing
	ExifExtractionStart    time.Time `json:"exif_extraction_start"`
	ExifExtractionEnd      time.Time `json:"exif_extraction_end"`
	ExifExtractionDuration int64     `json:"exif_extraction_duration"` // nanoseconds

	// Dimension extraction timing
	DimensionExtractionStart    time.Time `json:"dimension_extraction_start"`
	DimensionExtractionEnd      time.Time `json:"dimension_extraction_end"`
	DimensionExtractionDuration int64     `json:"dimension_extraction_duration"` // nanoseconds

	// Duplicate detection phase
	DuplicateDetectionStart    time.Time `json:"duplicate_detection_start"`
	DuplicateDetectionEnd      time.Time `json:"duplicate_detection_end"`
	DuplicateDetectionDuration int64     `json:"duplicate_detection_duration"` // nanoseconds

	// Classification phase (if enabled)
	ClassificationStart    time.Time `json:"classification_start"`
	ClassificationEnd      time.Time `json:"classification_end"`
	ClassificationDuration int64     `json:"classification_duration"` // nanoseconds

	// Performance metrics
	ImagesPerSecond           float64 `json:"images_per_second"`
	AverageHashTime           int64   `json:"average_hash_time"`           // nanoseconds per image
	AverageExifTime           int64   `json:"average_exif_time"`           // nanoseconds per image
	AverageDimensionTime      int64   `json:"average_dimension_time"`      // nanoseconds per image
	AverageClassificationTime int64   `json:"average_classification_time"` // nanoseconds per image

	// Worker pool metrics
	ConcurrentWorkers uint    `json:"concurrent_workers"`
	WorkerUtilization float64 `json:"worker_utilization"` // percentage

	// Error tracking
	HashErrors           uint `json:"hash_errors"`
	ExifErrors           uint `json:"exif_errors"`
	DimensionErrors      uint `json:"dimension_errors"`
	ClassificationErrors uint `json:"classification_errors"`

	// Memory and resource usage (if available)
	PeakMemoryUsage uint64  `json:"peak_memory_usage"` // bytes
	AverageCPUUsage float64 `json:"average_cpu_usage"` // percentage
}

// ProcessingStep represents a single processing step with timing
type ProcessingStep struct {
	StepName    string    `json:"step_name"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Duration    int64     `json:"duration"` // nanoseconds
	ImageCount  uint      `json:"image_count"`
	ErrorCount  uint      `json:"error_count"`
	SuccessRate float64   `json:"success_rate"`
}

// ScanTimingSummary provides a summary of timing metrics
type ScanTimingSummary struct {
	ScanPassID         uint          `json:"scan_pass_id"`
	TotalDuration      time.Duration `json:"total_duration"`
	FileDiscovery      time.Duration `json:"file_discovery"`
	Processing         time.Duration `json:"processing"`
	DuplicateDetection time.Duration `json:"duplicate_detection"`
	Classification     time.Duration `json:"classification"`
	ImagesPerSecond    float64       `json:"images_per_second"`
	TotalImages        uint          `json:"total_images"`
	ErrorRate          float64       `json:"error_rate"`
}
