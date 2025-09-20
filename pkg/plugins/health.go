package plugins

import (
	"context"
	"sync"
	"time"
)

// HealthMonitor monitors the health of all registered plugins
type HealthMonitor struct {
	registry       *Registry
	healthChecks   map[string]*HealthCheck
	alertThresholds AlertThresholds
	alertHandlers  []AlertHandler
	ticker         *time.Ticker
	stopChan       chan struct{}
	mutex          sync.RWMutex
	running        bool
}

// HealthCheck tracks health status for a specific plugin
type HealthCheck struct {
	PluginName    string
	LastCheck     time.Time
	Status        HealthStatus
	CheckInterval time.Duration
	FailureCount  int
	MaxFailures   int
	CircuitBreaker *CircuitBreaker
}

// AlertThresholds defines when to trigger alerts
type AlertThresholds struct {
	FailureCount        int
	ResponseTimeMs      int64
	MemoryUsageMB       int64
	ErrorRate           float64
	ConsecutiveFailures int
}

// AlertHandler processes health alerts
type AlertHandler interface {
	HandleAlert(alert HealthAlert) error
}

// HealthAlert represents a health-related alert
type HealthAlert struct {
	PluginName  string
	AlertType   AlertType
	Severity    AlertSeverity
	Message     string
	Timestamp   time.Time
	Metadata    map[string]interface{}
	Suggestions []string
}

// AlertType defines the type of alert
type AlertType string

const (
	AlertTypeHealthCheck AlertType = "health_check"
	AlertTypePerformance AlertType = "performance"
	AlertTypeResource    AlertType = "resource"
	AlertTypeError       AlertType = "error"
	AlertTypeAvailability AlertType = "availability"
)

// AlertSeverity defines alert severity levels
type AlertSeverity int

const (
	SeverityInfo AlertSeverity = iota
	SeverityWarning
	SeverityCritical
	SeverityEmergency
)

