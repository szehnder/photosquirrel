package security

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// InputValidator provides comprehensive input validation
type InputValidator struct {
	maxFileSize     int64
	maxPathLength   int
	allowedFormats  []string
	blockedPatterns []*regexp.Regexp
}

// ValidationConfig holds validation configuration
type ValidationConfig struct {
	MaxFileSize     int64    // Maximum file size in bytes
	MaxPathLength   int      // Maximum path length
	AllowedFormats  []string // Allowed file extensions
	BlockedPatterns []string // Blocked path patterns (regex)
}

// DefaultValidationConfig returns secure defaults
func DefaultValidationConfig() ValidationConfig {
	return ValidationConfig{
		MaxFileSize:   100 * 1024 * 1024, // 100MB
		MaxPathLength: 4096,
		AllowedFormats: []string{
			".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".webp",
		},
		BlockedPatterns: []string{
			`\.\.`,          // Path traversal
			`[<>:"|?*]`,     // Invalid filename characters
			`^[A-Z]:[/\\]`,  // Absolute Windows paths
			`^/etc/`,        // System directories
			`^/proc/`,       // Process directories
			`^/sys/`,        // System directories
		},
	}
}

// NewInputValidator creates a new input validator
func NewInputValidator(config ValidationConfig) (*InputValidator, error) {
	validator := &InputValidator{
		maxFileSize:    config.MaxFileSize,
		maxPathLength:  config.MaxPathLength,
		allowedFormats: config.AllowedFormats,
	}

	// Compile blocked patterns
	for _, pattern := range config.BlockedPatterns {
		regex, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid blocked pattern '%s': %w", pattern, err)
		}
		validator.blockedPatterns = append(validator.blockedPatterns, regex)
	}

	return validator, nil
}

// ValidateFilePath validates a file path for security issues
func (v *InputValidator) ValidateFilePath(path string) error {
	// Check length
	if len(path) > v.maxPathLength {
		return fmt.Errorf("path too long: %d characters (max %d)", len(path), v.maxPathLength)
	}

	// Clean the path
	cleanPath := filepath.Clean(path)

	// Check for blocked patterns
	for _, pattern := range v.blockedPatterns {
		if pattern.MatchString(cleanPath) {
			return fmt.Errorf("path contains blocked pattern: %s", path)
		}
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(cleanPath))
	if !v.isAllowedFormat(ext) {
		return fmt.Errorf("file format not allowed: %s", ext)
	}

	return nil
}

// ValidateFileSize validates file size limits
func (v *InputValidator) ValidateFileSize(size int64) error {
	if size > v.maxFileSize {
		return fmt.Errorf("file too large: %d bytes (max %d)", size, v.maxFileSize)
	}
	if size <= 0 {
		return fmt.Errorf("invalid file size: %d", size)
	}
	return nil
}

// isAllowedFormat checks if the file format is allowed
func (v *InputValidator) isAllowedFormat(ext string) bool {
	for _, allowed := range v.allowedFormats {
		if ext == allowed {
			return true
		}
	}
	return false
}

// ResourceLimiter enforces resource usage limits
type ResourceLimiter struct {
	maxConcurrentOperations int
	maxProcessingTime       time.Duration
	maxMemoryPerOperation   int64
	activeOperations        map[string]*Operation
}

// Operation tracks an active operation
type Operation struct {
	ID        string
	StartTime time.Time
	Type      string
	UserID    string
}

// ResourceConfig holds resource limit configuration
type ResourceConfig struct {
	MaxConcurrentOperations int
	MaxProcessingTime       time.Duration
	MaxMemoryPerOperation   int64
}

// DefaultResourceConfig returns sensible defaults
func DefaultResourceConfig() ResourceConfig {
	return ResourceConfig{
		MaxConcurrentOperations: 100,
		MaxProcessingTime:       5 * time.Minute,
		MaxMemoryPerOperation:   512 * 1024 * 1024, // 512MB
	}
}

// NewResourceLimiter creates a new resource limiter
func NewResourceLimiter(config ResourceConfig) *ResourceLimiter {
	return &ResourceLimiter{
		maxConcurrentOperations: config.MaxConcurrentOperations,
		maxProcessingTime:       config.MaxProcessingTime,
		maxMemoryPerOperation:   config.MaxMemoryPerOperation,
		activeOperations:        make(map[string]*Operation),
	}
}

// StartOperation starts tracking a new operation
func (rl *ResourceLimiter) StartOperation(operationType, userID string) (string, error) {
	// Check concurrent operation limit
	if len(rl.activeOperations) >= rl.maxConcurrentOperations {
		return "", fmt.Errorf("too many concurrent operations: %d (max %d)",
			len(rl.activeOperations), rl.maxConcurrentOperations)
	}

	// Generate operation ID
	operationID := fmt.Sprintf("%s_%d", operationType, time.Now().UnixNano())

	// Track operation
	rl.activeOperations[operationID] = &Operation{
		ID:        operationID,
		StartTime: time.Now(),
		Type:      operationType,
		UserID:    userID,
	}

	return operationID, nil
}

