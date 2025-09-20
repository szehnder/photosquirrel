package plugins

import (
	"context"
	"io"
	"time"
)

// Plugin represents the base interface for all plugins
type Plugin interface {
	// Name returns the unique name of the plugin
	Name() string

	// Version returns the plugin version
	Version() string

	// Initialize sets up the plugin with configuration
	Initialize(config PluginConfig) error

	// Cleanup performs any necessary cleanup
	Cleanup() error

	// Health returns the health status of the plugin
	Health() HealthStatus
}

// PluginConfig holds plugin-specific configuration
type PluginConfig struct {
	Settings  map[string]interface{}
	Logger    Logger
	Context   context.Context
	Resources ResourceLimits
}

// ResourceLimits defines resource constraints for plugins
type ResourceLimits struct {
	MaxMemoryMB     int64
	MaxCPUPercent   float64
	MaxGoroutines   int
	TimeoutDuration time.Duration
}

// HealthStatus represents plugin health information
type HealthStatus struct {
	Status      StatusLevel
	Message     string
	LastChecked time.Time
	Metrics     map[string]interface{}
}

// StatusLevel represents health status levels
type StatusLevel int

const (
	StatusHealthy StatusLevel = iota
	StatusWarning
	StatusCritical
	StatusUnknown
)

// HashingPlugin defines the interface for image hashing algorithms
type HashingPlugin interface {
	Plugin

	// ComputeHash generates a hash for the provided image
	ComputeHash(image io.Reader, metadata ImageMetadata) (HashResult, error)

	// CompareHashes compares two hashes and returns similarity score (0-1)
	CompareHashes(hash1, hash2 []byte) (float64, error)

	// SupportedAlgorithms returns list of supported hashing algorithms
	SupportedAlgorithms() []string

	// GetHashSize returns the byte size of hashes produced by this plugin
	GetHashSize() int
}

// ClassificationPlugin defines the interface for image classification
type ClassificationPlugin interface {
	Plugin

	// Classify analyzes an image and returns classification results
	Classify(imagePath string, options ClassificationOptions) (ClassificationResult, error)

	// ClassifyStream classifies an image from a stream
	ClassifyStream(image io.Reader, metadata ImageMetadata, options ClassificationOptions) (ClassificationResult, error)

	// SupportedFormats returns list of supported image formats
	SupportedFormats() []string

	// GetCapabilities returns plugin capabilities
	GetCapabilities() ClassificationCapabilities

	// BatchClassify processes multiple images in batch
	BatchClassify(images []string, options ClassificationOptions) ([]ClassificationResult, error)
}

// StoragePlugin defines the interface for storage backends
type StoragePlugin interface {
	Plugin

	// Store saves data to the storage backend
	Store(key string, data io.Reader, metadata StorageMetadata) error

	// Retrieve gets data from the storage backend
	Retrieve(key string) (io.ReadCloser, StorageMetadata, error)

	// Delete removes data from the storage backend
	Delete(key string) error

	// List returns a list of stored keys matching the prefix
	List(prefix string) ([]string, error)

	// Exists checks if a key exists in storage
	Exists(key string) (bool, error)

	// GetQuota returns storage quota information
	GetQuota() (QuotaInfo, error)
}

// ProcessingPlugin defines the interface for image processing operations
type ProcessingPlugin interface {
	Plugin

	// Process applies processing to an image
	Process(image io.Reader, operations []ProcessingOperation) (io.Reader, error)

	// GetSupportedOperations returns available processing operations
	GetSupportedOperations() []ProcessingOperation

	// ValidateOperation checks if an operation is valid
	ValidateOperation(operation ProcessingOperation) error

	// EstimateProcessingTime estimates how long processing will take
	EstimateProcessingTime(imageSize int64, operations []ProcessingOperation) time.Duration
}

// NotificationPlugin defines the interface for notification systems
type NotificationPlugin interface {
	Plugin

	// SendNotification sends a notification
	SendNotification(notification Notification) error

	// SendBatch sends multiple notifications
	SendBatch(notifications []Notification) error

	// GetSupportedChannels returns available notification channels
	GetSupportedChannels() []NotificationChannel

	// SubscribeToEvents subscribes to specific event types
	SubscribeToEvents(eventTypes []string, handler EventHandler) error
}

// MetricsPlugin defines the interface for metrics collection
type MetricsPlugin interface {
	Plugin

	// RecordMetric records a metric value
	RecordMetric(name string, value float64, tags map[string]string) error

	// RecordCounter increments a counter metric
	RecordCounter(name string, tags map[string]string) error

	// RecordHistogram records a histogram value
	RecordHistogram(name string, value float64, tags map[string]string) error

	// GetMetrics retrieves current metric values
	GetMetrics(filter MetricFilter) ([]Metric, error)

	// CreateDashboard creates a metrics dashboard
	CreateDashboard(config DashboardConfig) error
}

