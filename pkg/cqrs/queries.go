package cqrs

import (
	"context"
	"time"
)

// Query represents a query in the CQRS pattern
type Query interface {
	GetID() string
	GetType() string
	GetTimestamp() time.Time
	GetUserID() string
	Validate() error
}

// QueryHandler processes queries
type QueryHandler interface {
	Handle(ctx context.Context, query Query) (interface{}, error)
	CanHandle(queryType string) bool
}

// QueryBus routes queries to appropriate handlers
type QueryBus interface {
	Send(ctx context.Context, query Query) (interface{}, error)
	RegisterHandler(queryType string, handler QueryHandler) error
}

// BaseQuery provides common query fields
type BaseQuery struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// GetID returns the query ID
func (bq *BaseQuery) GetID() string {
	return bq.ID
}

// GetType returns the query type
func (bq *BaseQuery) GetType() string {
	return bq.Type
}

// GetTimestamp returns the query timestamp
func (bq *BaseQuery) GetTimestamp() time.Time {
	return bq.Timestamp
}

// GetUserID returns the user ID
func (bq *BaseQuery) GetUserID() string {
	return bq.UserID
}

// Scan Queries

// GetScanStatusQuery retrieves scan status
type GetScanStatusQuery struct {
	BaseQuery
	ScanID string `json:"scan_id"`
}

// Validate validates the get scan status query
func (q *GetScanStatusQuery) Validate() error {
	if q.ScanID == "" {
		return NewValidationError("scan ID is required")
	}
	return nil
}

