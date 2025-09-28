package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// LogLevel represents different logging levels
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

// Logger provides structured logging with context and tracing
type Logger struct {
	slogger *slog.Logger
	config  LoggerConfig
}

// LoggerConfig holds configuration for the logger
type LoggerConfig struct {
	Level       LogLevel
	Format      string // "json" or "text"
	Output      io.Writer
	AddSource   bool
	Service     string
	Version     string
	Environment string
}

// DefaultLoggerConfig returns sensible defaults
func DefaultLoggerConfig() LoggerConfig {
	return LoggerConfig{
		Level:       LevelInfo,
		Format:      "json",
		Output:      os.Stdout,
		AddSource:   true,
		Service:     "photo-squirrel",
		Version:     "1.0.0",
		Environment: "development",
	}
}

// NewLogger creates a new structured logger
func NewLogger(config LoggerConfig) *Logger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level:     slogLevelFromLogLevel(config.Level),
		AddSource: config.AddSource,
	}

	if config.Format == "json" {
		handler = slog.NewJSONHandler(config.Output, opts)
	} else {
		handler = slog.NewTextHandler(config.Output, opts)
	}

	// Add default attributes
	handler = handler.WithAttrs([]slog.Attr{
		slog.String("service", config.Service),
		slog.String("version", config.Version),
		slog.String("environment", config.Environment),
	})

	logger := &Logger{
		slogger: slog.New(handler),
		config:  config,
	}

	return logger
}

// WithContext adds context information to the logger
func (l *Logger) WithContext(ctx context.Context) *Logger {
	var attrs []slog.Attr

	// Extract trace ID from context if available
	if traceID := GetTraceID(ctx); traceID != "" {
		attrs = append(attrs, slog.String("trace_id", traceID))
	}

	// Extract user ID from context if available
	if userID := GetUserID(ctx); userID != "" {
		attrs = append(attrs, slog.String("user_id", userID))
	}

	// Extract request ID from context if available
	if requestID := GetRequestID(ctx); requestID != "" {
		attrs = append(attrs, slog.String("request_id", requestID))
	}

	// Convert slog.Attr to any
	anyAttrs := make([]any, len(attrs))
	for i, attr := range attrs {
		anyAttrs[i] = attr
	}

	return &Logger{
		slogger: l.slogger.With(anyAttrs...),
		config:  l.config,
	}
}

// WithFields adds structured fields to the logger
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	var attrs []slog.Attr
	for key, value := range fields {
		attrs = append(attrs, slog.Any(key, value))
	}

	// Convert slog.Attr to any
	anyAttrs := make([]any, len(attrs))
	for i, attr := range attrs {
		anyAttrs[i] = attr
	}

	return &Logger{
		slogger: l.slogger.With(anyAttrs...),
		config:  l.config,
	}
}

// WithField adds a single field to the logger
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{
		slogger: l.slogger.With(slog.Any(key, value)),
		config:  l.config,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.slogger.Debug(fmt.Sprintf(msg, args...))
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
	l.slogger.Info(fmt.Sprintf(msg, args...))
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.slogger.Warn(fmt.Sprintf(msg, args...))
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
	l.slogger.Error(fmt.Sprintf(msg, args...))
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.slogger.Error(fmt.Sprintf("FATAL: "+msg, args...))
	os.Exit(1)
}

// DebugCtx logs a debug message with context
func (l *Logger) DebugCtx(ctx context.Context, msg string, args ...interface{}) {
	l.WithContext(ctx).Debug(msg, args...)
}

// InfoCtx logs an info message with context
func (l *Logger) InfoCtx(ctx context.Context, msg string, args ...interface{}) {
	l.WithContext(ctx).Info(msg, args...)
}

// WarnCtx logs a warning message with context
func (l *Logger) WarnCtx(ctx context.Context, msg string, args ...interface{}) {
	l.WithContext(ctx).Warn(msg, args...)
}

// ErrorCtx logs an error message with context
func (l *Logger) ErrorCtx(ctx context.Context, msg string, args ...interface{}) {
	l.WithContext(ctx).Error(msg, args...)
}

// LogImageProcessing logs image processing operations
func (l *Logger) LogImageProcessing(operation, imagePath string, duration time.Duration, err error) {
	fields := map[string]interface{}{
		"operation":    operation,
		"image_path":   imagePath,
		"duration_ms":  duration.Milliseconds(),
		"success":      err == nil,
	}

	if err != nil {
		fields["error"] = err.Error()
		l.WithFields(fields).Error("Image processing failed")
	} else {
		l.WithFields(fields).Info("Image processing completed")
	}
}

// LogDatabaseOperation logs database operations
func (l *Logger) LogDatabaseOperation(operation, table string, duration time.Duration, err error) {
	fields := map[string]interface{}{
		"operation":   operation,
		"table":       table,
		"duration_ms": duration.Milliseconds(),
		"success":     err == nil,
	}

	if err != nil {
		fields["error"] = err.Error()
		l.WithFields(fields).Error("Database operation failed")
	} else {
		l.WithFields(fields).Debug("Database operation completed")
	}
}

