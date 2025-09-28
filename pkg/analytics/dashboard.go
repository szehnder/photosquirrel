package analytics

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// AnalyticsDashboard provides comprehensive analytics and insights
type AnalyticsDashboard struct {
	dataCollector    DataCollector
	insightEngine    InsightEngine
	visualizer       DataVisualizer
	notificationSvc  NotificationService
	config           DashboardConfig
	cache            AnalyticsCache
	realTimeMetrics  *RealTimeMetrics
	mutex            sync.RWMutex
}

// DashboardConfig configures the analytics dashboard
type DashboardConfig struct {
	// Update intervals
	RealTimeUpdateInterval  time.Duration
	CacheRefreshInterval    time.Duration
	InsightRefreshInterval  time.Duration

	// Data retention
	MetricsRetentionPeriod  time.Duration
	EventLogRetentionPeriod time.Duration

	// Analysis settings
	EnablePredictiveAnalysis bool
	EnableTrendAnalysis      bool
	EnableAnomalyDetection   bool
	EnableSmartInsights      bool

	// Notification settings
	EnableAlerts             bool
	AlertThresholds          map[MetricType]float64
	NotificationChannels     []NotificationChannel

	// Performance settings
	MaxConcurrentAnalyses    int
	EnableBackgroundProcessing bool
	CacheSize                int
}

// Comprehensive analytics data structures
type AnalyticsSummary struct {
	Overview        *SystemOverview        `json:"overview"`
	StorageAnalysis *StorageAnalysis       `json:"storage_analysis"`
	DuplicateAnalysis *DuplicateAnalysis   `json:"duplicate_analysis"`
	ProcessingStats *ProcessingStatistics  `json:"processing_stats"`
	Insights        []SmartInsight         `json:"insights"`
	Trends          []TrendAnalysis        `json:"trends"`
	Recommendations []Recommendation       `json:"recommendations"`
	Timestamp       time.Time              `json:"timestamp"`
}

type SystemOverview struct {
	TotalImages           int64                 `json:"total_images"`
	TotalSizeBytes        int64                 `json:"total_size_bytes"`
	DuplicateCount        int64                 `json:"duplicate_count"`
	DuplicateSizeBytes    int64                 `json:"duplicate_size_bytes"`
	SpaceSavingsPercent   float64               `json:"space_savings_percent"`
	ClassifiedImages      int64                 `json:"classified_images"`
	ProcessingStatus      ProcessingStatus      `json:"processing_status"`
	LastScanDate          *time.Time            `json:"last_scan_date,omitempty"`
	SystemHealth          HealthStatus          `json:"system_health"`
}

type StorageAnalysis struct {
	DirectoryBreakdown    []DirectoryStats      `json:"directory_breakdown"`
	FormatDistribution    []FormatStats         `json:"format_distribution"`
	SizeDistribution      *SizeDistribution     `json:"size_distribution"`
	DuplicateDensityMap   []DuplicateDensity    `json:"duplicate_density_map"`
	TimelineAnalysis      *TimelineAnalysis     `json:"timeline_analysis"`
	LocationAnalysis      *LocationAnalysis     `json:"location_analysis,omitempty"`
}

type DuplicateAnalysis struct {
	DuplicatePairs        int64                 `json:"duplicate_pairs"`
	TotalDuplicateGroups  int64                 `json:"total_duplicate_groups"`
	AverageGroupSize      float64               `json:"average_group_size"`
	LargestDuplicateGroup int                   `json:"largest_duplicate_group"`
	DuplicatesBySource    []SourceDuplicateStats `json:"duplicates_by_source"`
	QualityDistribution   *QualityDistribution  `json:"quality_distribution"`
	ResolutionAnalysis    *ResolutionAnalysis   `json:"resolution_analysis"`
	CompressionAnalysis   *CompressionAnalysis  `json:"compression_analysis"`
}

type ProcessingStatistics struct {
	ScanHistory           []ScanHistoryEntry    `json:"scan_history"`
	ProcessingThroughput  *ThroughputStats      `json:"processing_throughput"`
	ErrorAnalysis         *ErrorAnalysis        `json:"error_analysis"`
	ResourceUtilization   *ResourceStats        `json:"resource_utilization"`
	QueueStatistics       *QueueStats           `json:"queue_statistics"`
}

