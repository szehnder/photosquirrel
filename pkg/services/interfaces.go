package services

import (
	"context"
	"io"
	"time"
)

// ServiceRegistry manages service discovery and registration
type ServiceRegistry interface {
	Register(service ServiceInfo) error
	Unregister(serviceID string) error
	Discover(serviceName string) ([]ServiceEndpoint, error)
	Watch(serviceName string) (<-chan ServiceEvent, error)
	Health(serviceID string) (HealthStatus, error)
}

// ServiceInfo contains service registration information
type ServiceInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Tags        []string          `json:"tags"`
	Address     string            `json:"address"`
	Port        int               `json:"port"`
	Protocol    string            `json:"protocol"`
	Metadata    map[string]string `json:"metadata"`
	HealthCheck HealthCheckConfig `json:"health_check"`
}

// ServiceEndpoint represents a service endpoint
type ServiceEndpoint struct {
	ID       string            `json:"id"`
	Address  string            `json:"address"`
	Port     int               `json:"port"`
	Protocol string            `json:"protocol"`
	Metadata map[string]string `json:"metadata"`
	Healthy  bool              `json:"healthy"`
}

// ServiceEvent represents a service discovery event
type ServiceEvent struct {
	Type      ServiceEventType `json:"type"`
	Service   ServiceInfo      `json:"service"`
	Timestamp time.Time        `json:"timestamp"`
}

// ServiceEventType defines service event types
type ServiceEventType string

const (
	ServiceRegistered   ServiceEventType = "registered"
	ServiceUnregistered ServiceEventType = "unregistered"
	ServiceHealthy      ServiceEventType = "healthy"
	ServiceUnhealthy    ServiceEventType = "unhealthy"
)

// HealthCheckConfig configures service health checks
type HealthCheckConfig struct {
	Endpoint string        `json:"endpoint"`
	Interval time.Duration `json:"interval"`
	Timeout  time.Duration `json:"timeout"`
	Method   string        `json:"method"`
}

// HealthStatus represents service health status
type HealthStatus struct {
	Status    string                 `json:"status"`
	Message   string                 `json:"message"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details"`
}

// ImageProcessingService handles image scanning and processing
type ImageProcessingService interface {
	// Scan operations
	StartScan(ctx context.Context, request ScanRequest) (ScanResponse, error)
	GetScanStatus(ctx context.Context, scanID string) (ScanStatus, error)
	CancelScan(ctx context.Context, scanID string) error
	ListScans(ctx context.Context, filter ScanFilter) ([]ScanSummary, error)

	// Image operations
	ProcessImage(ctx context.Context, request ImageProcessRequest) (ImageProcessResponse, error)
	GetImageMetadata(ctx context.Context, imagePath string) (ImageMetadata, error)
	GenerateHash(ctx context.Context, imagePath string, algorithm string) (HashResult, error)
	ExtractEXIF(ctx context.Context, imagePath string) (EXIFData, error)

	// Health and metrics
	GetHealth() HealthStatus
	GetMetrics() ProcessingMetrics
}

// ClassificationService handles AI-powered image classification
type ClassificationService interface {
	// Classification operations
	ClassifyImage(ctx context.Context, request ClassificationRequest) (ClassificationResponse, error)
	BatchClassify(ctx context.Context, requests []ClassificationRequest) ([]ClassificationResponse, error)
	GetClassificationHistory(ctx context.Context, imageID string) ([]ClassificationResult, error)

	// Model management
	ListModels(ctx context.Context) ([]ModelInfo, error)
	GetModelInfo(ctx context.Context, modelID string) (ModelInfo, error)
	UpdateModel(ctx context.Context, modelID string, config ModelConfig) error

	// Queue management
	GetQueueStatus(ctx context.Context) (QueueStatus, error)
	PriorityClassify(ctx context.Context, request ClassificationRequest) (ClassificationResponse, error)

	// Health and metrics
	GetHealth() HealthStatus
	GetMetrics() ClassificationMetrics
}