// Supporting data structures

// ImageMetadata contains metadata about an image
type ImageMetadata struct {
	Width       int
	Height      int
	Format      string
	Size        int64
	Filename    string
	Path        string
	ModifiedAt  time.Time
	EXIF        map[string]interface{}
	Checksum    string
	ColorSpace  string
	Compression string
}

// HashResult contains the result of a hash computation
type HashResult struct {
	Hash      []byte
	Algorithm string
	Quality   float64
	Duration  time.Duration
	Metadata  map[string]interface{}
}

// ClassificationOptions configures classification behavior
type ClassificationOptions struct {
	ConfidenceThreshold float64
	MaxResults          int
	IncludeMetadata     bool
	UseCache           bool
	Timeout            time.Duration
	CustomParameters   map[string]interface{}
}

// ClassificationResult contains classification results
type ClassificationResult struct {
	Tags        []Tag
	Confidence  float64
	Duration    time.Duration
	ModelInfo   ModelInfo
	Metadata    map[string]interface{}
	CacheHit    bool
	Error       error
}

// Tag represents a classification tag
type Tag struct {
	Name       string
	Confidence float64
	Category   string
	Source     string
	Metadata   map[string]interface{}
}

// ModelInfo contains information about the classification model
type ModelInfo struct {
	Name        string
	Version     string
	Provider    string
	Capabilities []string
	LastUpdated time.Time
}

// ClassificationCapabilities describes what a plugin can do
type ClassificationCapabilities struct {
	MaxImageSize     int64
	SupportsBatch    bool
	SupportsStream   bool
	SupportsMetadata bool
	MaxBatchSize     int
	SupportedTags    []string
}

// StorageMetadata contains metadata for stored objects
type StorageMetadata struct {
	ContentType   string
	Size          int64
	LastModified  time.Time
	Checksum      string
	CustomFields  map[string]string
	Encryption    EncryptionInfo
	Compression   CompressionInfo
}

// QuotaInfo provides storage quota information
type QuotaInfo struct {
	Used      int64
	Available int64
	Limit     int64
	Files     int64
	MaxFiles  int64
}

// EncryptionInfo describes encryption settings
type EncryptionInfo struct {
	Algorithm string
	KeyID     string
	Encrypted bool
}

// CompressionInfo describes compression settings
type CompressionInfo struct {
	Algorithm    string
	Compressed   bool
	OriginalSize int64
	Ratio        float64
}

// ProcessingOperation defines an image processing operation
type ProcessingOperation struct {
	Type       string
	Parameters map[string]interface{}
	Priority   int
	Timeout    time.Duration
}

// Notification represents a notification to be sent
type Notification struct {
	ID          string
	Channel     string
	Recipient   string
	Subject     string
	Message     string
	Priority    NotificationPriority
	Timestamp   time.Time
	Metadata    map[string]interface{}
	Attachments []NotificationAttachment
}

// NotificationPriority defines notification priority levels
type NotificationPriority int

const (
	PriorityLow NotificationPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// NotificationChannel defines a notification delivery channel
type NotificationChannel struct {
	Name         string
	Type         string
	Enabled      bool
	Configuration map[string]interface{}
}

// NotificationAttachment represents a file attachment
type NotificationAttachment struct {
	Name        string
	ContentType string
	Data        []byte
	URL         string
}

// EventHandler handles plugin events
type EventHandler interface {
	HandleEvent(event PluginEvent) error
}

// PluginEvent represents an event from a plugin
type PluginEvent struct {
	Source    string
	Type      string
	Data      interface{}
	Timestamp time.Time
	Metadata  map[string]string
}

// Metric represents a metric value
type Metric struct {
	Name      string
	Value     float64
	Type      MetricType
	Tags      map[string]string
	Timestamp time.Time
}

// MetricType defines the type of metric
type MetricType int

const (
	MetricTypeCounter MetricType = iota
	MetricTypeGauge
	MetricTypeHistogram
	MetricTypeTiming
)

// MetricFilter defines criteria for filtering metrics
type MetricFilter struct {
	Names     []string
	Tags      map[string]string
	TimeRange TimeRange
	Limit     int
}

// TimeRange defines a time range for queries
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// DashboardConfig configures a metrics dashboard
type DashboardConfig struct {
	Name        string
	Description string
	Widgets     []DashboardWidget
	Refresh     time.Duration
	TimeRange   TimeRange
}

// DashboardWidget defines a dashboard widget
type DashboardWidget struct {
	Type   string
	Title  string
	Query  string
	Config map[string]interface{}
}

// Logger interface for plugin logging
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	WithFields(fields map[string]interface{}) Logger
}