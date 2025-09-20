# Incremental Scanning Strategy

## Overview

This plan outlines a comprehensive strategy for implementing incremental scanning in Photo Squirrel, allowing users to efficiently re-scan folders without reprocessing unchanged files. The system will detect previously scanned folders, analyze changes since the last scan, and present users with intelligent options for processing.

## Current State Analysis

### Current Scanning Behavior
- Each scan creates a new `ScanPass` with a unique ID
- All files in the target folder are processed regardless of previous scans
- No deduplication logic exists for files across scan passes
- File modification times (`ModifiedAt`) are tracked but not used for change detection

### Database Schema (Current)
- `ScanPass`: Tracks scan metadata (target folder, timestamps, settings)
- `ImageFile`: Stores file metadata with `ScanPassID` foreign key
- `FilePath` is tracked but not used as a unique constraint
- No tracking of file deletion since last scan

## Strategy Components

### 1. Previous Scan Detection

#### Database Changes
Add new fields to `ScanPass` model:
```go
type ScanPass struct {
    // ... existing fields
    PreviousScanID    *uint     `json:"previous_scan_id" gorm:"index"`
    ScanType          string    `json:"scan_type" gorm:"default:full"` // full, incremental, reprocess_classification, reprocess_hash
    BaselineCreated   bool      `json:"baseline_created" gorm:"default:false"`
}
```

Add new table for tracking folder scan history:
```go
type FolderScanHistory struct {
    ID           uint      `gorm:"primarykey"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
    FolderPath   string    `json:"folder_path" gorm:"uniqueIndex"`
    LastScanID   uint      `json:"last_scan_id"`
    LastScanDate time.Time `json:"last_scan_date"`
    FileCount    int64     `json:"file_count"`
    ImageCount   int64     `json:"image_count"`
}
```

#### Implementation Steps
1. **Pre-scan folder check**: Before starting a scan, query `FolderScanHistory` for the target folder
2. **Previous scan identification**: If found, retrieve the most recent complete scan for that folder
3. **Scan continuity validation**: Verify previous scan completed successfully (has `FinishedTime`)

### 2. Change Detection System

#### File System Analysis
Create new service: `pkg/core/change-detector.go`

```go
type ChangeDetector struct {
    db             *gorm.DB
    imageFileDAO   dao.ImageFileDAO
}

type FileChangeReport struct {
    NewFiles       []FileInfo    `json:"new_files"`
    ModifiedFiles  []FileInfo    `json:"modified_files"`
    DeletedFiles   []models.ImageFile `json:"deleted_files"`
    UnchangedFiles []models.ImageFile `json:"unchanged_files"`
    Summary        ChangeSummary `json:"summary"`
}

type FileInfo struct {
    Path         string    `json:"path"`
    Size         int64     `json:"size"`
    ModifiedAt   time.Time `json:"modified_at"`
    Extension    string    `json:"extension"`
}