// ComparisonService handles duplicate detection and similarity analysis
type ComparisonService interface {
	// Comparison operations
	CompareImages(ctx context.Context, request ComparisonRequest) (ComparisonResponse, error)
	FindDuplicates(ctx context.Context, request DuplicateSearchRequest) (DuplicateSearchResponse, error)
	GetSimilarImages(ctx context.Context, imageID string, threshold float64) ([]SimilarityResult, error)

	// Batch operations
	BatchCompare(ctx context.Context, requests []ComparisonRequest) ([]ComparisonResponse, error)
	ScheduleBulkComparison(ctx context.Context, scanID string) (string, error)

	// Results management
	GetComparisonResults(ctx context.Context, filter ComparisonFilter) ([]ComparisonResult, error)
	MarkDuplicateResolved(ctx context.Context, duplicateID string, action DuplicateAction) error

	// Health and metrics
	GetHealth() HealthStatus
	GetMetrics() ComparisonMetrics
}

// StorageService handles file operations and metadata persistence
type StorageService interface {
	// File operations
	StoreFile(ctx context.Context, request StoreFileRequest) (StoreFileResponse, error)
	RetrieveFile(ctx context.Context, fileID string) (io.ReadCloser, error)
	DeleteFile(ctx context.Context, fileID string) error
	MoveFile(ctx context.Context, fileID string, newPath string) error
	CopyFile(ctx context.Context, fileID string, newPath string) error

	// Metadata operations
	StoreMetadata(ctx context.Context, metadata FileMetadata) error
	GetMetadata(ctx context.Context, fileID string) (FileMetadata, error)
	SearchFiles(ctx context.Context, query SearchQuery) (SearchResults, error)
	UpdateMetadata(ctx context.Context, fileID string, updates map[string]interface{}) error

	// Storage management
	GetStorageStats(ctx context.Context) (StorageStats, error)
	CleanupOrphanedFiles(ctx context.Context) (CleanupResult, error)
	ArchiveFiles(ctx context.Context, filter ArchiveFilter) (ArchiveResult, error)

	// Health and metrics
	GetHealth() HealthStatus
	GetMetrics() StorageMetrics
}

// NotificationService handles real-time updates and alerts
type NotificationService interface {
	// Notification operations
	SendNotification(ctx context.Context, notification Notification) error
	BroadcastNotification(ctx context.Context, notification Notification, audience Audience) error
	ScheduleNotification(ctx context.Context, notification Notification, schedule Schedule) (string, error)

	// Subscription management
	Subscribe(ctx context.Context, subscription SubscriptionRequest) (string, error)
	Unsubscribe(ctx context.Context, subscriptionID string) error
	UpdateSubscription(ctx context.Context, subscriptionID string, updates SubscriptionUpdate) error
	ListSubscriptions(ctx context.Context, userID string) ([]Subscription, error)

	// Channel management
	RegisterChannel(ctx context.Context, channel NotificationChannel) error
	GetChannels(ctx context.Context) ([]NotificationChannel, error)
	TestChannel(ctx context.Context, channelID string) error

	// Health and metrics
	GetHealth() HealthStatus
	GetMetrics() NotificationMetrics
}

// Data structures for service requests and responses

// ScanRequest represents a scan request
type ScanRequest struct {
	Path           string            `json:"path"`
	Recursive      bool              `json:"recursive"`
	IncludeHidden  bool              `json:"include_hidden"`
	SizeThreshold  int64             `json:"size_threshold"`
	Filters        []string          `json:"filters"`
	Options        map[string]string `json:"options"`
	UserID         string            `json:"user_id"`
}

// ScanResponse represents a scan response
type ScanResponse struct {
	ScanID      string    `json:"scan_id"`
	Status      string    `json:"status"`
	StartedAt   time.Time `json:"started_at"`
	EstimatedDuration time.Duration `json:"estimated_duration"`
}