// Detailed statistics structures
type DirectoryStats struct {
	Path               string    `json:"path"`
	ImageCount         int64     `json:"image_count"`
	TotalSize          int64     `json:"total_size"`
	DuplicateCount     int64     `json:"duplicate_count"`
	DuplicateSize      int64     `json:"duplicate_size"`
	DuplicatePercentage float64  `json:"duplicate_percentage"`
	LastModified       time.Time `json:"last_modified"`
	Classifications    map[string]int64 `json:"classifications"`
}

type FormatStats struct {
	Format              string  `json:"format"`
	Count               int64   `json:"count"`
	TotalSize           int64   `json:"total_size"`
	AverageSize         float64 `json:"average_size"`
	DuplicateCount      int64   `json:"duplicate_count"`
	CompressionRatio    float64 `json:"compression_ratio"`
	QualityScore        float64 `json:"quality_score"`
}

type SizeDistribution struct {
	Buckets             []SizeBucket `json:"buckets"`
	Percentiles         map[string]int64 `json:"percentiles"`
	Mean                float64      `json:"mean"`
	Median              int64        `json:"median"`
	StandardDeviation   float64      `json:"standard_deviation"`
}

type SizeBucket struct {
	MinSize    int64  `json:"min_size"`
	MaxSize    int64  `json:"max_size"`
	Count      int64  `json:"count"`
	Percentage float64 `json:"percentage"`
}

type DuplicateDensity struct {
	Directory         string  `json:"directory"`
	DensityScore      float64 `json:"density_score"`
	HeatmapIntensity  float64 `json:"heatmap_intensity"`
	TotalImages       int64   `json:"total_images"`
	DuplicateImages   int64   `json:"duplicate_images"`
	RecommendedAction string  `json:"recommended_action"`
}

type TimelineAnalysis struct {
	CreationPatterns    []TimePattern    `json:"creation_patterns"`
	DuplicateCreation   []TimePattern    `json:"duplicate_creation"`
	SeasonalTrends      []SeasonalTrend  `json:"seasonal_trends"`
	PeakPeriods         []PeakPeriod     `json:"peak_periods"`
	ActivitySummary     *ActivitySummary `json:"activity_summary"`
}

type TimePattern struct {
	Period         string    `json:"period"`
	Timestamp      time.Time `json:"timestamp"`
	Count          int64     `json:"count"`
	DuplicateCount int64     `json:"duplicate_count"`
	TotalSize      int64     `json:"total_size"`
}

type SeasonalTrend struct {
	Season         string  `json:"season"`
	Year           int     `json:"year"`
	ImageCount     int64   `json:"image_count"`
	DuplicateRate  float64 `json:"duplicate_rate"`
	TrendDirection string  `json:"trend_direction"`
}

type PeakPeriod struct {
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	Description    string    `json:"description"`
	ImageCount     int64     `json:"image_count"`
	DuplicateCount int64     `json:"duplicate_count"`
	Context        string    `json:"context"`
}

type ActivitySummary struct {
	MostActiveDay    string    `json:"most_active_day"`
	MostActiveHour   int       `json:"most_active_hour"`
	QuietestPeriod   string    `json:"quietest_period"`
	AverageDaily     float64   `json:"average_daily"`
	TotalDays        int       `json:"total_days"`
}

type LocationAnalysis struct {
	GPSClusters        []GPSCluster       `json:"gps_clusters"`
	LocationSummary    []LocationSummary  `json:"location_summary"`
	TravelPatterns     []TravelPattern    `json:"travel_patterns"`
	DuplicatesByLocation []LocationDuplicates `json:"duplicates_by_location"`
}

type GPSCluster struct {
	CenterLat       float64   `json:"center_lat"`
	CenterLon       float64   `json:"center_lon"`
	Radius          float64   `json:"radius"`
	ImageCount      int64     `json:"image_count"`
	DuplicateCount  int64     `json:"duplicate_count"`
	LocationName    string    `json:"location_name"`
	VisitFrequency  int       `json:"visit_frequency"`
}