// FinishOperation stops tracking an operation
func (rl *ResourceLimiter) FinishOperation(operationID string) {
	delete(rl.activeOperations, operationID)
}

// CheckTimeout checks for timed-out operations
func (rl *ResourceLimiter) CheckTimeout() []string {
	var timedOut []string
	cutoff := time.Now().Add(-rl.maxProcessingTime)

	for id, op := range rl.activeOperations {
		if op.StartTime.Before(cutoff) {
			timedOut = append(timedOut, id)
		}
	}

	return timedOut
}

// GetActiveOperations returns the current active operations
func (rl *ResourceLimiter) GetActiveOperations() map[string]*Operation {
	// Return a copy to prevent modification
	result := make(map[string]*Operation)
	for k, v := range rl.activeOperations {
		result[k] = v
	}
	return result
}

// AuditLogger tracks security-relevant events
type AuditLogger struct {
	logger EventLogger
}

// EventLogger interface for audit logging
type EventLogger interface {
	LogEvent(event AuditEvent) error
}

// AuditEvent represents a security event
type AuditEvent struct {
	Timestamp   time.Time         `json:"timestamp"`
	EventType   string            `json:"event_type"`
	UserID      string            `json:"user_id,omitempty"`
	Resource    string            `json:"resource,omitempty"`
	Action      string            `json:"action"`
	Result      string            `json:"result"` // "success", "failure", "denied"
	Details     map[string]string `json:"details,omitempty"`
	RemoteAddr  string            `json:"remote_addr,omitempty"`
	UserAgent   string            `json:"user_agent,omitempty"`
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(logger EventLogger) *AuditLogger {
	return &AuditLogger{
		logger: logger,
	}
}

// LogFileAccess logs file access events
func (al *AuditLogger) LogFileAccess(userID, action, filepath, result string) error {
	event := AuditEvent{
		Timestamp: time.Now(),
		EventType: "file_access",
		UserID:    userID,
		Resource:  filepath,
		Action:    action,
		Result:    result,
	}
	return al.logger.LogEvent(event)
}

// LogAuthentication logs authentication events
func (al *AuditLogger) LogAuthentication(userID, result, remoteAddr string) error {
	event := AuditEvent{
		Timestamp:  time.Now(),
		EventType:  "authentication",
		UserID:     userID,
		Action:     "login",
		Result:     result,
		RemoteAddr: remoteAddr,
	}
	return al.logger.LogEvent(event)
}

// LogConfigChange logs configuration changes
func (al *AuditLogger) LogConfigChange(userID, setting, oldValue, newValue string) error {
	event := AuditEvent{
		Timestamp: time.Now(),
		EventType: "config_change",
		UserID:    userID,
		Action:    "modify",
		Result:    "success",
		Details: map[string]string{
			"setting":   setting,
			"old_value": oldValue,
			"new_value": newValue,
		},
	}
	return al.logger.LogEvent(event)
}

// LogSecurityViolation logs security violations
func (al *AuditLogger) LogSecurityViolation(userID, violationType, details, remoteAddr string) error {
	event := AuditEvent{
		Timestamp:  time.Now(),
		EventType:  "security_violation",
		UserID:     userID,
		Action:     violationType,
		Result:     "blocked",
		RemoteAddr: remoteAddr,
		Details: map[string]string{
			"violation_details": details,
		},
	}
	return al.logger.LogEvent(event)
}

// SanitizeInput removes potentially dangerous characters from input
func SanitizeInput(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Remove control characters except newlines and tabs
	var cleaned strings.Builder
	for _, r := range input {
		if r >= 32 || r == '\n' || r == '\t' {
			cleaned.WriteRune(r)
		}
	}

	return cleaned.String()
}

// SanitizePath sanitizes file paths
func SanitizePath(path string) string {
	// Clean the path
	path = filepath.Clean(path)

	// Remove any null bytes
	path = strings.ReplaceAll(path, "\x00", "")

	// Ensure it doesn't start with sensitive prefixes
	dangerous := []string{"/etc/", "/proc/", "/sys/", "/dev/"}
	lower := strings.ToLower(path)
	for _, prefix := range dangerous {
		if strings.HasPrefix(lower, prefix) {
			return ""
		}
	}

	return path
}

// ValidateImageMetadata validates extracted image metadata for sensitive data
func ValidateImageMetadata(metadata map[string]interface{}) map[string]interface{} {
	cleaned := make(map[string]interface{})

	for key, value := range metadata {
		lowerKey := strings.ToLower(key)

		// Skip potentially sensitive GPS data unless explicitly allowed
		if strings.Contains(lowerKey, "gps") || strings.Contains(lowerKey, "location") {
			continue
		}

		// Skip personal identifiers
		if strings.Contains(lowerKey, "owner") || strings.Contains(lowerKey, "author") {
			continue
		}

		// Sanitize string values
		if strValue, ok := value.(string); ok {
			cleaned[key] = SanitizeInput(strValue)
		} else {
			cleaned[key] = value
		}
	}

	return cleaned
}