// ScanStatus represents the current status of a scan
type ScanStatus struct {
	ScanID         string    `json:"scan_id"`
	Status         string    `json:"status"`
	Progress       float64   `json:"progress"`
	FilesFound     int       `json:"files_found"`
	FilesProcessed int       `json:"files_processed"`
	Errors         []string  `json:"errors"`
	StartedAt      time.Time `json:"started_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ScanFilter defines criteria for filtering scans
type ScanFilter struct {
	UserID    string     `json:"user_id"`
	Status    []string   `json:"status"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

// ScanSummary provides a summary of a scan
type ScanSummary struct {
	ScanID         string    `json:"scan_id"`
	Path           string    `json:"path"`
	Status         string    `json:"status"`
	FilesFound     int       `json:"files_found"`
	FilesProcessed int       `json:"files_processed"`
	DuplicatesFound int      `json:"duplicates_found"`
	StartedAt      time.Time `json:"started_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	Duration       time.Duration `json:"duration"`
}

// ImageProcessRequest represents an image processing request
type ImageProcessRequest struct {
	ImagePath  string            `json:"image_path"`
	Operations []ProcessOperation `json:"operations"`
	Options    map[string]string `json:"options"`
}

// ProcessOperation defines an image processing operation
type ProcessOperation struct {
	Type       string            `json:"type"`
	Parameters map[string]string `json:"parameters"`
}

// ImageProcessResponse represents the response from image processing
type ImageProcessResponse struct {
	ImageID   string                 `json:"image_id"`
	Results   map[string]interface{} `json:"results"`
	Duration  time.Duration          `json:"duration"`
	Errors    []string               `json:"errors"`
}

// ImageMetadata contains comprehensive image metadata
type ImageMetadata struct {
	FileInfo   FileInfo              `json:"file_info"`
	ImageInfo  ImageInfo             `json:"image_info"`
	Hashes     map[string]string     `json:"hashes"`
	EXIF       map[string]interface{} `json:"exif"`
	ExtractedAt time.Time            `json:"extracted_at"`
}

// FileInfo contains basic file information
type FileInfo struct {
	Path         string    `json:"path"`
	Name         string    `json:"name"`
	Size         int64     `json:"size"`
	ModifiedAt   time.Time `json:"modified_at"`
	Permissions  string    `json:"permissions"`
	MimeType     string    `json:"mime_type"`
}

// ImageInfo contains image-specific information
type ImageInfo struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Format      string `json:"format"`
	ColorSpace  string `json:"color_space"`
	BitDepth    int    `json:"bit_depth"`
	Compression string `json:"compression"`
}

// HashResult contains hash computation results
type HashResult struct {
	Algorithm string        `json:"algorithm"`
	Hash      string        `json:"hash"`
	Quality   float64       `json:"quality"`
	Duration  time.Duration `json:"duration"`
}

// EXIFData contains extracted EXIF information
type EXIFData struct {
	Camera       CameraInfo            `json:"camera"`
	Settings     CameraSettings        `json:"settings"`
	Location     *LocationInfo         `json:"location,omitempty"`
	DateTime     *time.Time            `json:"date_time,omitempty"`
	Raw          map[string]interface{} `json:"raw"`
}

// CameraInfo contains camera information
type CameraInfo struct {
	Make         string `json:"make"`
	Model        string `json:"model"`
	SerialNumber string `json:"serial_number"`
	LensModel    string `json:"lens_model"`
}

// CameraSettings contains camera settings
type CameraSettings struct {
	ISO          int     `json:"iso"`
	Aperture     float64 `json:"aperture"`
	ShutterSpeed string  `json:"shutter_speed"`
	FocalLength  float64 `json:"focal_length"`
	Flash        bool    `json:"flash"`
}

// LocationInfo contains GPS information
type LocationInfo struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude"`
	Address   string  `json:"address,omitempty"`
}

// ProcessingMetrics contains image processing metrics
type ProcessingMetrics struct {
	ImagesProcessed     int64         `json:"images_processed"`
	AverageProcessTime  time.Duration `json:"average_process_time"`
	ErrorRate           float64       `json:"error_rate"`
	QueueDepth          int           `json:"queue_depth"`
	ActiveWorkers       int           `json:"active_workers"`
	ThroughputPerMinute float64       `json:"throughput_per_minute"`
}

// Classification service structures

// ClassificationRequest represents a classification request
type ClassificationRequest struct {
	ImageID     string            `json:"image_id"`
	ImagePath   string            `json:"image_path"`
	ModelID     string            `json:"model_id"`
	Confidence  float64           `json:"confidence_threshold"`
	MaxResults  int               `json:"max_results"`
	Options     map[string]string `json:"options"`
}

// ClassificationResponse represents classification results
type ClassificationResponse struct {
	ImageID        string               `json:"image_id"`
	Classifications []Classification     `json:"classifications"`
	ModelUsed      string               `json:"model_used"`
	Confidence     float64              `json:"overall_confidence"`
	Duration       time.Duration        `json:"duration"`
	CacheHit       bool                 `json:"cache_hit"`
}

// Classification represents a single classification result
type Classification struct {
	Category    string            `json:"category"`
	Tags        []string          `json:"tags"`
	Confidence  float64           `json:"confidence"`
	Metadata    map[string]string `json:"metadata"`
}

// ClassificationResult contains historical classification data
type ClassificationResult struct {
	ID              string          `json:"id"`
	ImageID         string          `json:"image_id"`
	Classification  Classification  `json:"classification"`
	ModelUsed       string          `json:"model_used"`
	CreatedAt       time.Time       `json:"created_at"`
}

// ModelInfo contains information about a classification model
type ModelInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Provider     string            `json:"provider"`
	Categories   []string          `json:"categories"`
	Accuracy     float64           `json:"accuracy"`
	Performance  ModelPerformance  `json:"performance"`
	LastUpdated  time.Time         `json:"last_updated"`
}