type LocationSummary struct {
	Location        string    `json:"location"`
	ImageCount      int64     `json:"image_count"`
	DuplicateCount  int64     `json:"duplicate_count"`
	DateRange       DateRange `json:"date_range"`
}

type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type TravelPattern struct {
	FromLocation   string    `json:"from_location"`
	ToLocation     string    `json:"to_location"`
	TravelDate     time.Time `json:"travel_date"`
	ImageCount     int64     `json:"image_count"`
	Distance       float64   `json:"distance"`
}

type LocationDuplicates struct {
	Location       string  `json:"location"`
	DuplicateRate  float64 `json:"duplicate_rate"`
	Reason         string  `json:"reason"`
}

type SourceDuplicateStats struct {
	Source              string  `json:"source"`
	DuplicateCount      int64   `json:"duplicate_count"`
	DuplicatePercentage float64 `json:"duplicate_percentage"`
	CommonPatterns      []string `json:"common_patterns"`
	RecommendedActions  []string `json:"recommended_actions"`
}

type QualityDistribution struct {
	HighQuality    int64   `json:"high_quality"`
	MediumQuality  int64   `json:"medium_quality"`
	LowQuality     int64   `json:"low_quality"`
	AverageScore   float64 `json:"average_score"`
	QualityTrends  []QualityTrend `json:"quality_trends"`
}

type QualityTrend struct {
	Period         string  `json:"period"`
	AverageQuality float64 `json:"average_quality"`
	Trend          string  `json:"trend"`
}

type ResolutionAnalysis struct {
	ResolutionGroups    []ResolutionGroup `json:"resolution_groups"`
	UpscaledImages      int64             `json:"upscaled_images"`
	DownscaledImages    int64             `json:"downscaled_images"`
	OptimalResolutions  []string          `json:"optimal_resolutions"`
}

type ResolutionGroup struct {
	Resolution      string  `json:"resolution"`
	Count           int64   `json:"count"`
	AverageSize     float64 `json:"average_size"`
	DuplicateCount  int64   `json:"duplicate_count"`
}

type CompressionAnalysis struct {
	CompressionLevels   []CompressionLevel `json:"compression_levels"`
	OvercompressedImages int64             `json:"overcompressed_images"`
	UndercompressedImages int64            `json:"undercompressed_images"`
	OptimalCompression  float64            `json:"optimal_compression"`
}

type CompressionLevel struct {
	Level           string  `json:"level"`
	Count           int64   `json:"count"`
	AverageSize     float64 `json:"average_size"`
	QualityImpact   float64 `json:"quality_impact"`
}

// Processing and system statistics
type ScanHistoryEntry struct {
	ScanID           string        `json:"scan_id"`
	StartTime        time.Time     `json:"start_time"`
	EndTime          *time.Time    `json:"end_time,omitempty"`
	Duration         time.Duration `json:"duration"`
	FilesScanned     int64         `json:"files_scanned"`
	DuplicatesFound  int64         `json:"duplicates_found"`
	Status           string        `json:"status"`
	ErrorCount       int           `json:"error_count"`
	ThroughputMBps   float64       `json:"throughput_mbps"`
}

type ThroughputStats struct {
	ImagesPerSecond      float64 `json:"images_per_second"`
	MegabytesPerSecond   float64 `json:"megabytes_per_second"`
	HashesPerSecond      float64 `json:"hashes_per_second"`
	ComparisonsPerSecond float64 `json:"comparisons_per_second"`
	PeakThroughput       float64 `json:"peak_throughput"`
	AverageThroughput    float64 `json:"average_throughput"`
}

type ErrorAnalysis struct {
	TotalErrors         int64              `json:"total_errors"`
	ErrorsByType        map[string]int64   `json:"errors_by_type"`
	ErrorsByDirectory   map[string]int64   `json:"errors_by_directory"`
	ErrorTrends         []ErrorTrend       `json:"error_trends"`
	CommonErrorPatterns []ErrorPattern     `json:"common_error_patterns"`
}

type ErrorTrend struct {
	Period     string `json:"period"`
	ErrorCount int64  `json:"error_count"`
	ErrorRate  float64 `json:"error_rate"`
}

