# Observability & Performance Monitoring

Photo Squirrel now includes comprehensive observability features to track performance metrics and help you optimize image processing over time.

## Overview

The observability system tracks detailed timing metrics for each step of the image processing pipeline, providing insights into:

- **Processing Performance**: How long each step takes
- **Error Rates**: Success/failure rates for different operations
- **Resource Utilization**: Worker pool efficiency
- **Historical Trends**: Performance improvements over time
- **Bottleneck Identification**: Which steps are slowest

## Features

### 1. Detailed Timing Metrics

Each scan now tracks timing for:

- **File Discovery**: Time to scan and identify image files
- **Database Operations**: Time to enqueue images in database
- **Image Processing**: Overall processing time with sub-metrics:
  - Hash Generation: Time to create perceptual hashes
  - EXIF Extraction: Time to extract metadata
  - Dimension Extraction: Time to get image dimensions
- **Duplicate Detection**: Time to find potential matches
- **Classification**: Time for AI-powered image classification (if enabled)

### 2. Performance Analytics Dashboard

Access the performance dashboard at `/performance` to view:

- **Scan Selection**: Choose any previous scan for analysis
- **Overall Metrics**: Total duration, images/second, error rates
- **Phase Breakdown**: Detailed timing for each processing phase
- **Performance Insights**: Automated performance assessment
- **Historical Comparison**: Compare performance across scans

### 3. Real-time Console Output

During scans, you'll see detailed timing reports:

```
📊 Scan Performance Report (Scan #123)
==========================================
Total Duration:     2m 34s
File Discovery:     1.2s
Processing:         1m 45s
Duplicate Detection: 45.2s
Classification:     2.1s

Performance Metrics:
Images Processed:   1,234
Images/Second:      8.45
Error Rate:         0.2%
==========================================
```

### 4. Error Tracking

The system tracks errors for each processing step:

- **Hash Generation Errors**: Failed perceptual hash creation
- **EXIF Extraction Errors**: Failed metadata extraction
- **Dimension Extraction Errors**: Failed image dimension detection
- **Classification Errors**: Failed AI classification

## Database Schema

The observability data is stored in the `scan_timings` table with fields for:

```sql
-- Overall timing
total_duration BIGINT, -- nanoseconds

-- Phase-specific timing
file_discovery_duration BIGINT,
processing_duration BIGINT,
duplicate_detection_duration BIGINT,
classification_duration BIGINT,

-- Sub-step timing
hash_generation_duration BIGINT,
exif_extraction_duration BIGINT,
dimension_extraction_duration BIGINT,

-- Performance metrics
images_per_second DOUBLE PRECISION,
average_hash_time BIGINT,
average_exif_time BIGINT,
average_dimension_time BIGINT,

-- Error tracking
hash_errors INTEGER,
exif_errors INTEGER,
dimension_errors INTEGER,
classification_errors INTEGER,

-- Resource metrics
concurrent_workers INTEGER,
worker_utilization DOUBLE PRECISION
```

## Setup

### 1. Run Database Migration

```bash
# Make the migration script executable
chmod +x run-migration.sh

# Run the migration
./run-migration.sh
```

### 2. Rebuild the Application

```bash
# Generate TypeScript definitions
task gen-ts

# Build the application
wails build
```

## Usage

### Viewing Performance Metrics

1. **Performance Dashboard**: Navigate to `/performance` in the app
2. **Select a Scan**: Choose any previous scan for detailed analysis
3. **Toggle Detailed View**: Enable "Show Detailed Metrics" for sub-step breakdown
4. **Compare Scans**: View historical performance in the recent scans table

### Interpreting Metrics

#### Performance Levels

- **Excellent**: >10 images/second
- **Good**: 5-10 images/second  
- **Slow**: <5 images/second

#### Error Rate Thresholds

- **Low**: <5% error rate
- **Moderate**: 5-10% error rate
- **High**: >10% error rate

#### Common Bottlenecks

1. **Hash Generation**: Usually the slowest step, depends on image size
2. **EXIF Extraction**: Can be slow for images with extensive metadata
3. **Database Operations**: May be slow with large batches
4. **Classification**: Slowest when using AI models

### Optimization Tips

#### Improving Performance

1. **Adjust Worker Count**: Increase `concurrent_workers` for better throughput
2. **Optimize File Discovery**: Use SSD storage for faster file scanning
3. **Batch Database Operations**: Larger batch sizes for database inserts
4. **Memory Management**: Monitor memory usage during large scans

#### Reducing Errors

1. **File Permissions**: Ensure read access to image files
2. **Image Format Support**: Check for unsupported image formats
3. **EXIF Data**: Some images may have corrupted metadata
4. **Classification Model**: Ensure Ollama is running for AI classification

## API Endpoints

The observability system exposes these backend endpoints:

```go
// Get timing summary for a scan
GetScanTimingSummary(scanPassID uint) (*ScanTimingSummary, error)

// Get detailed timing data
GetScanTiming(scanPassID uint) (*ScanTiming, error)

// Get recent scan timings
GetRecentScanTimings(limit int) ([]ScanTiming, error)
```

## Frontend Components

### ScanTimingDisplay.svelte

Main component for displaying timing metrics with features:

- **Summary View**: Overall performance metrics
- **Detailed View**: Sub-step breakdown
- **Historical Comparison**: Recent scans table
- **Performance Insights**: Automated assessment

### Performance Page

Located at `/performance` with:

- **Scan Selection**: Interactive scan chooser
- **Metrics Display**: Comprehensive timing breakdown
- **Toggle Controls**: Show/hide detailed metrics

## Monitoring Best Practices

### 1. Regular Performance Reviews

- Monitor performance trends over time
- Identify performance regressions
- Track the impact of configuration changes

### 2. Error Analysis

- Review error rates for each processing step
- Investigate high error rates
- Monitor classification success rates

### 3. Resource Optimization

- Adjust worker count based on performance data
- Monitor memory usage during large scans
- Optimize batch sizes for database operations

### 4. Configuration Tuning

- Use performance data to tune thresholds
- Adjust concurrent worker counts
- Optimize file size thresholds

## Troubleshooting

### Common Issues

1. **No Timing Data**: Ensure migration has been run
2. **Missing Performance Page**: Check that TypeScript definitions are generated
3. **High Error Rates**: Review file permissions and image formats
4. **Slow Performance**: Consider hardware upgrades or configuration tuning

### Debug Commands

```bash
# Check migration status
go run ./cmd/goose-migrate/main.go status

# View timing data directly
psql -d your_database -c "SELECT * FROM scan_timings ORDER BY created_at DESC LIMIT 5;"

# Regenerate TypeScript definitions
task gen-ts
```

## Future Enhancements

Planned observability improvements:

1. **Real-time Monitoring**: Live performance dashboards
2. **Alerting**: Performance threshold alerts
3. **Resource Monitoring**: CPU, memory, disk I/O tracking
4. **Predictive Analytics**: Performance forecasting
5. **Export Capabilities**: Performance data export
6. **Integration**: External monitoring system integration

## Contributing

To add new observability features:

1. **Add Timing Points**: Use `timingService.StartStep()` and `timingService.EndStep()`
2. **Track Errors**: Use `timingService.RecordError()` for error counting
3. **Database Schema**: Add new columns to `scan_timings` table
4. **Frontend Display**: Update `ScanTimingDisplay.svelte` component
5. **Documentation**: Update this file with new features 