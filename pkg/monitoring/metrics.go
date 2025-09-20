package monitoring

import (
	"runtime"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/workerpool"
)

// MetricsCollector aggregates various application metrics
type MetricsCollector struct {
	systemMetrics    SystemMetrics
	appMetrics       ApplicationMetrics
	performanceMetrics PerformanceMetrics
	mutex           sync.RWMutex
	startTime       time.Time
}

// SystemMetrics tracks system-level performance
type SystemMetrics struct {
	CPUUsage         float64
	MemoryUsage      uint64
	MemoryTotal      uint64
	GoroutineCount   int
	GCPauses         []time.Duration
	HeapSize         uint64
	LastUpdated      time.Time
}

// ApplicationMetrics tracks application-specific metrics
type ApplicationMetrics struct {
	// Image processing
	ImagesProcessed     int64
	ImagesPerSecond     float64
	AverageProcessTime  time.Duration
	ProcessingErrors    int64

	// Hash operations
	HashesComputed      int64
	HashComparisons     int64
	DuplicatesFound     int64
	AverageHashTime     time.Duration

	// Classification
	ClassificationsRequested int64
	ClassificationsCompleted int64
	ClassificationErrors     int64
	AverageClassificationTime time.Duration

	// Database operations
	DatabaseQueries      int64
	DatabaseErrors       int64
	AverageQueryTime     time.Duration

	LastUpdated         time.Time
}

// PerformanceMetrics tracks performance-related metrics
type PerformanceMetrics struct {
	// Response times
	P50ResponseTime time.Duration
	P95ResponseTime time.Duration
	P99ResponseTime time.Duration

	// Throughput
	RequestsPerSecond   float64
	TransactionsPerSecond float64

	// Queue metrics
	QueueDepth         int64
	AverageWaitTime    time.Duration

	// Error rates
	ErrorRate          float64
	TimeoutRate        float64

	LastUpdated        time.Time
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		startTime: time.Now(),
	}
}

// GetSystemMetrics returns current system metrics
func (mc *MetricsCollector) GetSystemMetrics() SystemMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	mc.updateSystemMetrics()
	return mc.systemMetrics
}

// GetApplicationMetrics returns current application metrics
func (mc *MetricsCollector) GetApplicationMetrics() ApplicationMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	return mc.appMetrics
}

// GetPerformanceMetrics returns current performance metrics
func (mc *MetricsCollector) GetPerformanceMetrics() PerformanceMetrics {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	return mc.performanceMetrics
}

// updateSystemMetrics refreshes system-level metrics
func (mc *MetricsCollector) updateSystemMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	mc.systemMetrics.MemoryUsage = m.Alloc
	mc.systemMetrics.MemoryTotal = m.Sys
	mc.systemMetrics.GoroutineCount = runtime.NumGoroutine()
	mc.systemMetrics.HeapSize = m.HeapAlloc
	mc.systemMetrics.LastUpdated = time.Now()

	// Collect recent GC pauses
	if len(m.PauseNs) > 0 {
		mc.systemMetrics.GCPauses = make([]time.Duration, len(m.PauseNs))
		for i, pause := range m.PauseNs {
			mc.systemMetrics.GCPauses[i] = time.Duration(pause)
		}
	}
}

// RecordImageProcessed increments image processing counters
func (mc *MetricsCollector) RecordImageProcessed(processingTime time.Duration) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.appMetrics.ImagesProcessed++
	mc.updateAverageProcessTime(processingTime)
	mc.updateImagesPerSecond()
	mc.appMetrics.LastUpdated = time.Now()
}

// RecordImageProcessingError increments error counters
func (mc *MetricsCollector) RecordImageProcessingError() {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.appMetrics.ProcessingErrors++
	mc.appMetrics.LastUpdated = time.Now()
}

// RecordHashComputed increments hash computation counters
func (mc *MetricsCollector) RecordHashComputed(hashTime time.Duration) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.appMetrics.HashesComputed++
	mc.updateAverageHashTime(hashTime)
	mc.appMetrics.LastUpdated = time.Now()
}

// RecordDuplicateFound increments duplicate detection counters
func (mc *MetricsCollector) RecordDuplicateFound() {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.appMetrics.DuplicatesFound++
	mc.appMetrics.LastUpdated = time.Now()
}

// RecordClassification records classification metrics
func (mc *MetricsCollector) RecordClassification(duration time.Duration, success bool) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.appMetrics.ClassificationsRequested++
	if success {
		mc.appMetrics.ClassificationsCompleted++
		mc.updateAverageClassificationTime(duration)
	} else {
		mc.appMetrics.ClassificationErrors++
	}
	mc.appMetrics.LastUpdated = time.Now()
}

// RecordDatabaseQuery records database operation metrics
func (mc *MetricsCollector) RecordDatabaseQuery(duration time.Duration, success bool) {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	mc.appMetrics.DatabaseQueries++
	if success {
		mc.updateAverageQueryTime(duration)
	} else {
		mc.appMetrics.DatabaseErrors++
	}
	mc.appMetrics.LastUpdated = time.Now()
}