type ErrorPattern struct {
	Pattern     string   `json:"pattern"`
	Count       int64    `json:"count"`
	Examples    []string `json:"examples"`
	Suggestion  string   `json:"suggestion"`
}

type ResourceStats struct {
	CPUUsage          []ResourceDataPoint `json:"cpu_usage"`
	MemoryUsage       []ResourceDataPoint `json:"memory_usage"`
	DiskUsage         []ResourceDataPoint `json:"disk_usage"`
	NetworkUsage      []ResourceDataPoint `json:"network_usage"`
	PeakUsage         *PeakResourceUsage  `json:"peak_usage"`
}

type ResourceDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Unit      string    `json:"unit"`
}

type PeakResourceUsage struct {
	CPUPeak    ResourceDataPoint `json:"cpu_peak"`
	MemoryPeak ResourceDataPoint `json:"memory_peak"`
	DiskPeak   ResourceDataPoint `json:"disk_peak"`
}

type QueueStats struct {
	ProcessingQueue    QueueInfo `json:"processing_queue"`
	ClassificationQueue QueueInfo `json:"classification_queue"`
	ComparisonQueue    QueueInfo `json:"comparison_queue"`
	TotalBacklog       int64     `json:"total_backlog"`
	EstimatedCompletion *time.Time `json:"estimated_completion,omitempty"`
}

type QueueInfo struct {
	QueueName        string        `json:"queue_name"`
	PendingTasks     int64         `json:"pending_tasks"`
	ProcessingTasks  int64         `json:"processing_tasks"`
	CompletedTasks   int64         `json:"completed_tasks"`
	FailedTasks      int64         `json:"failed_tasks"`
	AverageWaitTime  time.Duration `json:"average_wait_time"`
	ThroughputPerMinute float64    `json:"throughput_per_minute"`
}

// Smart insights and recommendations
type SmartInsight struct {
	ID          string            `json:"id"`
	Type        InsightType       `json:"type"`
	Priority    InsightPriority   `json:"priority"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Impact      ImpactLevel       `json:"impact"`
	Confidence  float64           `json:"confidence"`
	ActionItems []ActionItem      `json:"action_items"`
	Data        map[string]interface{} `json:"data"`
	CreatedAt   time.Time         `json:"created_at"`
	ExpiresAt   *time.Time        `json:"expires_at,omitempty"`
}

type InsightType string
const (
	InsightDuplicatePattern    InsightType = "duplicate_pattern"
	InsightStorageOptimization InsightType = "storage_optimization"
	InsightPerformanceIssue    InsightType = "performance_issue"
	InsightQualityTrend        InsightType = "quality_trend"
	InsightUsagePattern        InsightType = "usage_pattern"
	InsightSecurityConcern     InsightType = "security_concern"
	InsightMaintenanceNeeded   InsightType = "maintenance_needed"
)

type InsightPriority string
const (
	PriorityLow    InsightPriority = "low"
	PriorityMedium InsightPriority = "medium"
	PriorityHigh   InsightPriority = "high"
	PriorityCritical InsightPriority = "critical"
)

type ImpactLevel string
const (
	ImpactMinimal     ImpactLevel = "minimal"
	ImpactModerate    ImpactLevel = "moderate"
	ImpactSignificant ImpactLevel = "significant"
	ImpactMajor       ImpactLevel = "major"
)

type ActionItem struct {
	Action      string                 `json:"action"`
	Description string                 `json:"description"`
	Effort      EffortLevel            `json:"effort"`
	EstimatedImpact string             `json:"estimated_impact"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

type EffortLevel string
const (
	EffortMinimal  EffortLevel = "minimal"
	EffortLow      EffortLevel = "low"
	EffortModerate EffortLevel = "moderate"
	EffortHigh     EffortLevel = "high"
)

type TrendAnalysis struct {
	MetricName     string           `json:"metric_name"`
	TrendDirection TrendDirection   `json:"trend_direction"`
	ChangeRate     float64          `json:"change_rate"`
	DataPoints     []TrendDataPoint `json:"data_points"`
	Forecast       []TrendDataPoint `json:"forecast,omitempty"`
	Confidence     float64          `json:"confidence"`
	Summary        string           `json:"summary"`
}

type TrendDirection string
const (
	TrendIncreasing TrendDirection = "increasing"
	TrendDecreasing TrendDirection = "decreasing"
	TrendStable     TrendDirection = "stable"
	TrendVolatile   TrendDirection = "volatile"
)

type TrendDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Predicted bool      `json:"predicted"`
}