// LogClassification logs classification operations
func (l *Logger) LogClassification(provider, model, imagePath string, duration time.Duration, result string, err error) {
	fields := map[string]interface{}{
		"provider":    provider,
		"model":       model,
		"image_path":  imagePath,
		"duration_ms": duration.Milliseconds(),
		"success":     err == nil,
	}

	if err != nil {
		fields["error"] = err.Error()
		l.WithFields(fields).Error("Image classification failed")
	} else {
		fields["result"] = result
		l.WithFields(fields).Info("Image classification completed")
	}
}

// LogWorkerPool logs worker pool operations
func (l *Logger) LogWorkerPool(operation string, workerCount, queueDepth int) {
	l.WithFields(map[string]interface{}{
		"operation":    operation,
		"worker_count": workerCount,
		"queue_depth":  queueDepth,
	}).Debug("Worker pool status")
}

// slogLevelFromLogLevel converts our LogLevel to slog.Level
func slogLevelFromLogLevel(level LogLevel) slog.Level {
	switch level {
	case LevelDebug:
		return slog.LevelDebug
	case LevelInfo:
		return slog.LevelInfo
	case LevelWarn:
		return slog.LevelWarn
	case LevelError:
		return slog.LevelError
	case LevelFatal:
		return slog.LevelError // slog doesn't have fatal, use error
	default:
		return slog.LevelInfo
	}
}

// Context key types for extracting values
type contextKey string

const (
	traceIDKey   contextKey = "trace_id"
	userIDKey    contextKey = "user_id"
	requestIDKey contextKey = "request_id"
)

// GetTraceID extracts trace ID from context
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDKey).(string); ok {
		return traceID
	}
	return ""
}

// GetUserID extracts user ID from context
func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(userIDKey).(string); ok {
		return userID
	}
	return ""
}

// GetRequestID extracts request ID from context
func GetRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value(requestIDKey).(string); ok {
		return requestID
	}
	return ""
}

// WithTraceID adds a trace ID to the context
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// WithUserID adds a user ID to the context
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// WithRequestID adds a request ID to the context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// GenerateTraceID generates a new trace ID
func GenerateTraceID() string {
	return uuid.New().String()
}

// FileRotatingWriter provides log file rotation functionality
type FileRotatingWriter struct {
	baseFilename string
	maxSize      int64
	maxAge       time.Duration
	currentFile  *os.File
	currentSize  int64
}

// NewFileRotatingWriter creates a new rotating file writer
func NewFileRotatingWriter(baseFilename string, maxSize int64, maxAge time.Duration) (*FileRotatingWriter, error) {
	// Ensure directory exists
	dir := filepath.Dir(baseFilename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	frw := &FileRotatingWriter{
		baseFilename: baseFilename,
		maxSize:      maxSize,
		maxAge:       maxAge,
	}

	if err := frw.openFile(); err != nil {
		return nil, err
	}

	return frw, nil
}

// Write implements io.Writer
func (frw *FileRotatingWriter) Write(p []byte) (n int, err error) {
	// Check if rotation is needed
	if frw.needsRotation(len(p)) {
		if err := frw.rotate(); err != nil {
			return 0, err
		}
	}

	n, err = frw.currentFile.Write(p)
	frw.currentSize += int64(n)
	return n, err
}

// Close closes the current file
func (frw *FileRotatingWriter) Close() error {
	if frw.currentFile != nil {
		return frw.currentFile.Close()
	}
	return nil
}

// needsRotation checks if the file needs to be rotated
func (frw *FileRotatingWriter) needsRotation(writeSize int) bool {
	if frw.currentFile == nil {
		return false
	}

	// Check size limit
	if frw.currentSize+int64(writeSize) > frw.maxSize {
		return true
	}

	// Check age limit
	if stat, err := frw.currentFile.Stat(); err == nil {
		if time.Since(stat.ModTime()) > frw.maxAge {
			return true
		}
	}

	return false
}

// rotate rotates the current log file
func (frw *FileRotatingWriter) rotate() error {
	// Close current file
	if frw.currentFile != nil {
		frw.currentFile.Close()
	}

	// Rename current file with timestamp
	timestamp := time.Now().Format("20060102-150405")
	rotatedName := fmt.Sprintf("%s.%s", frw.baseFilename, timestamp)

	if _, err := os.Stat(frw.baseFilename); err == nil {
		if err := os.Rename(frw.baseFilename, rotatedName); err != nil {
			return fmt.Errorf("failed to rotate log file: %w", err)
		}
	}

	// Open new file
	return frw.openFile()
}

// openFile opens a new log file
func (frw *FileRotatingWriter) openFile() error {
	file, err := os.OpenFile(frw.baseFilename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	frw.currentFile = file
	frw.currentSize = 0

	// Get current file size
	if stat, err := file.Stat(); err == nil {
		frw.currentSize = stat.Size()
	}

	return nil
}

// Global logger instance
var defaultLogger *Logger

// SetupGlobalLogger initializes the global logger
func SetupGlobalLogger(config LoggerConfig) {
	defaultLogger = NewLogger(config)
}

// Global logging functions that use the default logger
func Debug(msg string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Debug(msg, args...)
	}
}

func Info(msg string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Info(msg, args...)
	}
}

func Warn(msg string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Warn(msg, args...)
	}
}

func Error(msg string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Error(msg, args...)
	}
}

func Fatal(msg string, args ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.Fatal(msg, args...)
	}
}