package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/szehnder/imagehoarder/pkg/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectionConfig holds database connection configuration
type ConnectionConfig struct {
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration

	// Health check settings
	HealthCheckInterval time.Duration
	QueryTimeout        time.Duration

	// Performance settings
	PreparedStatements bool
	LogLevel          logger.LogLevel
}

// DefaultConnectionConfig returns optimized default settings
func DefaultConnectionConfig() ConnectionConfig {
	return ConnectionConfig{
		MaxIdleConns:        10,
		MaxOpenConns:        100,
		ConnMaxLifetime:     time.Hour,
		ConnMaxIdleTime:     10 * time.Minute,
		HealthCheckInterval: 30 * time.Second,
		QueryTimeout:        30 * time.Second,
		PreparedStatements:  true,
		LogLevel:           logger.Warn,
	}
}

// ConnectionManager manages database connections with health monitoring
type ConnectionManager struct {
	db     *gorm.DB
	sqlDB  *sql.DB
	config ConnectionConfig

	// Read/write separation
	readerDB  *gorm.DB
	readerSQL *sql.DB

	// Adaptive pooling
	adaptivePool *AdaptivePool

	healthCheck *HealthCheck
	metrics     *ConnectionMetrics
}

// ConnectionMetrics tracks database connection performance
type ConnectionMetrics struct {
	ActiveConnections int
	IdleConnections   int
	WaitCount         int64
	WaitDuration      time.Duration
	MaxIdleClosed     int64
	MaxLifetimeClosed int64

	// Query metrics
	QueriesTotal     int64
	QueriesSucceeded int64
	QueriesFailed    int64
	QueryDuration    time.Duration

	lastUpdated time.Time
}

// HealthCheck monitors database connection health
type HealthCheck struct {
	manager  *ConnectionManager
	stopChan chan struct{}
}