type ChangeSummary struct {
    NewCount       int `json:"new_count"`
    ModifiedCount  int `json:"modified_count"`
    DeletedCount   int `json:"deleted_count"`
    UnchangedCount int `json:"unchanged_count"`
    TotalFiles     int `json:"total_files"`
}
```

#### Change Detection Logic
1. **Filesystem walk**: Enumerate all current files in target folder
2. **Database comparison**: Query previous scan's `ImageFile` records
3. **Change categorization**:
   - **New**: Files not in previous scan
   - **Modified**: Files with different `ModifiedAt` or `FileSize`
   - **Deleted**: Previous scan files not found in current filesystem
   - **Unchanged**: Files with matching path, size, and modification time

#### Performance Optimizations
- Use indexed queries on `FilePath` and `ModifiedAt`
- Stream processing for large folders
- Batch database operations
- Memory-efficient file iteration

### 3. User Options Interface

#### Frontend Modal Component
Create `IncrementalScanModal.svelte` to replace/extend `NewScanModal.svelte`:

```typescript
interface ScanOptions {
    scanType: 'full' | 'incremental' | 'reprocess_classification' | 'reprocess_hash';
    sizeThreshold?: number;
    enableClassification?: boolean;
    forceReprocess?: boolean;
}
```

#### User Interface Flow
1. **Folder Selection**: User selects folder (same as current)
2. **Previous Scan Detection**: Show previous scan info if exists:
   ```
   📁 This folder was last scanned on [DATE]
   Found [X] images in [Y] files

   Current analysis shows:
   ✨ [N] new files
   📝 [M] modified files
   🗑️ [D] deleted files
   ✅ [U] unchanged files
   ```

3. **Scan Type Selection**: Present radio button options:
   - **🚀 Quick Scan** (Recommended)
     - Process only new and modified files
     - Fastest option for folders scanned recently
     - Time estimate: ~X minutes

   - **🔄 Reprocess Classification**
     - Re-run AI classification on all images
     - Useful when classification settings changed
     - Time estimate: ~Y minutes

   - **🔍 Reprocess Image Analysis**
     - Regenerate hashes and thumbnails for all images
     - Useful when image processing improved
     - Time estimate: ~Z minutes

   - **🔥 Full Rescan**
     - Process everything from scratch
     - Use when you want to start fresh
     - Time estimate: ~W minutes

4. **Advanced Options**: Collapsible section for:
   - Custom size threshold
   - Force reprocessing of specific file types
   - Classification provider selection

### 4. Incremental Processing Implementation

#### Backend API Changes
Extend `StartScan` method:
```go
func (a *App) StartIncrementalScan(folderPath string, options ScanOptions) (*ScanPreview, error)
func (a *App) ExecuteScan(folderPath string, options ScanOptions) error
```

#### Processing Pipeline
1. **Preview Generation**: Return change analysis without processing
2. **Selective Processing**:
   - **Incremental**: Process only new/modified files
   - **Reprocess Classification**: Queue classification tasks for all existing images
   - **Reprocess Hash**: Regenerate hashes for all images
   - **Full**: Standard current behavior

#### Worker Pool Optimization
- Separate worker pools for different operation types
- Priority queuing (new files > modified > reprocessing)
- Progress tracking per operation type

### 5. Database Schema Updates

#### Migration Strategy
Create migration: `add_incremental_scan_support.sql`

```sql
-- Add fields to scan_passes table
ALTER TABLE scan_passes
ADD COLUMN previous_scan_id INTEGER REFERENCES scan_passes(id),
ADD COLUMN scan_type VARCHAR(50) DEFAULT 'full',
ADD COLUMN baseline_created BOOLEAN DEFAULT false;

-- Create folder scan history table
CREATE TABLE folder_scan_histories (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    folder_path VARCHAR(1000) NOT NULL UNIQUE,
    last_scan_id INTEGER NOT NULL REFERENCES scan_passes(id),
    last_scan_date TIMESTAMP NOT NULL,
    file_count BIGINT NOT NULL,
    image_count BIGINT NOT NULL
);