// updateAverageProcessTime updates the running average processing time
func (mc *MetricsCollector) updateAverageProcessTime(duration time.Duration) {
	if mc.appMetrics.AverageProcessTime == 0 {
		mc.appMetrics.AverageProcessTime = duration
	} else {
		// Exponential moving average
		alpha := 0.1
		mc.appMetrics.AverageProcessTime = time.Duration(
			float64(mc.appMetrics.AverageProcessTime)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

// updateAverageHashTime updates the running average hash computation time
func (mc *MetricsCollector) updateAverageHashTime(duration time.Duration) {
	if mc.appMetrics.AverageHashTime == 0 {
		mc.appMetrics.AverageHashTime = duration
	} else {
		alpha := 0.1
		mc.appMetrics.AverageHashTime = time.Duration(
			float64(mc.appMetrics.AverageHashTime)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

// updateAverageClassificationTime updates the running average classification time
func (mc *MetricsCollector) updateAverageClassificationTime(duration time.Duration) {
	if mc.appMetrics.AverageClassificationTime == 0 {
		mc.appMetrics.AverageClassificationTime = duration
	} else {
		alpha := 0.1
		mc.appMetrics.AverageClassificationTime = time.Duration(
			float64(mc.appMetrics.AverageClassificationTime)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

// updateAverageQueryTime updates the running average database query time
func (mc *MetricsCollector) updateAverageQueryTime(duration time.Duration) {
	if mc.appMetrics.AverageQueryTime == 0 {
		mc.appMetrics.AverageQueryTime = duration
	} else {
		alpha := 0.1
		mc.appMetrics.AverageQueryTime = time.Duration(
			float64(mc.appMetrics.AverageQueryTime)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

// updateImagesPerSecond calculates the current images per second rate
func (mc *MetricsCollector) updateImagesPerSecond() {
	elapsed := time.Since(mc.startTime).Seconds()
	if elapsed > 0 {
		mc.appMetrics.ImagesPerSecond = float64(mc.appMetrics.ImagesProcessed) / elapsed
	}
}

// GetUptime returns the application uptime
func (mc *MetricsCollector) GetUptime() time.Duration {
	return time.Since(mc.startTime)
}

// GetSummary returns a comprehensive summary of all metrics
func (mc *MetricsCollector) GetSummary() MetricsSummary {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	mc.updateSystemMetrics()

	return MetricsSummary{
		Uptime:         mc.GetUptime(),
		System:         mc.systemMetrics,
		Application:    mc.appMetrics,
		Performance:    mc.performanceMetrics,
		GeneratedAt:    time.Now(),
	}
}

// MetricsSummary provides a complete snapshot of all metrics
type MetricsSummary struct {
	Uptime      time.Duration      `json:"uptime"`
	System      SystemMetrics      `json:"system"`
	Application ApplicationMetrics `json:"application"`
	Performance PerformanceMetrics `json:"performance"`
	GeneratedAt time.Time          `json:"generated_at"`
}

// HealthChecker provides health check functionality
type HealthChecker struct {
	metricsCollector *MetricsCollector
	checks          map[string]HealthCheck
	mutex           sync.RWMutex
}

// HealthCheck represents a single health check
type HealthCheck struct {
	Name        string
	Status      HealthStatus
	Message     string
	LastChecked time.Time
	CheckFunc   func() HealthCheckResult
}

// HealthStatus represents the status of a health check
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	Status  HealthStatus
	Message string
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(metricsCollector *MetricsCollector) *HealthChecker {
	return &HealthChecker{
		metricsCollector: metricsCollector,
		checks:          make(map[string]HealthCheck),
	}
}

// RegisterCheck registers a new health check
func (hc *HealthChecker) RegisterCheck(name string, checkFunc func() HealthCheckResult) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	hc.checks[name] = HealthCheck{
		Name:      name,
		CheckFunc: checkFunc,
	}
}

// RunChecks executes all registered health checks
func (hc *HealthChecker) RunChecks() map[string]HealthCheck {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	results := make(map[string]HealthCheck)

	for name, check := range hc.checks {
		result := check.CheckFunc()
		check.Status = result.Status
		check.Message = result.Message
		check.LastChecked = time.Now()

		hc.checks[name] = check
		results[name] = check
	}

	return results
}

// GetOverallHealth returns the overall health status
func (hc *HealthChecker) GetOverallHealth() HealthStatus {
	checks := hc.RunChecks()

	hasUnhealthy := false
	hasDegraded := false

	for _, check := range checks {
		switch check.Status {
		case HealthStatusUnhealthy:
			hasUnhealthy = true
		case HealthStatusDegraded:
			hasDegraded = true
		}
	}

	if hasUnhealthy {
		return HealthStatusUnhealthy
	}
	if hasDegraded {
		return HealthStatusDegraded
	}
	return HealthStatusHealthy
}