// ListScansQuery lists scans with filtering
type ListScansQuery struct {
	BaseQuery
	Status    []string   `json:"status"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
	SortBy    string     `json:"sort_by"`
	SortOrder SortOrder  `json:"sort_order"`
}

// SortOrder defines sorting order
type SortOrder string

const (
	SortAsc  SortOrder = "asc"
	SortDesc SortOrder = "desc"
)

// Validate validates the list scans query
func (q *ListScansQuery) Validate() error {
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	if q.StartDate != nil && q.EndDate != nil && q.StartDate.After(*q.EndDate) {
		return NewValidationError("start date cannot be after end date")
	}
	return nil
}

// GetScanSummaryQuery retrieves scan summary
type GetScanSummaryQuery struct {
	BaseQuery
	ScanID string `json:"scan_id"`
}

// Validate validates the get scan summary query
func (q *GetScanSummaryQuery) Validate() error {
	if q.ScanID == "" {
		return NewValidationError("scan ID is required")
	}
	return nil
}

// Image Queries

// GetImageQuery retrieves image information
type GetImageQuery struct {
	BaseQuery
	ImageID      string   `json:"image_id"`
	IncludeEXIF  bool     `json:"include_exif"`
	IncludeHashes bool    `json:"include_hashes"`
	IncludeTags  bool     `json:"include_tags"`
	Fields       []string `json:"fields"`
}

// Validate validates the get image query
func (q *GetImageQuery) Validate() error {
	if q.ImageID == "" {
		return NewValidationError("image ID is required")
	}
	return nil
}

// SearchImagesQuery searches for images
type SearchImagesQuery struct {
	BaseQuery
	SearchTerm    string                 `json:"search_term"`
	Filters       map[string]interface{} `json:"filters"`
	Tags          []string               `json:"tags"`
	SizeRange     *SizeRange             `json:"size_range"`
	DateRange     *DateRange             `json:"date_range"`
	DimensionRange *DimensionRange       `json:"dimension_range"`
	HasDuplicates *bool                  `json:"has_duplicates"`
	Classification []string              `json:"classification"`
	Limit         int                    `json:"limit"`
	Offset        int                    `json:"offset"`
	SortBy        string                 `json:"sort_by"`
	SortOrder     SortOrder              `json:"sort_order"`
}

// SizeRange defines a file size range
type SizeRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

// DateRange defines a date range
type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// DimensionRange defines image dimension ranges
type DimensionRange struct {
	WidthMin  int `json:"width_min"`
	WidthMax  int `json:"width_max"`
	HeightMin int `json:"height_min"`
	HeightMax int `json:"height_max"`
}

// Validate validates the search images query
func (q *SearchImagesQuery) Validate() error {
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	if q.SizeRange != nil && q.SizeRange.Min > q.SizeRange.Max {
		return NewValidationError("size range min cannot be greater than max")
	}
	if q.DimensionRange != nil {
		if q.DimensionRange.WidthMin > q.DimensionRange.WidthMax {
			return NewValidationError("width range min cannot be greater than max")
		}
		if q.DimensionRange.HeightMin > q.DimensionRange.HeightMax {
			return NewValidationError("height range min cannot be greater than max")
		}
	}
	return nil
}

// GetImagesByHashQuery finds images by hash
type GetImagesByHashQuery struct {
	BaseQuery
	Hash      string  `json:"hash"`
	Algorithm string  `json:"algorithm"`
	Threshold float64 `json:"threshold"`
	Limit     int     `json:"limit"`
}

// Validate validates the get images by hash query
func (q *GetImagesByHashQuery) Validate() error {
	if q.Hash == "" {
		return NewValidationError("hash is required")
	}
	if q.Threshold < 0 || q.Threshold > 1 {
		return NewValidationError("threshold must be between 0 and 1")
	}
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	return nil
}

// Classification Queries

// GetClassificationQuery retrieves classification results
type GetClassificationQuery struct {
	BaseQuery
	ImageID string `json:"image_id"`
	ModelID string `json:"model_id,omitempty"`
}

// Validate validates the get classification query
func (q *GetClassificationQuery) Validate() error {
	if q.ImageID == "" {
		return NewValidationError("image ID is required")
	}
	return nil
}

// GetClassificationHistoryQuery retrieves classification history
type GetClassificationHistoryQuery struct {
	BaseQuery
	ImageID   string     `json:"image_id"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

// Validate validates the get classification history query
func (q *GetClassificationHistoryQuery) Validate() error {
	if q.ImageID == "" {
		return NewValidationError("image ID is required")
	}
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	return nil
}

// GetModelInfoQuery retrieves model information
type GetModelInfoQuery struct {
	BaseQuery
	ModelID string `json:"model_id"`
}

// Validate validates the get model info query
func (q *GetModelInfoQuery) Validate() error {
	if q.ModelID == "" {
		return NewValidationError("model ID is required")
	}
	return nil
}

// ListModelsQuery lists available models
type ListModelsQuery struct {
	BaseQuery
	Provider    string   `json:"provider"`
	Categories  []string `json:"categories"`
	Active      *bool    `json:"active"`
	Limit       int      `json:"limit"`
	Offset      int      `json:"offset"`
}

// Validate validates the list models query
func (q *ListModelsQuery) Validate() error {
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	return nil
}

// Duplicate Queries

// GetDuplicatesQuery retrieves duplicate groups
type GetDuplicatesQuery struct {
	BaseQuery
	ScanID       string    `json:"scan_id"`
	MinSimilarity float64  `json:"min_similarity"`
	MaxSimilarity float64  `json:"max_similarity"`
	Status       []string  `json:"status"`
	Algorithm    string    `json:"algorithm"`
	GroupSize    *int      `json:"group_size"`
	Limit        int       `json:"limit"`
	Offset       int       `json:"offset"`
	SortBy       string    `json:"sort_by"`
	SortOrder    SortOrder `json:"sort_order"`
}

// Validate validates the get duplicates query
func (q *GetDuplicatesQuery) Validate() error {
	if q.MinSimilarity < 0 || q.MinSimilarity > 1 {
		return NewValidationError("min similarity must be between 0 and 1")
	}
	if q.MaxSimilarity < 0 || q.MaxSimilarity > 1 {
		return NewValidationError("max similarity must be between 0 and 1")
	}
	if q.MinSimilarity > q.MaxSimilarity {
		return NewValidationError("min similarity cannot be greater than max similarity")
	}
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	return nil
}

// GetSimilarImagesQuery finds similar images
type GetSimilarImagesQuery struct {
	BaseQuery
	ImageID   string  `json:"image_id"`
	Threshold float64 `json:"threshold"`
	Algorithm string  `json:"algorithm"`
	Limit     int     `json:"limit"`
}

// Validate validates the get similar images query
func (q *GetSimilarImagesQuery) Validate() error {
	if q.ImageID == "" {
		return NewValidationError("image ID is required")
	}
	if q.Threshold < 0 || q.Threshold > 1 {
		return NewValidationError("threshold must be between 0 and 1")
	}
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	return nil
}

// GetDuplicateGroupQuery retrieves a specific duplicate group
type GetDuplicateGroupQuery struct {
	BaseQuery
	GroupID       string `json:"group_id"`
	IncludeImages bool   `json:"include_images"`
	IncludeStats  bool   `json:"include_stats"`
}

// Validate validates the get duplicate group query
func (q *GetDuplicateGroupQuery) Validate() error {
	if q.GroupID == "" {
		return NewValidationError("group ID is required")
	}
	return nil
}

// Statistics Queries

// GetDashboardStatsQuery retrieves dashboard statistics
type GetDashboardStatsQuery struct {
	BaseQuery
	TimeRange   TimeRange `json:"time_range"`
	Granularity string    `json:"granularity"`
}

// TimeRange defines time range options
type TimeRange string

const (
	TimeRangeLastHour    TimeRange = "last_hour"
	TimeRangeLastDay     TimeRange = "last_day"
	TimeRangeLastWeek    TimeRange = "last_week"
	TimeRangeLastMonth   TimeRange = "last_month"
	TimeRangeLastYear    TimeRange = "last_year"
	TimeRangeCustom      TimeRange = "custom"
)

// Validate validates the get dashboard stats query
func (q *GetDashboardStatsQuery) Validate() error {
	return nil
}

// GetScanStatsQuery retrieves scan statistics
type GetScanStatsQuery struct {
	BaseQuery
	ScanID      string     `json:"scan_id"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	GroupBy     string     `json:"group_by"`
	Metrics     []string   `json:"metrics"`
}

// Validate validates the get scan stats query
func (q *GetScanStatsQuery) Validate() error {
	if q.StartDate != nil && q.EndDate != nil && q.StartDate.After(*q.EndDate) {
		return NewValidationError("start date cannot be after end date")
	}
	return nil
}

// GetPerformanceStatsQuery retrieves performance statistics
type GetPerformanceStatsQuery struct {
	BaseQuery
	Component   string     `json:"component"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Metrics     []string   `json:"metrics"`
	Granularity string     `json:"granularity"`
}

// Validate validates the get performance stats query
func (q *GetPerformanceStatsQuery) Validate() error {
	if q.StartDate != nil && q.EndDate != nil && q.StartDate.After(*q.EndDate) {
		return NewValidationError("start date cannot be after end date")
	}
	return nil
}

// System Queries

// GetSystemHealthQuery retrieves system health information
type GetSystemHealthQuery struct {
	BaseQuery
	Components []string `json:"components"`
	Deep       bool     `json:"deep"`
}

// Validate validates the get system health query
func (q *GetSystemHealthQuery) Validate() error {
	return nil
}

// GetSystemConfigQuery retrieves system configuration
type GetSystemConfigQuery struct {
	BaseQuery
	Section string   `json:"section"`
	Keys    []string `json:"keys"`
}

// Validate validates the get system config query
func (q *GetSystemConfigQuery) Validate() error {
	return nil
}

// GetAuditLogQuery retrieves audit log entries
type GetAuditLogQuery struct {
	BaseQuery
	Component   string     `json:"component"`
	Action      string     `json:"action"`
	UserID      string     `json:"user_id_filter"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Severity    []string   `json:"severity"`
	Limit       int        `json:"limit"`
	Offset      int        `json:"offset"`
}

// Validate validates the get audit log query
func (q *GetAuditLogQuery) Validate() error {
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	if q.StartDate != nil && q.EndDate != nil && q.StartDate.After(*q.EndDate) {
		return NewValidationError("start date cannot be after end date")
	}
	return nil
}

// User Queries

// GetUserPreferencesQuery retrieves user preferences
type GetUserPreferencesQuery struct {
	BaseQuery
	Section string   `json:"section"`
	Keys    []string `json:"keys"`
}

// Validate validates the get user preferences query
func (q *GetUserPreferencesQuery) Validate() error {
	return nil
}

// GetUserActivityQuery retrieves user activity
type GetUserActivityQuery struct {
	BaseQuery
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Actions   []string   `json:"actions"`
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
}

// Validate validates the get user activity query
func (q *GetUserActivityQuery) Validate() error {
	if q.Limit < 0 {
		return NewValidationError("limit cannot be negative")
	}
	if q.Offset < 0 {
		return NewValidationError("offset cannot be negative")
	}
	if q.StartDate != nil && q.EndDate != nil && q.StartDate.After(*q.EndDate) {
		return NewValidationError("start date cannot be after end date")
	}
	return nil
}

// Query Results

// QueryResult represents a query result
type QueryResult struct {
	Data      interface{}            `json:"data"`
	Metadata  map[string]interface{} `json:"metadata"`
	Total     int64                  `json:"total,omitempty"`
	Count     int                    `json:"count"`
	Timestamp time.Time              `json:"timestamp"`
	CacheHit  bool                   `json:"cache_hit"`
	Duration  time.Duration          `json:"duration"`
}

// PagedResult represents a paged query result
type PagedResult struct {
	Items    []interface{} `json:"items"`
	Total    int64         `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
	HasMore  bool          `json:"has_more"`
}

// AggregatedResult represents aggregated query results
type AggregatedResult struct {
	Aggregations map[string]interface{} `json:"aggregations"`
	Buckets      []Bucket               `json:"buckets"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// Bucket represents an aggregation bucket
type Bucket struct {
	Key   interface{} `json:"key"`
	Count int64       `json:"count"`
	Value interface{} `json:"value,omitempty"`
}

// Query Factory

// QueryFactory creates queries
type QueryFactory struct{}

// NewQueryFactory creates a new query factory
func NewQueryFactory() *QueryFactory {
	return &QueryFactory{}
}

// CreateQuery creates a query of the specified type
func (qf *QueryFactory) CreateQuery(queryType string, userID string, data map[string]interface{}) (Query, error) {
	baseQuery := BaseQuery{
		ID:        uuid.New().String(),
		Type:      queryType,
		Timestamp: time.Now(),
		UserID:    userID,
		Metadata:  make(map[string]interface{}),
	}

	switch queryType {
	case "get_scan_status":
		query := &GetScanStatusQuery{BaseQuery: baseQuery}
		if err := qf.populateQuery(query, data); err != nil {
			return nil, err
		}
		return query, nil

	case "list_scans":
		query := &ListScansQuery{BaseQuery: baseQuery}
		if err := qf.populateQuery(query, data); err != nil {
			return nil, err
		}
		return query, nil

	case "search_images":
		query := &SearchImagesQuery{BaseQuery: baseQuery}
		if err := qf.populateQuery(query, data); err != nil {
			return nil, err
		}
		return query, nil

	case "get_duplicates":
		query := &GetDuplicatesQuery{BaseQuery: baseQuery}
		if err := qf.populateQuery(query, data); err != nil {
			return nil, err
		}
		return query, nil

	default:
		return nil, NewValidationError("unknown query type: " + queryType)
	}
}

// populateQuery populates a query with data
func (qf *QueryFactory) populateQuery(query interface{}, data map[string]interface{}) error {
	// This would use reflection or a mapping library to populate the query
	// For simplicity, this is a placeholder implementation
	return nil
}