-- Add indexes for performance
CREATE INDEX idx_image_files_filepath ON image_files(file_path);
CREATE INDEX idx_image_files_modified_at ON image_files(modified_at);
CREATE INDEX idx_folder_scan_histories_path ON folder_scan_histories(folder_path);
CREATE INDEX idx_scan_passes_previous ON scan_passes(previous_scan_id);
```

#### Data Integrity
- Foreign key constraints for referential integrity
- Cascade deletion handling for scan pass cleanup
- Transaction-based operations for consistency

### 6. Performance Optimizations

#### File System Optimizations
- **Parallel directory traversal**: Use goroutines for large directory trees
- **Early termination**: Stop processing on user cancellation
- **Memory streaming**: Process files in chunks to avoid memory bloat

#### Database Optimizations
- **Batch operations**: Insert/update in configurable batches (default: 100)
- **Connection pooling**: Optimize database connection usage
- **Query optimization**: Use prepared statements and proper indexes

#### Caching Strategy
- **Folder metadata cache**: Cache folder scan history in memory
- **File stat cache**: Temporary cache of file system metadata during scan
- **Database query cache**: Cache common queries (folder history, recent scans)

## Implementation Phases

### Phase 1: Database Foundation (1-2 days)
**Commits:**
1. `feat: add incremental scan database schema and migrations`
2. `feat: implement folder scan history tracking service`
3. `feat: add change detection data models and interfaces`

**Deliverables:**
- Migration files for new schema
- `FolderScanHistory` model and DAO
- Basic change detection service structure

### Phase 2: Change Detection Engine (2-3 days)
**Commits:**
1. `feat: implement file system change detection service`
2. `feat: add change analysis and reporting functionality`
3. `feat: optimize change detection for large folders`

**Deliverables:**
- Complete `ChangeDetector` service
- File change analysis algorithms
- Performance benchmarks for various folder sizes

### Phase 3: Backend API Integration (2 days)
**Commits:**
1. `feat: extend scan API to support incremental operations`
2. `feat: implement scan preview functionality`
3. `feat: add incremental processing pipeline`

**Deliverables:**
- Updated `StartScan` API with options
- Preview generation endpoint
- Modified finder logic for selective processing

### Phase 4: Frontend User Interface (2-3 days)
**Commits:**
1. `feat: create incremental scan modal with options selection`
2. `feat: add scan preview display with change summary`
3. `feat: integrate incremental scan flow with existing UI`

**Deliverables:**
- `IncrementalScanModal.svelte` component
- Change summary visualization
- Integration with existing scan workflow

### Phase 5: Processing Pipeline (2-3 days)
**Commits:**
1. `feat: implement selective file processing for incremental scans`
2. `feat: add reprocessing options for classification and hashing`
3. `feat: optimize worker pools for different operation types`

**Deliverables:**
- Modified processing pipeline
- Reprocessing workflows
- Performance monitoring and progress tracking

### Phase 6: Testing and Optimization (1-2 days)
**Commits:**
1. `test: add comprehensive tests for incremental scanning`
2. `perf: optimize database queries and file system operations`
3. `docs: update documentation for incremental scanning features`

**Deliverables:**
- Unit and integration tests
- Performance benchmarks
- User documentation updates

## Success Metrics

### Performance Improvements
- **Scan time reduction**: 70-90% faster for folders with <20% changes
- **Resource usage**: 50% less CPU/memory for incremental scans
- **User experience**: <5 second preview generation for folders up to 10,000 images

### User Experience Goals
- **Clarity**: Users understand their options within 10 seconds
- **Efficiency**: Most users choose incremental scan when appropriate
- **Reliability**: 99%+ accuracy in change detection

## Risk Mitigation

### Data Consistency Risks
- **Risk**: Previous scan data corruption affecting incremental scans
- **Mitigation**: Validation checks and fallback to full scan

### Performance Risks
- **Risk**: Change detection slower than full scan for certain folder types
- **Mitigation**: Benchmarking and adaptive algorithm selection

### User Experience Risks
- **Risk**: Too many options overwhelming users
- **Mitigation**: Smart defaults and progressive disclosure of advanced options

## Future Enhancements

### Advanced Features (Future Phases)
1. **Scheduled Scans**: Automatic incremental scans on folder changes
2. **Folder Watching**: Real-time monitoring with file system watchers
3. **Multi-folder Sync**: Coordinated scanning across related folders
4. **Scan Templates**: Saved configurations for common scan patterns
5. **AI-Powered Recommendations**: Suggest optimal scan type based on folder characteristics

### Integration Opportunities
1. **Cloud Storage**: Support for monitoring cloud-synced folders
2. **Photo Management Integration**: Connect with existing photo management tools
3. **Backup Systems**: Coordinate with backup software for change detection