// ModelPerformance contains model performance metrics
type ModelPerformance struct {
	AverageLatency time.Duration `json:"average_latency"`
	Throughput     float64       `json:"throughput"`
	ErrorRate      float64       `json:"error_rate"`
}

// ModelConfig configures a classification model
type ModelConfig struct {
	Parameters    map[string]interface{} `json:"parameters"`
	ResourceLimits ResourceLimits        `json:"resource_limits"`
	CacheSettings CacheSettings         `json:"cache_settings"`
}

// ResourceLimits defines resource constraints
type ResourceLimits struct {
	MaxMemoryMB   int64         `json:"max_memory_mb"`
	MaxCPUPercent float64       `json:"max_cpu_percent"`
	Timeout       time.Duration `json:"timeout"`
}

// CacheSettings configures result caching
type CacheSettings struct {
	Enabled bool          `json:"enabled"`
	TTL     time.Duration `json:"ttl"`
	MaxSize int64         `json:"max_size"`
}

// QueueStatus provides information about the classification queue
type QueueStatus struct {
	PendingRequests int           `json:"pending_requests"`
	ProcessingRequests int        `json:"processing_requests"`
	AverageWaitTime time.Duration `json:"average_wait_time"`
	WorkerUtilization float64     `json:"worker_utilization"`
}

// ClassificationMetrics contains classification service metrics
type ClassificationMetrics struct {
	RequestsReceived   int64         `json:"requests_received"`
	RequestsCompleted  int64         `json:"requests_completed"`
	RequestsFailed     int64         `json:"requests_failed"`
	AverageLatency     time.Duration `json:"average_latency"`
	CacheHitRate       float64       `json:"cache_hit_rate"`
	ModelAccuracy      float64       `json:"model_accuracy"`
}

// Additional structures for other services would continue here...
// For brevity, I'll include key structures for the remaining services

// ComparisonRequest represents an image comparison request
type ComparisonRequest struct {
	Image1ID   string  `json:"image1_id"`
	Image2ID   string  `json:"image2_id"`
	Algorithm  string  `json:"algorithm"`
	Threshold  float64 `json:"threshold"`
}