// NewConnectionManager creates an optimized database connection
func NewConnectionManager(appConfig config.AppConfig, connConfig ConnectionConfig) (*ConnectionManager, error) {
	// Create custom logger
	customLogger := logger.New(
		logger.NewWriter(logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  connConfig.LogLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		}),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  connConfig.LogLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	// Configure GORM with optimizations
	gormConfig := &gorm.Config{
		Logger:                 customLogger,
		PrepareStmt:           connConfig.PreparedStatements,
		DisableForeignKeyConstraintWhenMigrating: true,

		// Optimize query performance
		QueryFields: true, // Select only necessary fields

		// Disable default transaction for single operations
		SkipDefaultTransaction: true,
	}

	// Open database connection
	db, err := gorm.Open(postgres.Open(appConfig.PSQLConnectionString()), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB for connection pool configuration
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxIdleConns(connConfig.MaxIdleConns)
	sqlDB.SetMaxOpenConns(connConfig.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(connConfig.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connConfig.ConnMaxIdleTime)

	manager := &ConnectionManager{
		db:      db,
		sqlDB:   sqlDB,
		config:  connConfig,
		metrics: &ConnectionMetrics{},
	}

	// Setup adaptive pooling
	manager.adaptivePool = NewAdaptivePool(manager)
	go manager.adaptivePool.MonitorAndAdjust()

	// Start health check
	manager.healthCheck = &HealthCheck{
		manager:  manager,
		stopChan: make(chan struct{}),
	}
	go manager.healthCheck.start()

	return manager, nil
}

// GetDB returns the GORM database instance
func (cm *ConnectionManager) GetDB() *gorm.DB {
	return cm.db
}

// GetMetrics returns current connection metrics
func (cm *ConnectionManager) GetMetrics() ConnectionMetrics {
	cm.updateMetrics()
	return *cm.metrics
}

// updateMetrics refreshes connection metrics
func (cm *ConnectionManager) updateMetrics() {
	stats := cm.sqlDB.Stats()

	cm.metrics.ActiveConnections = stats.OpenConnections - stats.Idle
	cm.metrics.IdleConnections = stats.Idle
	cm.metrics.WaitCount = stats.WaitCount
	cm.metrics.WaitDuration = stats.WaitDuration
	cm.metrics.MaxIdleClosed = stats.MaxIdleClosed
	cm.metrics.MaxLifetimeClosed = stats.MaxLifetimeClosed
	cm.metrics.lastUpdated = time.Now()
}

// IsHealthy checks if the database connection is healthy
func (cm *ConnectionManager) IsHealthy() bool {
	ctx, cancel := context.WithTimeout(context.Background(), cm.config.QueryTimeout)
	defer cancel()

	return cm.sqlDB.PingContext(ctx) == nil
}

// OptimizeForWorkload adjusts connection settings based on workload type
func (cm *ConnectionManager) OptimizeForWorkload(workloadType string) error {
	var newConfig ConnectionConfig

	switch workloadType {
	case "heavy_read":
		newConfig = ConnectionConfig{
			MaxIdleConns:    20,
			MaxOpenConns:    200,
			ConnMaxLifetime: 2 * time.Hour,
			ConnMaxIdleTime: 30 * time.Minute,
		}
	case "heavy_write":
		newConfig = ConnectionConfig{
			MaxIdleConns:    5,
			MaxOpenConns:    50,
			ConnMaxLifetime: 30 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
		}
	case "batch_processing":
		newConfig = ConnectionConfig{
			MaxIdleConns:    2,
			MaxOpenConns:    10,
			ConnMaxLifetime: time.Hour,
			ConnMaxIdleTime: 10 * time.Minute,
		}
	default:
		return fmt.Errorf("unknown workload type: %s", workloadType)
	}

	// Apply new configuration
	cm.sqlDB.SetMaxIdleConns(newConfig.MaxIdleConns)
	cm.sqlDB.SetMaxOpenConns(newConfig.MaxOpenConns)
	cm.sqlDB.SetConnMaxLifetime(newConfig.ConnMaxLifetime)
	cm.sqlDB.SetConnMaxIdleTime(newConfig.ConnMaxIdleTime)

	cm.config = newConfig
	return nil
}

// Close gracefully closes the database connection
func (cm *ConnectionManager) Close() error {
	// Stop health check
	close(cm.healthCheck.stopChan)

	// Close database connection
	return cm.sqlDB.Close()
}

// start begins the health check routine
func (hc *HealthCheck) start() {
	ticker := time.NewTicker(hc.manager.config.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hc.performHealthCheck()
		case <-hc.stopChan:
			return
		}
	}
}

// performHealthCheck executes a health check and logs results
func (hc *HealthCheck) performHealthCheck() {
	start := time.Now()
	healthy := hc.manager.IsHealthy()
	duration := time.Since(start)

	if !healthy {
		// Log unhealthy state and potentially take corrective action
		fmt.Printf("Database health check failed (took %v)\n", duration)
		// Could implement auto-reconnection logic here
	}

	// Update metrics
	hc.manager.updateMetrics()
}

// QueryOptimizer provides query optimization utilities
type QueryOptimizer struct {
	db *gorm.DB
}

// NewQueryOptimizer creates a new query optimizer
func NewQueryOptimizer(db *gorm.DB) *QueryOptimizer {
	return &QueryOptimizer{db: db}
}

// OptimizeQuery applies optimization hints to a query
func (qo *QueryOptimizer) OptimizeQuery(query *gorm.DB, hints QueryHints) *gorm.DB {
	optimized := query

	// Apply index hints
	if len(hints.UseIndex) > 0 {
		for _, index := range hints.UseIndex {
			optimized = optimized.Hint(fmt.Sprintf("USE INDEX (%s)", index))
		}
	}

	// Apply JOIN hints
	if hints.UseHashJoin {
		optimized = optimized.Hint("USE_HASH_JOIN")
	}

	// Apply ordering optimization
	if hints.OptimizeOrder {
		optimized = optimized.Hint("ORDER_OPTIMIZE")
	}

	// Set query timeout
	if hints.TimeoutSeconds > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(hints.TimeoutSeconds)*time.Second)
		defer cancel()
		optimized = optimized.WithContext(ctx)
	}

	return optimized
}

// QueryHints contains optimization hints for queries
type QueryHints struct {
	UseIndex       []string
	UseHashJoin    bool
	OptimizeOrder  bool
	TimeoutSeconds int
	SelectFields   []string
}

// CreateCoveringIndex creates a covering index for common query patterns
func (qo *QueryOptimizer) CreateCoveringIndex(tableName string, columns []string, includeColumns []string) error {
	indexName := fmt.Sprintf("idx_%s_%s_covering", tableName, columns[0])

	var sql string
	if len(includeColumns) > 0 {
		sql = fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s) INCLUDE (%s)",
			indexName, tableName,
			joinColumns(columns),
			joinColumns(includeColumns))
	} else {
		sql = fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s (%s)",
			indexName, tableName, joinColumns(columns))
	}

	return qo.db.Exec(sql).Error
}

// AnalyzeQueryPlan returns the query execution plan
func (qo *QueryOptimizer) AnalyzeQueryPlan(query string) (string, error) {
	var plan string
	err := qo.db.Raw("EXPLAIN ANALYZE " + query).Scan(&plan).Error
	return plan, err
}

