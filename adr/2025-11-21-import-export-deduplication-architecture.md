# ADR: Import/Export Deduplication Architecture

**Date:** 2025-11-21
**Status:** Implemented
**Implements:** Plans 001-005

## Context and Problem Statement

Photo Squirrel users accumulate large collections of images from multiple sources (SD cards, external drives, downloads) and often unknowingly create duplicates when importing or exporting photos. The core problem is:

1. Users want to maintain a "clean" baseline photo library free from duplicates
2. When importing from external devices (SD cards, USB drives), users need to identify and skip images already in their collection
3. When exporting selected images, users need assurance they won't create duplicates in their target folder
4. The process must be transparent, safe, and give users control over decisions

This required a comprehensive system spanning database schema, backend services, and frontend UX.

## Decision Drivers

- **Safety First:** Never automatically delete files; separate duplicates rather than remove them
- **User Control:** Preview changes before committing; allow manual review of uncertain matches
- **Performance:** Hash-based comparison for fast duplicate detection across large collections
- **Transparency:** Clear visibility into what will happen before it happens
- **Baseline Concept:** Single source of truth for "clean" library against which all imports/exports are validated

## Architectural Decisions

### 1. Baseline Folder Architecture

**Decision:** Implement a designated "baseline folder" concept as the canonical clean photo library.

**Rationale:**
- Provides clear mental model: one folder is the "source of truth"
- All import/export operations reference this baseline for deduplication
- Baseline can be scanned once and tracked incrementally
- Enables both import deduplication (checking against baseline) and export deduplication (preventing duplicates in baseline)

**Implementation:**
- `BaselineScan` model tracks the baseline folder path and scan metadata
- `is_baseline` flag on `ImageFile` marks images that are part of the baseline
- First-time setup wizard guides users to designate their baseline folder
- Baseline folder can be rescanned or changed via settings

### 2. Import Workflow with Three-Phase Processing

**Decision:** Separate import into distinct phases: scan → hash → compare → review → execute.

**Rationale:**
- Clear separation of concerns for each processing stage
- Allows progress tracking and error recovery at each phase
- Users can review decisions before committing changes
- Async processing prevents UI blocking on large imports

**Implementation:**
- **Phase 1 (Scan):** Quick filesystem scan to enumerate image files
- **Phase 2 (Hash):** Generate perceptual hashes for each image
- **Phase 3 (Compare):** Compare import hashes against baseline using hamming distance
- **Phase 4 (Review):** Present decisions to user with confidence scores
- **Phase 5 (Execute):** Copy approved files to baseline with date-based organization

**Database Schema:**
```sql
-- Tracks import sessions from external devices
CREATE TABLE import_sessions (
    id INTEGER PRIMARY KEY,
    source_path TEXT NOT NULL,
    total_images INTEGER,
    status TEXT, -- 'pending', 'scanning', 'comparing', 'ready', 'importing', 'completed'
    created_at DATETIME,
    completed_at DATETIME
);

-- Stores per-image import decisions
CREATE TABLE import_decisions (
    id INTEGER PRIMARY KEY,
    import_session_id INTEGER,
    image_file_id INTEGER,
    decision TEXT, -- 'import', 'skip', 'pending'
    confidence INTEGER, -- 0-100, based on hamming distance
    matched_baseline_image_id INTEGER, -- NULL if unique
    reason TEXT
);
```

### 3. Export Tracking and Deduplication

**Decision:** Track all exports in a history table and check against this before each export.

**Rationale:**
- Prevents re-exporting images already in target folder
- Provides audit trail of what was exported when
- Enables "smart export" that only copies new/changed images
- Session-based tracking allows bulk export operations

**Implementation:**
- `ExportSession` tracks bulk export operations
- `ExportHistory` records each individual file exported with hash and path
- Before export, query history by hash and target folder prefix
- Preview mode shows user what will be exported vs skipped

**Database Schema:**
```sql
-- Tracks export sessions
CREATE TABLE export_sessions (
    id INTEGER PRIMARY KEY,
    target_folder TEXT NOT NULL,
    total_images INTEGER,
    exported_count INTEGER,
    skipped_count INTEGER,
    status TEXT
);

-- History of every file ever exported
CREATE TABLE export_history (
    id INTEGER PRIMARY KEY,
    image_file_id INTEGER,
    export_path TEXT NOT NULL,
    image_hash TEXT, -- For duplicate detection
    file_size INTEGER,
    export_session_id INTEGER,
    created_at DATETIME
);
```

### 4. Hamming Distance for Duplicate Detection

**Decision:** Use perceptual hash hamming distance with configurable thresholds for duplicate matching.

**Rationale:**
- Perceptual hashing (already used in Photo Squirrel) handles minor variations
- Hamming distance provides a numeric confidence score
- Threshold-based categorization: exact (0), high confidence (<5), review needed (<10), likely unique (≥10)
- Fast comparison: integer operations on 64-bit hashes

**Confidence Scoring:**
```go
hamming := calculateHammingDistance(importHash, baselineHash)

if hamming == 0 {
    confidence = 100  // Exact duplicate
    decision = "skip"
} else if hamming <= threshold {
    confidence = 100 - (hamming * 10)  // e.g., hamming=3 → 70%
    decision = "pending"  // User review
} else {
    confidence = 0
    decision = "import"  // Unique
}
```

### 5. Cross-Platform Device Monitoring

**Decision:** Implement polling-based device detection rather than native OS hooks.