// ComparisonResponse contains comparison results
type ComparisonResponse struct {
	Similarity    float64       `json:"similarity"`
	IsDuplicate   bool          `json:"is_duplicate"`
	Algorithm     string        `json:"algorithm"`
	Duration      time.Duration `json:"duration"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// Notification structures
type Notification struct {
	ID       string                 `json:"id"`
	Type     NotificationType       `json:"type"`
	Title    string                 `json:"title"`
	Message  string                 `json:"message"`
	Data     map[string]interface{} `json:"data"`
	Priority NotificationPriority   `json:"priority"`
	TTL      time.Duration          `json:"ttl"`
}

// NotificationType defines notification types
type NotificationType string

const (
	NotificationScanComplete     NotificationType = "scan_complete"
	NotificationDuplicatesFound  NotificationType = "duplicates_found"
	NotificationError           NotificationType = "error"
	NotificationSystemAlert     NotificationType = "system_alert"
)

// NotificationPriority defines notification priorities
type NotificationPriority int

const (
	PriorityLow NotificationPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// Service metrics interfaces
type ServiceMetrics interface {
	GetRequestCount() int64
	GetErrorCount() int64
	GetAverageLatency() time.Duration
	GetThroughput() float64
}

// Service base interface
type Service interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	GetHealth() HealthStatus
	GetMetrics() ServiceMetrics
}

// Missing type definitions for ComparisonService
type DuplicateSearchRequest struct {
	ImageIDs  []string `json:"image_ids"`
	Threshold float64  `json:"threshold"`
}

type DuplicateSearchResponse struct {
	Duplicates []SimilarityResult `json:"duplicates"`
}

type SimilarityResult struct {
	ImageID    string  `json:"image_id"`
	Similarity float64 `json:"similarity"`
}

type ComparisonFilter struct {
	ScanID    string  `json:"scan_id"`
	Threshold float64 `json:"threshold"`
}

type ComparisonResult struct {
	Image1ID   string  `json:"image1_id"`
	Image2ID   string  `json:"image2_id"`
	Similarity float64 `json:"similarity"`
}

type DuplicateAction string

const (
	DuplicateActionDelete DuplicateAction = "delete"
	DuplicateActionKeep   DuplicateAction = "keep"
	DuplicateActionIgnore DuplicateAction = "ignore"
)

type ComparisonMetrics struct {
	TotalComparisons int64 `json:"total_comparisons"`
	AvgProcessingTime time.Duration `json:"avg_processing_time"`
}

// Missing type definitions for StorageService
type StoreFileRequest struct {
	FilePath string `json:"file_path"`
	Metadata map[string]interface{} `json:"metadata"`
}

type StoreFileResponse struct {
	FileID string `json:"file_id"`
	Status string `json:"status"`
}

type FileMetadata struct {
	FileID   string                 `json:"file_id"`
	Metadata map[string]interface{} `json:"metadata"`
}

// Additional missing types for StorageService
type SearchQuery struct {
	Query  string                 `json:"query"`
	Filter map[string]interface{} `json:"filter"`
}

type SearchResults struct {
	Results []FileMetadata `json:"results"`
	Total   int            `json:"total"`
}

type StorageStats struct {
	TotalFiles   int64 `json:"total_files"`
	TotalSize    int64 `json:"total_size"`
	UsedSpace    int64 `json:"used_space"`
	AvailSpace   int64 `json:"avail_space"`
}

type CleanupResult struct {
	FilesRemoved int64 `json:"files_removed"`
	SpaceFreed   int64 `json:"space_freed"`
}

type ArchiveFilter struct {
	OlderThan time.Time `json:"older_than"`
	Pattern   string    `json:"pattern"`
}

type ArchiveResult struct {
	FilesArchived int64  `json:"files_archived"`
	ArchivePath   string `json:"archive_path"`
}

type StorageMetrics struct {
	Throughput    float64 `json:"throughput"`
	ResponseTimes time.Duration `json:"response_times"`
}

// Missing types for NotificationService
type Audience struct {
	UserIDs []string `json:"user_ids"`
	Groups  []string `json:"groups"`
}

type Schedule struct {
	Time      time.Time `json:"time"`
	Recurring bool      `json:"recurring"`
}

type SubscriptionRequest struct {
	UserID string `json:"user_id"`
	Topic  string `json:"topic"`
}

type SubscriptionUpdate struct {
	Enabled bool                   `json:"enabled"`
	Config  map[string]interface{} `json:"config"`
}

type Subscription struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Topic  string `json:"topic"`
}

type NotificationChannel struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Config map[string]interface{} `json:"config"`
}

type NotificationMetrics struct {
	Sent      int64 `json:"sent"`
	Failed    int64 `json:"failed"`
	Delivered int64 `json:"delivered"`
}