type Recommendation struct {
	ID          string                 `json:"id"`
	Type        RecommendationType     `json:"type"`
	Priority    RecommendationPriority `json:"priority"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Benefits    []string               `json:"benefits"`
	Actions     []RecommendedAction    `json:"actions"`
	EstimatedSavings *SavingsEstimate   `json:"estimated_savings,omitempty"`
	Difficulty  DifficultyLevel        `json:"difficulty"`
	CreatedAt   time.Time              `json:"created_at"`
}

type RecommendationType string
const (
	RecTypeCleanup        RecommendationType = "cleanup"
	RecTypeOptimization   RecommendationType = "optimization"
	RecTypeOrganization   RecommendationType = "organization"
	RecTypeConfiguration  RecommendationType = "configuration"
	RecTypeMaintenance    RecommendationType = "maintenance"
)

type RecommendationPriority string
const (
	RecPriorityLow    RecommendationPriority = "low"
	RecPriorityMedium RecommendationPriority = "medium"
	RecPriorityHigh   RecommendationPriority = "high"
	RecPriorityUrgent RecommendationPriority = "urgent"
)

type RecommendedAction struct {
	Action      string                 `json:"action"`
	Description string                 `json:"description"`
	Commands    []string               `json:"commands,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
	Automated   bool                   `json:"automated"`
}

type SavingsEstimate struct {
	StorageBytes int64   `json:"storage_bytes"`
	TimeMinutes  float64 `json:"time_minutes"`
	CostSavings  float64 `json:"cost_savings,omitempty"`
}

type DifficultyLevel string
const (
	DifficultyEasy      DifficultyLevel = "easy"
	DifficultyModerate  DifficultyLevel = "moderate"
	DifficultyHard      DifficultyLevel = "hard"
	DifficultyExpert    DifficultyLevel = "expert"
)

// Real-time monitoring structures
type RealTimeMetrics struct {
	CurrentScan      *CurrentScanStatus `json:"current_scan,omitempty"`
	SystemMetrics    *SystemMetrics     `json:"system_metrics"`
	QueueStatus      *QueueStatus       `json:"queue_status"`
	RecentActivity   []ActivityEvent    `json:"recent_activity"`
	Alerts           []Alert            `json:"alerts"`
	LastUpdated      time.Time          `json:"last_updated"`
	mutex            sync.RWMutex
}

type CurrentScanStatus struct {
	ScanID           string        `json:"scan_id"`
	Status           string        `json:"status"`
	Progress         float64       `json:"progress"`
	CurrentFile      string        `json:"current_file"`
	FilesProcessed   int64         `json:"files_processed"`
	FilesTotal       int64         `json:"files_total"`
	DuplicatesFound  int64         `json:"duplicates_found"`
	StartTime        time.Time     `json:"start_time"`
	ElapsedTime      time.Duration `json:"elapsed_time"`
	EstimatedTimeRemaining time.Duration `json:"estimated_time_remaining"`
	ThroughputMBps   float64       `json:"throughput_mbps"`
	ErrorCount       int           `json:"error_count"`
	LastError        string        `json:"last_error,omitempty"`
}

type SystemMetrics struct {
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
	MemoryUsageMB      int64   `json:"memory_usage_mb"`
	DiskUsagePercent   float64 `json:"disk_usage_percent"`
	DiskFreeGB         float64 `json:"disk_free_gb"`
	ActiveWorkers      int     `json:"active_workers"`
	NetworkIOKBps      float64 `json:"network_io_kbps"`
	TemperatureCelsius float64 `json:"temperature_celsius,omitempty"`
}

