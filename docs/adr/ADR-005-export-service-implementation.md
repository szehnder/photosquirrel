# ADR-005: Export Service Implementation

**Date:** 2025-10-09
**Status:** Accepted

## Problem
Users need a safe way to preserve important flagged images before deleting duplicates. The export operation must:
- **Copy** files (not move) to preserve originals
- Support flat or structured directory layouts
- Optionally include metadata (notes, tags) as companion files
- Handle errors gracefully and report results per-file
- Preserve file permissions and timestamps
- Work with both default and custom export destinations

This is a critical safety feature - users must be confident they won't lose important photos.

## Decision
Implement `ExportService` in `pkg/services/export_service.go` with:

**Core Components:**
- `ExportOptions` struct: destination path, preserve structure flag, include metadata flag
- `ExportResult` struct: per-file results with success/error status
- `ExportFlaggedImages(opts ExportOptions)` method: main export logic
- Dependency injection with `FlaggedImageDAO` and `ImageFileService`

**Export Behavior:**
- **Copy operation:** Uses `io.Copy` to preserve original files
- **Preserve structure:** Optionally maintains source directory structure relative to scan root
- **Flat export:** Places all files in destination root (with collision handling via unique suffixes)
- **Metadata files:** Creates `.metadata.json` companion files when requested
- **Permission preservation:** Copies file mode from source
- **Per-file error handling:** One file failure doesn't stop entire export

**API Methods:**
- `ExportFlaggedImages(destinationPath, preserveStructure, includeMetadata) ([]ExportResult, error)`
- `ExportFlaggedImagesToDefault(includeMetadata) ([]ExportResult, error)` - uses settings default path

## Rationale
- **Copy vs Move:** Users want to review and verify before deleting originals; copying is safer
- **Result per file:** Allows UI to show detailed progress and partial success
- **Preserve structure option:** Some users want organized exports, others want simple flat folders
- **Metadata companion files:** JSON format is portable and human-readable; easily parsed by other tools
- **Graceful degradation:** Export continues even if individual files fail (network drives, permissions, etc.)
- **Service layer pattern:** Keeps business logic separate from API layer; testable and reusable
- **DI-based:** Injected dependencies make testing easier and follow project patterns

## Consequences
- **Benefits:**
  - Safe operation - originals never touched during export
  - Detailed feedback - users know exactly what succeeded/failed
  - Flexible layouts - supports both organized and simple export structures
  - Portable metadata - JSON files work across platforms and tools
  - Robust error handling - partial failures don't break entire export
  - Reusable service - can be called from multiple places (API, CLI, batch jobs)
  - Testable - dependencies injected, easy to mock

- **Tradeoffs:**
  - Doubles disk space temporarily (copies, not moves)
  - Flat export with many files could have name collisions (mitigated by unique suffixes)
  - Metadata in separate files, not embedded in EXIF (simpler but two files per image)
  - No deduplication - if two flagged images are duplicates, both get copied
  - No progress streaming - results returned after all files processed
  - Memory footprint - all results held in memory

## Alternatives
- **Move files instead of copy:** Risky; users might not have backups
- **Embed metadata in EXIF:** More complex; not all image formats support it; requires image re-encoding
- **Single result (success/failure):** Less informative; harder to diagnose issues
- **Streaming results via channel:** More complex for marginal benefit with typical flag counts
- **Background job with progress updates:** Overkill for initial version; can add later
- **Zip archive export:** Useful but adds complexity; can be separate feature
- **Deduplication during export:** Complex; defeats purpose if user wants multiple copies

## Implementation Notes
- File: `pkg/services/export_service.go`
- Registered in DI container: `pkg/config/app-config.go`
- API exposed through: `pkg/app/app.go`
  - `ExportFlaggedImages(path, preserveStructure, includeMetadata)`
  - `ExportFlaggedImagesToDefault(includeMetadata)`

**Export Logic Flow:**
1. Get all flagged images from DAO
2. Create destination directory with `os.MkdirAll`
3. For each flagged image:
   - Determine destination path (flat or structured)
   - Handle filename collisions with numeric suffixes
   - Copy file using `io.Copy`
   - Preserve file mode with `os.Chmod`
   - Create metadata JSON if requested
   - Record result (success or error)
4. Return array of results

**Metadata JSON Format:**
```json
{
  "image_file_id": 123,
  "original_path": "/path/to/original.jpg",
  "flagged_at": "2025-10-09T10:30:00Z",
  "notes": "Important family photo",
  "tags": ["family", "vacation", "2024"]
}
```

**Error Handling:**
- File read errors: logged, export continues with error result
- Destination write errors: logged, export continues
- Permission errors: logged, export continues
- Individual errors don't fail entire export
- Summary results allow UI to show what worked and what didn't

**Future Enhancements:**
- Progress callback for streaming UI updates
- Export to zip archive option
- Selective export (choose which flagged images)
- Export with unflagging option
- Batch size limiting for large exports
