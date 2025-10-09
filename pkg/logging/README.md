# Logging Package

This package provides structured logging with automatic log rotation and configurable log levels.

## Features

- **Structured logging** using Uber's Zap library
- **Automatic log rotation** with Lumberjack (100MB per file, keeps 5 backups, 30 day retention)
- **Dual output**: Console (human-readable) + File (JSON for parsing)
- **Configurable log levels**: debug, info, warn, error
- **Environment variable configuration**
- **Domain-specific helpers** for common operations

## Configuration

### Environment Variables

- `LOG_LEVEL`: Set log level (debug, info, warn, error) - default: info
- `LOG_PATH`: Directory for log files - default: logs/

### Example

```bash
export LOG_LEVEL=debug
export LOG_PATH=/var/log/imagehoarder
```

## Usage

### Basic Logging

```go
import "github.com/szehnder/imagehoarder/pkg/logging"

// Printf-style (convenience)
logging.Infof("Processing image %d", imageID)
logging.Errorf("Failed to process: %v", err)

// Structured logging (recommended)
logging.Info("Processing image",
    zap.Uint("image_id", imageID),
    zap.String("path", filePath),
)

logging.Error("Processing failed",
    zap.Uint("image_id", imageID),
    zap.Error(err),
)
```

### Domain-Specific Helpers

```go
// Log task processing
logging.LogTaskProcessing("hash_processing", taskID, duration, err)

// Log image operations
logging.LogImageOperation("hash_calculation", imageID, filePath, duration, err)

// Log clustering results
logging.LogClusteringOperation(scanID, imagesProcessed, candidatesFound, clustersFormed)

// Log orchestrator events
logging.LogOrchestratorEvent("scan_complete", scanID, completed, total)
```

### With Structured Fields

```go
logger := logging.With(
    zap.String("component", "finder"),
    zap.Uint("scan_id", scanID),
)

logger.Info("Starting file scan", zap.String("path", scanPath))
logger.Debug("Found file", zap.String("filename", filename))
```

## Log Files

Logs are written to:
- **Console**: Human-readable format for development
- **File**: `logs/imagehoarder.log` in JSON format

Rotated logs: `logs/imagehoarder.log.TIMESTAMP.gz`

## Log Levels

- **DEBUG**: Detailed diagnostic information
- **INFO**: General informational messages
- **WARN**: Warning messages for potentially problematic situations
- **ERROR**: Error messages for failures
- **FATAL**: Critical errors that cause application exit

## Best Practices

1. **Use structured logging** for production code (with zap.Field)
2. **Use printf-style** for quick debugging only
3. **Include relevant context**: IDs, paths, durations
4. **Log errors with stack traces** automatically included
5. **Use domain helpers** when available for consistency