**Rationale:**
- Maximizes compatibility across Linux, macOS, Windows
- Avoids complex native dependencies and CGo requirements
- Polling every 2-5 seconds provides acceptable responsiveness
- Quick image scan (max 100 files, 3 levels deep) determines if device has photos

**Platform-Specific Implementations:**
- **Unix (Linux/macOS):** Parse `/proc/mounts` or `/etc/mtab` for mount points
- **Windows:** Use Win32 `GetLogicalDrives()` API
- Unified `DeviceMonitorService` abstracts platform differences
- Events emitted via Wails runtime to frontend

### 6. Date-Based Export Organization

**Decision:** Organize exported files by date (YYYY/MM-Month) within target folder.

**Rationale:**
- Natural organization that mirrors how users think about photos
- Prevents flat directory with thousands of files
- Uses ModifiedAt or CreatedAt metadata from EXIF
- Format `2024/11-November/photo.jpg` is human-readable

**Collision Handling:**
- Check if file exists at target path
- If exists and skipDuplicates=true: skip export
- If exists and skipDuplicates=false: append numeric suffix `_1`, `_2`, etc.

### 7. Frontend Onboarding and Real-Time Notifications

**Decision:** Implement first-time setup wizard and toast notifications for device insertion.

**Rationale:**
- Baseline folder is critical concept that must be explained upfront
- Setup wizard ensures users understand the baseline folder before first use
- Toast notifications provide immediate feedback when devices inserted
- Non-blocking UX allows users to continue working if desired

**UX Flow:**
```
First Launch → Welcome Wizard → Baseline Setup → Scan Baseline → Ready
                                                               ↓
Device Inserted → Toast Notification → Review Import → Select → Import
                                                                      ↓
Export Workflow → Preview Duplicates → Confirm → Execute → History Tracking
```

## Consequences

### Positive

- **Clear Mental Model:** Users have one "clean" folder (baseline) that Photo Squirrel protects
- **Transparent Operations:** Preview before commit for both imports and exports
- **Audit Trail:** Complete history of what was imported/exported and when
- **Flexible Thresholds:** Configurable hamming distance allows tuning duplicate detection
- **Cross-Platform:** Works on Linux, macOS, Windows without platform-specific UI
- **Performance:** Hash-based comparison is fast even with 100k+ image collections
- **Safety:** No automatic deletion; duplicates separated for user review

### Negative

- **Storage Overhead:** Export history grows with every export (mitigated by hash indexing)
- **Polling Latency:** 2-5 second delay before device detection (acceptable tradeoff for compatibility)
- **Initial Baseline Scan:** Large libraries may take minutes to scan initially (one-time cost)
- **Manual Review Required:** High-confidence but not exact matches require user decision (intentional for safety)

### Trade-offs

- **Baseline Constraint vs Flexibility:** Requiring baseline setup adds friction for first-time users, but ensures proper configuration
- **Polling vs Native Events:** Polling uses slightly more CPU but avoids platform-specific complexity
- **Session Tracking vs Stateless:** Session-based approach adds database rows but provides valuable history

## Implementation Notes

### Key Files Created/Modified

**Backend:**
- `pkg/models/baseline-scan.go` - Baseline folder tracking
- `pkg/models/import-session.go` - Import workflow models
- `pkg/models/export-history.go` - Export tracking models
- `pkg/dao/sqlite/*_dao.go` - SQLite DAOs for all new models
- `pkg/services/import_service.go` - Import workflow orchestration
- `pkg/services/export_service.go` - Enhanced with deduplication
- `pkg/storage/*.go` - Cross-platform device monitoring
- `pkg/app/app.go` - 15+ new API methods for frontend integration

**Frontend:**
- `frontend/src/components/WelcomeWizard.svelte` - First-time setup
- `frontend/src/components/DeviceNotificationManager.svelte` - Device events
- `frontend/src/components/DeviceNotificationToast.svelte` - Toast UI
- `frontend/src/components/ImageComparisonCard.svelte` - Import review
- `frontend/src/routes/+layout.svelte` - App-level integration

**Database:**
- Migration 003: baseline_scans, import_sessions, import_decisions tables
- Migration 004: export_sessions, export_history tables
- Added `is_baseline` field to image_files table

### Configuration

New environment variables:
```bash
# Baseline folder configuration
BASELINE_FOLDER=/path/to/clean/photos
BASELINE_DISTANCE_THRESHOLD=10  # Hamming distance for duplicates
BASELINE_AUTO_RESCAN=false

# Storage monitoring
STORAGE_MONITORING_ENABLED=true
STORAGE_MONITORING_INTERVAL=3000  # milliseconds
```

### Testing Considerations

- Mock device insertion events for frontend testing
- Test hamming distance edge cases (0, threshold, threshold+1)
- Verify export history prevents re-exports correctly
- Test date-based folder organization with various EXIF dates
- Validate wizard flow with setup_completed flag
- Cross-platform device detection on all three OSes

## Related Decisions

- Perceptual hashing already established in Photo Squirrel (average hash algorithm)
- Worker pool concurrency pattern used throughout (avoid mutexes/semaphores per project preference)
- DAO pattern with GORM for database abstraction
- Wails runtime events for frontend communication

## References

- Original feature request: Import/export deduplication against baseline folder
- Plans 001-005 in `plans/` directory (now deleted per workflow)
- Project documentation: `CLAUDE.md` sections on architecture and development workflow