// CircuitBreaker implements the circuit breaker pattern for plugins
type CircuitBreaker struct {
	State            CircuitState
	FailureThreshold int
	FailureCount     int
	LastFailureTime  time.Time
	Timeout          time.Duration
	mutex            sync.RWMutex
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

// NewHealthMonitor creates a new health monitor
func NewHealthMonitor(registry *Registry) *HealthMonitor {
	return &HealthMonitor{
		registry:        registry,
		healthChecks:    make(map[string]*HealthCheck),
		alertThresholds: DefaultAlertThresholds(),
		alertHandlers:   make([]AlertHandler, 0),
		stopChan:        make(chan struct{}),
	}
}

// DefaultAlertThresholds returns sensible default alert thresholds
func DefaultAlertThresholds() AlertThresholds {
	return AlertThresholds{
		FailureCount:        5,
		ResponseTimeMs:      5000,
		MemoryUsageMB:       500,
		ErrorRate:           0.1, // 10%
		ConsecutiveFailures: 3,
	}
}

// Start begins health monitoring
func (hm *HealthMonitor) Start() {
	hm.mutex.Lock()
	defer hm.mutex.Unlock()

	if hm.running {
		return
	}

	hm.ticker = time.NewTicker(30 * time.Second) // Check every 30 seconds
	hm.running = true

	go hm.monitorLoop()
}

// Stop stops health monitoring
func (hm *HealthMonitor) Stop() {
	hm.mutex.Lock()
	defer hm.mutex.Unlock()

	if !hm.running {
		return
	}

	if hm.ticker != nil {
		hm.ticker.Stop()
	}

	close(hm.stopChan)
	hm.running = false
}

// AddAlertHandler adds a handler for health alerts
func (hm *HealthMonitor) AddAlertHandler(handler AlertHandler) {
	hm.mutex.Lock()
	defer hm.mutex.Unlock()

	hm.alertHandlers = append(hm.alertHandlers, handler)
}

// CheckPluginHealth performs a health check on a specific plugin
func (hm *HealthMonitor) CheckPluginHealth(pluginName string) (*HealthCheck, error) {
	hm.mutex.Lock()
	defer hm.mutex.Unlock()

	plugin, err := hm.registry.GetPlugin(pluginName)
	if err != nil {
		return nil, err
	}

	healthCheck := hm.getOrCreateHealthCheck(pluginName)

	// Check circuit breaker state
	if !healthCheck.CircuitBreaker.CanExecute() {
		healthCheck.Status = HealthStatus{
			Status:      StatusCritical,
			Message:     "Circuit breaker is open",
			LastChecked: time.Now(),
		}
		return healthCheck, nil
	}

	// Perform health check
	start := time.Now()
	health := plugin.Health()
	duration := time.Since(start)

	healthCheck.LastCheck = time.Now()
	healthCheck.Status = health

	// Update circuit breaker
	if health.Status == StatusHealthy {
		healthCheck.CircuitBreaker.OnSuccess()
		healthCheck.FailureCount = 0
	} else {
		healthCheck.CircuitBreaker.OnFailure()
		healthCheck.FailureCount++
	}

	// Check for alerts
	hm.checkAlerts(pluginName, healthCheck, duration)

	return healthCheck, nil
}

// monitorLoop is the main monitoring loop
func (hm *HealthMonitor) monitorLoop() {
	for {
		select {
		case <-hm.ticker.C:
			hm.performHealthChecks()
		case <-hm.stopChan:
			return
		}
	}
}

// performHealthChecks checks the health of all registered plugins
func (hm *HealthMonitor) performHealthChecks() {
	plugins := hm.registry.ListPlugins()

	for pluginName := range plugins {
		go func(name string) {
			_, err := hm.CheckPluginHealth(name)
			if err != nil {
				hm.sendAlert(HealthAlert{
					PluginName: name,
					AlertType:  AlertTypeError,
					Severity:   SeverityWarning,
					Message:    "Health check failed: " + err.Error(),
					Timestamp:  time.Now(),
				})
			}
		}(pluginName)
	}
}

// getOrCreateHealthCheck gets or creates a health check for a plugin
func (hm *HealthMonitor) getOrCreateHealthCheck(pluginName string) *HealthCheck {
	if healthCheck, exists := hm.healthChecks[pluginName]; exists {
		return healthCheck
	}

	healthCheck := &HealthCheck{
		PluginName:    pluginName,
		CheckInterval: 30 * time.Second,
		MaxFailures:   hm.alertThresholds.ConsecutiveFailures,
		CircuitBreaker: &CircuitBreaker{
			State:            CircuitClosed,
			FailureThreshold: hm.alertThresholds.ConsecutiveFailures,
			Timeout:          60 * time.Second,
		},
	}

	hm.healthChecks[pluginName] = healthCheck
	return healthCheck
}

// checkAlerts checks if any alert conditions are met
func (hm *HealthMonitor) checkAlerts(pluginName string, healthCheck *HealthCheck, responseTime time.Duration) {
	// Check response time
	if responseTime.Milliseconds() > hm.alertThresholds.ResponseTimeMs {
		hm.sendAlert(HealthAlert{
			PluginName: pluginName,
			AlertType:  AlertTypePerformance,
			Severity:   SeverityWarning,
			Message:    fmt.Sprintf("Slow response time: %v", responseTime),
			Timestamp:  time.Now(),
			Metadata: map[string]interface{}{
				"response_time_ms": responseTime.Milliseconds(),
				"threshold_ms":     hm.alertThresholds.ResponseTimeMs,
			},
			Suggestions: []string{
				"Check plugin resource usage",
				"Review plugin implementation for performance bottlenecks",
				"Consider increasing resource limits",
			},
		})
	}

	// Check consecutive failures
	if healthCheck.FailureCount >= hm.alertThresholds.ConsecutiveFailures {
		severity := SeverityWarning
		if healthCheck.FailureCount >= hm.alertThresholds.ConsecutiveFailures*2 {
			severity = SeverityCritical
		}

		hm.sendAlert(HealthAlert{
			PluginName: pluginName,
			AlertType:  AlertTypeAvailability,
			Severity:   severity,
			Message:    fmt.Sprintf("Plugin has failed %d consecutive health checks", healthCheck.FailureCount),
			Timestamp:  time.Now(),
			Metadata: map[string]interface{}{
				"failure_count": healthCheck.FailureCount,
				"threshold":     hm.alertThresholds.ConsecutiveFailures,
			},
			Suggestions: []string{
				"Check plugin logs for errors",
				"Verify plugin dependencies",
				"Consider restarting the plugin",
				"Check system resources",
			},
		})
	}

	// Check resource usage (if available in health status)
	if metrics, ok := healthCheck.Status.Metrics["memory_usage_mb"].(float64); ok {
		if int64(metrics) > hm.alertThresholds.MemoryUsageMB {
			hm.sendAlert(HealthAlert{
				PluginName: pluginName,
				AlertType:  AlertTypeResource,
				Severity:   SeverityWarning,
				Message:    fmt.Sprintf("High memory usage: %.2f MB", metrics),
				Timestamp:  time.Now(),
				Metadata: map[string]interface{}{
					"memory_usage_mb": metrics,
					"threshold_mb":    hm.alertThresholds.MemoryUsageMB,
				},
				Suggestions: []string{
					"Check for memory leaks in plugin",
					"Increase memory limits if needed",
					"Review plugin memory allocation patterns",
				},
			})
		}
	}
}

// sendAlert sends an alert to all registered handlers
func (hm *HealthMonitor) sendAlert(alert HealthAlert) {
	for _, handler := range hm.alertHandlers {
		go func(h AlertHandler) {
			if err := h.HandleAlert(alert); err != nil {
				// Log alert handling error
				fmt.Printf("Alert handler error: %v\n", err)
			}
		}(handler)
	}
}

// GetHealthStatus returns the current health status of all plugins
func (hm *HealthMonitor) GetHealthStatus() map[string]HealthCheck {
	hm.mutex.RLock()
	defer hm.mutex.RUnlock()

	result := make(map[string]HealthCheck)
	for name, check := range hm.healthChecks {
		result[name] = *check
	}

	return result
}

// GetOverallHealth returns the overall system health based on plugin health
func (hm *HealthMonitor) GetOverallHealth() SystemHealth {
	hm.mutex.RLock()
	defer hm.mutex.RUnlock()

	var healthyCount, warningCount, criticalCount int
	total := len(hm.healthChecks)

	for _, check := range hm.healthChecks {
		switch check.Status.Status {
		case StatusHealthy:
			healthyCount++
		case StatusWarning:
			warningCount++
		case StatusCritical, StatusUnknown:
			criticalCount++
		}
	}

	var overallStatus StatusLevel
	if criticalCount > 0 {
		overallStatus = StatusCritical
	} else if warningCount > 0 {
		overallStatus = StatusWarning
	} else {
		overallStatus = StatusHealthy
	}

	return SystemHealth{
		OverallStatus: overallStatus,
		TotalPlugins:  total,
		HealthyCount:  healthyCount,
		WarningCount:  warningCount,
		CriticalCount: criticalCount,
		LastUpdated:   time.Now(),
	}
}

// SystemHealth represents the overall system health
type SystemHealth struct {
	OverallStatus StatusLevel
	TotalPlugins  int
	HealthyCount  int
	WarningCount  int
	CriticalCount int
	LastUpdated   time.Time
}

// Circuit breaker methods

// CanExecute checks if the circuit breaker allows execution
func (cb *CircuitBreaker) CanExecute() bool {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()

	switch cb.State {
	case CircuitClosed:
		return true
	case CircuitOpen:
		// Check if timeout has elapsed
		if time.Since(cb.LastFailureTime) > cb.Timeout {
			cb.State = CircuitHalfOpen
			return true
		}
		return false
	case CircuitHalfOpen:
		return true
	default:
		return false
	}
}

// OnSuccess records a successful execution
func (cb *CircuitBreaker) OnSuccess() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.FailureCount = 0
	cb.State = CircuitClosed
}

