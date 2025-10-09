package logging

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	// Global logger instance
	logger *zap.Logger
	sugar  *zap.SugaredLogger
)

// LogConfig holds configuration for the logger
type LogConfig struct {
	Level      string // debug, info, warn, error
	OutputPath string // Directory for log files
	MaxSize    int    // Maximum size in megabytes before rotation
	MaxBackups int    // Maximum number of old log files to retain
	MaxAge     int    // Maximum number of days to retain old log files
	Compress   bool   // Whether to compress rotated log files
}

// LoadConfigFromEnv loads log configuration from environment variables
func LoadConfigFromEnv() LogConfig {
	config := DefaultConfig()

	// LOG_LEVEL: debug, info, warn, error
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		config.Level = strings.ToLower(level)
	}

	// LOG_PATH: directory for log files
	if path := os.Getenv("LOG_PATH"); path != "" {
		config.OutputPath = path
	}

	return config
}

// DefaultConfig returns a default logging configuration
func DefaultConfig() LogConfig {
	return LogConfig{
		Level:      "info",
		OutputPath: "logs",
		MaxSize:    100,    // 100 MB
		MaxBackups: 5,      // Keep 5 old files
		MaxAge:     30,     // 30 days
		Compress:   true,   // Compress old logs
	}
}

// Initialize sets up the global logger with the given configuration
func Initialize(config LogConfig) error {
	// Create logs directory if it doesn't exist
	if err := os.MkdirAll(config.OutputPath, 0755); err != nil {
		return err
	}

	// Parse log level
	level, err := zapcore.ParseLevel(config.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}

	// Setup log rotation
	logFile := filepath.Join(config.OutputPath, "imagehoarder.log")
	rotator := &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	}

	// Create encoder config for structured logging
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	// Create console encoder for stdout (human-readable)
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)

	// Create file encoder for log file (JSON for easy parsing)
	fileEncoder := zapcore.NewJSONEncoder(encoderConfig)

	// Create multi-writer (console + file)
	consoleWriter := zapcore.Lock(os.Stdout)
	fileWriter := zapcore.AddSync(rotator)

	// Create core that writes to both console and file
	core := zapcore.NewTee(
		zapcore.NewCore(consoleEncoder, consoleWriter, level),
		zapcore.NewCore(fileEncoder, fileWriter, level),
	)

	// Create logger with caller info and stack traces on error
	logger = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.ErrorLevel))
	sugar = logger.Sugar()

	// Redirect standard log package output to both stdout and our log file
	// This captures log.Printf() calls from throughout the codebase
	multiWriter := io.MultiWriter(os.Stdout, rotator)
	log.SetOutput(multiWriter)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	return nil
}

// GetLogger returns the underlying zap.Logger for structured logging
func GetLogger() *zap.Logger {
	if logger == nil {
		// Fallback to default config if not initialized
		_ = Initialize(LoadConfigFromEnv())
	}
	return logger
}

// GetSugar returns the sugared logger for easier logging
func GetSugar() *zap.SugaredLogger {
	if sugar == nil {
		// Fallback to default config if not initialized
		_ = Initialize(LoadConfigFromEnv())
	}
	return sugar
}

// Sync flushes any buffered log entries
func Sync() {
	if logger != nil {
		_ = logger.Sync()
	}
}

// Helper functions for structured logging with fields

// Debug logs a debug message with structured fields
func Debug(msg string, fields ...zap.Field) {
	GetLogger().Debug(msg, fields...)
}

// Info logs an info message with structured fields
func Info(msg string, fields ...zap.Field) {
	GetLogger().Info(msg, fields...)
}

// Warn logs a warning message with structured fields
func Warn(msg string, fields ...zap.Field) {
	GetLogger().Warn(msg, fields...)
}

// Error logs an error message with structured fields
func Error(msg string, fields ...zap.Field) {
	GetLogger().Error(msg, fields...)
}

// Fatal logs a fatal message and exits
func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
}

// Helper functions for printf-style logging (convenience)

// Debugf logs a debug message with formatting
func Debugf(template string, args ...interface{}) {
	GetSugar().Debugf(template, args...)
}

// Infof logs an info message with formatting
func Infof(template string, args ...interface{}) {
	GetSugar().Infof(template, args...)
}

// Warnf logs a warning message with formatting
func Warnf(template string, args ...interface{}) {
	GetSugar().Warnf(template, args...)
}

// Errorf logs an error message with formatting
func Errorf(template string, args ...interface{}) {
	GetSugar().Errorf(template, args...)
}

// Fatalf logs a fatal message with formatting and exits
func Fatalf(template string, args ...interface{}) {
	GetSugar().Fatalf(template, args...)
}

// With creates a child logger with the given fields
func With(fields ...zap.Field) *zap.Logger {
	return GetLogger().With(fields...)
}

// Domain-specific logging helpers

// LogTaskProcessing logs task processing operations
func LogTaskProcessing(taskType, taskID string, duration int64, err error) {
	fields := []zap.Field{
		zap.String("task_type", taskType),
		zap.String("task_id", taskID),
		zap.Int64("duration_ms", duration),
	}

	if err != nil {
		fields = append(fields, zap.Error(err))
		Error("Task processing failed", fields...)
	} else {
		Debug("Task processing completed", fields...)
	}
}

// LogImageOperation logs image processing operations
func LogImageOperation(operation string, imageID uint, filePath string, duration int64, err error) {
	fields := []zap.Field{
		zap.String("operation", operation),
		zap.Uint("image_id", imageID),
		zap.String("file_path", filePath),
		zap.Int64("duration_ms", duration),
	}

	if err != nil {
		fields = append(fields, zap.Error(err))
		Error("Image operation failed", fields...)
	} else {
		Debug("Image operation completed", fields...)
	}
}

// LogClusteringOperation logs clustering operations
func LogClusteringOperation(scanID uint, imagesProcessed, candidatesFound, clustersFormed int) {
	Info("Clustering operation completed",
		zap.Uint("scan_id", scanID),
		zap.Int("images_processed", imagesProcessed),
		zap.Int("candidates_found", candidatesFound),
		zap.Int("clusters_formed", clustersFormed),
	)
}

// LogOrchestratorEvent logs scan orchestrator events
func LogOrchestratorEvent(event string, scanID uint, completed, total int) {
	Debug("Orchestrator event",
		zap.String("event", event),
		zap.Uint("scan_id", scanID),
		zap.Int("completed", completed),
		zap.Int("total", total),
	)
}