type QueueStatus struct {
	TotalQueued        int64   `json:"total_queued"`
	TotalProcessing    int64   `json:"total_processing"`
	ProcessingRate     float64 `json:"processing_rate"`
	AverageWaitTime    time.Duration `json:"average_wait_time"`
	QueueHealth        string  `json:"queue_health"`
}

type ActivityEvent struct {
	Timestamp   time.Time              `json:"timestamp"`
	Type        ActivityEventType      `json:"type"`
	Description string                 `json:"description"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Severity    EventSeverity          `json:"severity"`
}

type ActivityEventType string
const (
	EventScanStarted     ActivityEventType = "scan_started"
	EventScanCompleted   ActivityEventType = "scan_completed"
	EventDuplicateFound  ActivityEventType = "duplicate_found"
	EventError          ActivityEventType = "error"
	EventWarning        ActivityEventType = "warning"
	EventSystemAlert    ActivityEventType = "system_alert"
	EventUserAction     ActivityEventType = "user_action"
)

type EventSeverity string
const (
	SeverityInfo     EventSeverity = "info"
	SeverityWarning  EventSeverity = "warning"
	SeverityError    EventSeverity = "error"
	SeverityCritical EventSeverity = "critical"
)

type Alert struct {
	ID          string        `json:"id"`
	Type        AlertType     `json:"type"`
	Severity    AlertSeverity `json:"severity"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Timestamp   time.Time     `json:"timestamp"`
	Acknowledged bool         `json:"acknowledged"`
	ActionRequired bool       `json:"action_required"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

type AlertType string
const (
	AlertPerformance AlertType = "performance"
	AlertStorage     AlertType = "storage"
	AlertError       AlertType = "error"
	AlertSecurity    AlertType = "security"
	AlertMaintenance AlertType = "maintenance"
)

type AlertSeverity string
const (
	AlertInfo     AlertSeverity = "info"
	AlertWarning  AlertSeverity = "warning"
	AlertError    AlertSeverity = "error"
	AlertCritical AlertSeverity = "critical"
)

// Interface definitions
type DataCollector interface {
	CollectSystemMetrics() (*SystemMetrics, error)
	CollectScanHistory(limit int) ([]ScanHistoryEntry, error)
	CollectDuplicateStats() (*DuplicateAnalysis, error)
	CollectStorageStats() (*StorageAnalysis, error)
	CollectProcessingStats() (*ProcessingStatistics, error)
}

type InsightEngine interface {
	GenerateInsights(summary *AnalyticsSummary) ([]SmartInsight, error)
	AnalyzeTrends(data []TrendDataPoint) (*TrendAnalysis, error)
	GenerateRecommendations(insights []SmartInsight) ([]Recommendation, error)
	DetectAnomalies(metrics []ResourceDataPoint) ([]Alert, error)
}

type DataVisualizer interface {
	GenerateChartData(dataType string, data interface{}) (map[string]interface{}, error)
	CreateHeatmap(densityData []DuplicateDensity) (map[string]interface{}, error)
	GenerateTimeline(timelineData *TimelineAnalysis) (map[string]interface{}, error)
}

type NotificationService interface {
	SendAlert(alert Alert) error
	SendInsight(insight SmartInsight) error
	SendRecommendation(recommendation Recommendation) error
	ConfigureChannel(channel NotificationChannel) error
}

type NotificationChannel struct {
	Type     ChannelType            `json:"type"`
	Config   map[string]interface{} `json:"config"`
	Enabled  bool                   `json:"enabled"`
	Filters  []NotificationFilter   `json:"filters"`
}

type ChannelType string
const (
	ChannelDesktop  ChannelType = "desktop"
	ChannelEmail    ChannelType = "email"
	ChannelWebhook  ChannelType = "webhook"
	ChannelSlack    ChannelType = "slack"
	ChannelPush     ChannelType = "push"
)

type NotificationFilter struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

type AnalyticsCache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl time.Duration)
	Delete(key string)
	Clear()
}

type MetricType string
const (
	MetricCPUUsage      MetricType = "cpu_usage"
	MetricMemoryUsage   MetricType = "memory_usage"
	MetricDiskUsage     MetricType = "disk_usage"
	MetricErrorRate     MetricType = "error_rate"
	MetricQueueDepth    MetricType = "queue_depth"
	MetricThroughput    MetricType = "throughput"
)

type ProcessingStatus string
const (
	StatusIdle        ProcessingStatus = "idle"
	StatusScanning    ProcessingStatus = "scanning"
	StatusClassifying ProcessingStatus = "classifying"
	StatusComparing   ProcessingStatus = "comparing"
	StatusError       ProcessingStatus = "error"
)

type HealthStatus string
const (
	HealthGood      HealthStatus = "good"
	HealthWarning   HealthStatus = "warning"
	HealthCritical  HealthStatus = "critical"
	HealthUnknown   HealthStatus = "unknown"
)

// NewAnalyticsDashboard creates a new analytics dashboard
func NewAnalyticsDashboard(config DashboardConfig) *AnalyticsDashboard {
	dashboard := &AnalyticsDashboard{
		config:          config,
		realTimeMetrics: &RealTimeMetrics{},
	}

	// Start real-time monitoring
	if config.RealTimeUpdateInterval > 0 {
		go dashboard.startRealTimeMonitoring()
	}

	return dashboard
}

// GetAnalyticsSummary returns comprehensive analytics summary
func (d *AnalyticsDashboard) GetAnalyticsSummary(ctx context.Context) (*AnalyticsSummary, error) {
	// Check cache first
	cacheKey := "analytics_summary"
	if cached, found := d.cache.Get(cacheKey); found {
		if summary, ok := cached.(*AnalyticsSummary); ok {
			return summary, nil
		}
	}

	// Collect data from all sources
	overview, err := d.collectSystemOverview()
	if err != nil {
		return nil, fmt.Errorf("collecting system overview: %w", err)
	}

	storageAnalysis, err := d.dataCollector.CollectStorageStats()
	if err != nil {
		return nil, fmt.Errorf("collecting storage stats: %w", err)
	}

	duplicateAnalysis, err := d.dataCollector.CollectDuplicateStats()
	if err != nil {
		return nil, fmt.Errorf("collecting duplicate stats: %w", err)
	}

	processingStats, err := d.dataCollector.CollectProcessingStats()
	if err != nil {
		return nil, fmt.Errorf("collecting processing stats: %w", err)
	}

	// Create summary
	summary := &AnalyticsSummary{
		Overview:        overview,
		StorageAnalysis: storageAnalysis,
		DuplicateAnalysis: duplicateAnalysis,
		ProcessingStats: processingStats,
		Timestamp:       time.Now(),
	}

	// Generate insights and recommendations
	if d.config.EnableSmartInsights && d.insightEngine != nil {
		insights, err := d.insightEngine.GenerateInsights(summary)
		if err == nil {
			summary.Insights = insights

			recommendations, err := d.insightEngine.GenerateRecommendations(insights)
			if err == nil {
				summary.Recommendations = recommendations
			}
		}
	}

	// Generate trend analysis
	if d.config.EnableTrendAnalysis {
		// This would analyze historical data for trends
		// Implementation would depend on data storage
	}

	// Cache the result
	d.cache.Set(cacheKey, summary, d.config.CacheRefreshInterval)

	return summary, nil
}

// GetRealTimeMetrics returns current real-time metrics
func (d *AnalyticsDashboard) GetRealTimeMetrics() *RealTimeMetrics {
	d.realTimeMetrics.mutex.RLock()
	defer d.realTimeMetrics.mutex.RUnlock()

	// Create a copy to avoid race conditions
	metrics := *d.realTimeMetrics
	return &metrics
}

// Helper methods

func (d *AnalyticsDashboard) collectSystemOverview() (*SystemOverview, error) {
	// This would collect basic system statistics
	// Implementation would depend on data access layer
	overview := &SystemOverview{
		SystemHealth: HealthGood,
		ProcessingStatus: StatusIdle,
	}

	return overview, nil
}

func (d *AnalyticsDashboard) startRealTimeMonitoring() {
	ticker := time.NewTicker(d.config.RealTimeUpdateInterval)
	defer ticker.Stop()

	for range ticker.C {
		d.updateRealTimeMetrics()
	}
}

func (d *AnalyticsDashboard) updateRealTimeMetrics() {
	d.realTimeMetrics.mutex.Lock()
	defer d.realTimeMetrics.mutex.Unlock()

	// Update system metrics
	if systemMetrics, err := d.dataCollector.CollectSystemMetrics(); err == nil {
		d.realTimeMetrics.SystemMetrics = systemMetrics
	}

	// Check for alerts
	d.checkAlerts()

	d.realTimeMetrics.LastUpdated = time.Now()
}

func (d *AnalyticsDashboard) checkAlerts() {
	if !d.config.EnableAlerts {
		return
	}

	var newAlerts []Alert

	// Check system metrics against thresholds
	if d.realTimeMetrics.SystemMetrics != nil {
		metrics := d.realTimeMetrics.SystemMetrics

		// CPU usage alert
		if threshold, exists := d.config.AlertThresholds[MetricCPUUsage]; exists {
			if metrics.CPUUsagePercent > threshold {
				newAlerts = append(newAlerts, Alert{
					ID:          fmt.Sprintf("cpu_high_%d", time.Now().Unix()),
					Type:        AlertPerformance,
					Severity:    AlertWarning,
					Title:       "High CPU Usage",
					Description: fmt.Sprintf("CPU usage is %.1f%%, above threshold of %.1f%%", metrics.CPUUsagePercent, threshold),
					Timestamp:   time.Now(),
					Data: map[string]interface{}{
						"current_usage": metrics.CPUUsagePercent,
						"threshold":     threshold,
					},
				})
			}
		}

		// Memory usage alert
		if threshold, exists := d.config.AlertThresholds[MetricMemoryUsage]; exists {
			if metrics.MemoryUsagePercent > threshold {
				newAlerts = append(newAlerts, Alert{
					ID:          fmt.Sprintf("memory_high_%d", time.Now().Unix()),
					Type:        AlertPerformance,
					Severity:    AlertWarning,
					Title:       "High Memory Usage",
					Description: fmt.Sprintf("Memory usage is %.1f%%, above threshold of %.1f%%", metrics.MemoryUsagePercent, threshold),
					Timestamp:   time.Now(),
					Data: map[string]interface{}{
						"current_usage": metrics.MemoryUsagePercent,
						"threshold":     threshold,
					},
				})
			}
		}
	}

	// Add new alerts to the list
	d.realTimeMetrics.Alerts = append(d.realTimeMetrics.Alerts, newAlerts...)

	// Send notifications for new alerts
	for _, alert := range newAlerts {
		if d.notificationSvc != nil {
			go d.notificationSvc.SendAlert(alert)
		}
	}

	// Keep only recent alerts (last 24 hours)
	cutoff := time.Now().Add(-24 * time.Hour)
	var recentAlerts []Alert
	for _, alert := range d.realTimeMetrics.Alerts {
		if alert.Timestamp.After(cutoff) {
			recentAlerts = append(recentAlerts, alert)
		}
	}
	d.realTimeMetrics.Alerts = recentAlerts
}

// DefaultDashboardConfig returns sensible defaults
func DefaultDashboardConfig() DashboardConfig {
	return DashboardConfig{
		RealTimeUpdateInterval:  5 * time.Second,
		CacheRefreshInterval:    5 * time.Minute,
		InsightRefreshInterval:  1 * time.Hour,

		MetricsRetentionPeriod:  30 * 24 * time.Hour, // 30 days
		EventLogRetentionPeriod: 7 * 24 * time.Hour,  // 7 days

		EnablePredictiveAnalysis: true,
		EnableTrendAnalysis:      true,
		EnableAnomalyDetection:   true,
		EnableSmartInsights:      true,

		EnableAlerts: true,
		AlertThresholds: map[MetricType]float64{
			MetricCPUUsage:    80.0,
			MetricMemoryUsage: 85.0,
			MetricDiskUsage:   90.0,
			MetricErrorRate:   5.0,
			MetricQueueDepth:  1000,
		},

		MaxConcurrentAnalyses:    4,
		EnableBackgroundProcessing: true,
		CacheSize:                100,
	}
}