// OnFailure records a failed execution
func (cb *CircuitBreaker) OnFailure() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.FailureCount++
	cb.LastFailureTime = time.Now()

	if cb.FailureCount >= cb.FailureThreshold {
		cb.State = CircuitOpen
	}
}

// LoggingAlertHandler logs alerts to the system logger
type LoggingAlertHandler struct {
	logger Logger
}

// NewLoggingAlertHandler creates a new logging alert handler
func NewLoggingAlertHandler(logger Logger) *LoggingAlertHandler {
	return &LoggingAlertHandler{logger: logger}
}

// HandleAlert logs the alert
func (lah *LoggingAlertHandler) HandleAlert(alert HealthAlert) error {
	switch alert.Severity {
	case SeverityInfo:
		lah.logger.Info("Health Alert [%s]: %s - %s", alert.PluginName, alert.AlertType, alert.Message)
	case SeverityWarning:
		lah.logger.Warn("Health Alert [%s]: %s - %s", alert.PluginName, alert.AlertType, alert.Message)
	case SeverityCritical, SeverityEmergency:
		lah.logger.Error("Health Alert [%s]: %s - %s", alert.PluginName, alert.AlertType, alert.Message)
	}

	return nil
}

// MetricsAlertHandler sends alerts to a metrics system
type MetricsAlertHandler struct {
	metricsPlugin MetricsPlugin
}

// NewMetricsAlertHandler creates a new metrics alert handler
func NewMetricsAlertHandler(metricsPlugin MetricsPlugin) *MetricsAlertHandler {
	return &MetricsAlertHandler{metricsPlugin: metricsPlugin}
}

// HandleAlert records the alert as a metric
func (mah *MetricsAlertHandler) HandleAlert(alert HealthAlert) error {
	tags := map[string]string{
		"plugin":       alert.PluginName,
		"alert_type":   string(alert.AlertType),
		"severity":     fmt.Sprintf("%d", alert.Severity),
	}

	return mah.metricsPlugin.RecordCounter("plugin_alerts_total", tags)
}