// Helper function to join column names
func joinColumns(columns []string) string {
	result := ""
	for i, col := range columns {
		if i > 0 {
			result += ", "
		}
		result += col
	}
	return result
}

// AdaptivePool manages dynamic connection pool sizing
type AdaptivePool struct {
	manager         *ConnectionManager
	currentLoad     float64
	targetLatency   time.Duration
	lastAdjustment  time.Time
	adjustmentChan  chan PoolAdjustment
}

// PoolAdjustment represents a pool size adjustment
type PoolAdjustment struct {
	MaxOpenConns int
	MaxIdleConns int
	Reason       string
}

// NewAdaptivePool creates a new adaptive connection pool
func NewAdaptivePool(manager *ConnectionManager) *AdaptivePool {
	return &AdaptivePool{
		manager:        manager,
		targetLatency:  100 * time.Millisecond,
		adjustmentChan: make(chan PoolAdjustment, 10),
	}
}

// MonitorAndAdjust continuously monitors performance and adjusts pool size
func (ap *AdaptivePool) MonitorAndAdjust() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ap.evaluateAndAdjust()
		case adjustment := <-ap.adjustmentChan:
			ap.applyAdjustment(adjustment)
		}
	}
}

// evaluateAndAdjust analyzes current performance and adjusts pool size
func (ap *AdaptivePool) evaluateAndAdjust() {
	metrics := ap.manager.GetMetrics()

	// Calculate current load
	loadRatio := float64(metrics.ActiveConnections) / float64(ap.manager.config.MaxOpenConns)

	// Determine if adjustment is needed
	var adjustment PoolAdjustment
	if metrics.WaitCount > 100 && loadRatio > 0.8 {
		// High contention, increase pool size
		adjustment = PoolAdjustment{
			MaxOpenConns: min(ap.manager.config.MaxOpenConns*2, 500),
			MaxIdleConns: min(ap.manager.config.MaxIdleConns*2, 50),
			Reason:       "High contention detected",
		}
	} else if metrics.WaitCount == 0 && loadRatio < 0.3 {
		// Low utilization, decrease pool size
		adjustment = PoolAdjustment{
			MaxOpenConns: max(ap.manager.config.MaxOpenConns/2, 10),
			MaxIdleConns: max(ap.manager.config.MaxIdleConns/2, 2),
			Reason:       "Low utilization detected",
		}
	}

	if adjustment.MaxOpenConns > 0 {
		ap.adjustmentChan <- adjustment
	}
}

// applyAdjustment applies a pool size adjustment
func (ap *AdaptivePool) applyAdjustment(adjustment PoolAdjustment) {
	// Prevent too frequent adjustments
	if time.Since(ap.lastAdjustment) < 5*time.Minute {
		return
	}

	ap.manager.sqlDB.SetMaxOpenConns(adjustment.MaxOpenConns)
	ap.manager.sqlDB.SetMaxIdleConns(adjustment.MaxIdleConns)
	ap.manager.config.MaxOpenConns = adjustment.MaxOpenConns
	ap.manager.config.MaxIdleConns = adjustment.MaxIdleConns
	ap.lastAdjustment = time.Now()

	fmt.Printf("Adaptive pool adjustment: %s (MaxOpen: %d, MaxIdle: %d)\n",
		adjustment.Reason, adjustment.MaxOpenConns, adjustment.MaxIdleConns)
}

// GetReaderDB returns a read-optimized database connection
func (cm *ConnectionManager) GetReaderDB() *gorm.DB {
	if cm.readerDB != nil {
		return cm.readerDB
	}
	return cm.db // Fall back to primary DB if no reader configured
}

// SetupReadReplica configures a read replica connection
func (cm *ConnectionManager) SetupReadReplica(readerConnectionString string) error {
	// Configure read-optimized GORM settings
	gormConfig := &gorm.Config{
		Logger:                 cm.db.Logger,
		PrepareStmt:           true,
		SkipDefaultTransaction: true,
		QueryFields:           true,
	}

	// Open read replica connection
	readerDB, err := gorm.Open(postgres.Open(readerConnectionString), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to read replica: %w", err)
	}

	readerSQL, err := readerDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get read replica sql.DB: %w", err)
	}

	// Configure read replica with higher connection limits
	readerSQL.SetMaxIdleConns(cm.config.MaxIdleConns * 2)
	readerSQL.SetMaxOpenConns(cm.config.MaxOpenConns * 2)
	readerSQL.SetConnMaxLifetime(cm.config.ConnMaxLifetime)
	readerSQL.SetConnMaxIdleTime(cm.config.ConnMaxIdleTime)

	cm.readerDB = readerDB
	cm.readerSQL = readerSQL

	return nil
}

// Helper functions for min/max
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}