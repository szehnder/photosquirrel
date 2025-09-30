# Duplicate Cleanup & Cluster Management Strategy

## Executive Summary

Photo Squirrel helps users clean up massive photo libraries with thousands of duplicates. The core challenge: **reviewing 4000+ duplicate pairs is overwhelming**. Solution: **cluster-based duplicate detection** groups similar images into ~150 manageable clusters.

This document defines the complete strategy for safely identifying, reviewing, and archiving duplicate images while preserving the highest quality versions.

## Problem Statement

### User Context (from CLAUDE.md)
> "I have collected many images files over time, and in some cases I didn't know if I had already saved the images or photo library to my hard drive, so in an abundance of caution, I likely stored copies upon copies of things. Now finding anything I actually care about or organizing them is really hard. I need this app to help me sift through the trolls of image files that I have, identify duplicates and help me clean them up, but **above all else I need it to be careful** and help ME be careful to not lose something really important like photos of my child, key moments and people, pets, etc."

### Key Requirements
1. **Safety First** - No permanent deletion, fully reversible actions
2. **Quality Preservation** - Always keep highest resolution/quality version
3. **Transparency** - User sees exactly what will happen before it happens
4. **Efficiency** - Process thousands of images quickly but carefully
5. **Future-Proof** - Cleaned library ready for import into Apple Photos, Google Photos, etc.

## Current State Analysis

### What Works
- ✅ Clustering detects duplicate groups (LSH + Union-Find algorithm)
- ✅ Backend API returns cluster summaries (`GetDuplicateClusters`)
- ✅ Frontend displays cluster count and loads cluster details
- ✅ Quality metrics available (file size, resolution, EXIF data)

### What's Broken
- ❌ **Thumbnails don't display** - Data type mismatch ([]byte vs base64 string)
- ❌ **No decision workflow** - Can see duplicates but can't act on them
- ❌ **No recommendation system** - User must manually compare quality
- ❌ **No archive mechanism** - No safe way to remove duplicates

## Architecture Overview

### Current Cluster Detection Flow
```
1. User scans directory → creates ScanPass
2. Images hashed → stored in image_files table
3. LSH algorithm finds similar images → lsh_buckets table
4. Union-Find clusters duplicates → duplicate_clusters table
5. Frontend displays cluster summaries
```

### Proposed Decision & Archive Flow
```
6. User reviews cluster in modal
   ↓
7. System recommends highest quality image (auto-selected)
   ↓
8. User confirms or selects different image
   ↓
9. Backend moves duplicates to .duplicates/ folder
   ↓
10. Manifest file tracks all moves (reversible)
    ↓
11. Database marks images as 'archived'
    ↓
12. Clean library remains with best quality images
```

## Phase 1: Fix Thumbnail Display

### Problem
`GetClusterDetails()` loads thumbnails into `ImageFile.Thumbnail` ([]byte field), but:
1. `LoadImageThumbnail()` returns base64 string, stored as bytes
2. Frontend expects `thumbnail_base64` string field
3. Result: Double encoding or missing field → no image display

### Solution
Add computed `ThumbnailBase64` string field to ImageFile model.

**Files Modified:**
- `pkg/models/image-file.go`
- `pkg/app/app.go` (GetClusterDetails method)
- Run `task gen-ts` to update TypeScript definitions

**Code Changes:**
```go
// pkg/models/image-file.go
type ImageFile struct {
    // ... existing fields ...
    Thumbnail       []byte  `json:"-"`                    // Don't serialize
    ThumbnailBase64 string  `json:"thumbnail_base64"`     // Frontend uses this
}
```

```go
// pkg/app/app.go - GetClusterDetails()
for i := range members {
    if thumbnail, err := core.LoadImageThumbnail(members[i].FilePath); err == nil {
        members[i].ThumbnailBase64 = thumbnail  // Direct assignment
    }
}
```

## Phase 2: Smart Representative Selection

### Quality Ranking Algorithm

When forming clusters, the representative image should be the **highest quality** image in the group.

**Quality Metrics (in priority order):**

1. **Resolution** (width × height) - Higher is better
   - 4032×3024 (12MP) beats 1920×1080 (2MP)

2. **File Size** - Larger usually means less compression
   - 3.5MB beats 1.2MB for same resolution

3. **EXIF Data Presence** - Metadata intact vs stripped
   - Has camera info + GPS + timestamps beats stripped JPEG

4. **Modification Date** - More recent (assumes user kept best version)
   - 2024-09-30 beats 2020-01-15

### Implementation

**Backend Changes:**
```go
// pkg/clustering/cluster_manager.go
func selectRepresentative(images []models.ImageFile) uint {
    best := images[0]
    for _, img := range images[1:] {
        if isHigherQuality(img, best) {
            best = img
        }
    }
    return best.ID
}

func isHigherQuality(img1, img2 models.ImageFile) bool {
    // 1. Compare resolution
    res1 := getResolution(img1)
    res2 := getResolution(img2)
    if res1 != res2 {
        return res1 > res2
    }

    // 2. Compare file size
    if img1.FileSize != img2.FileSize {
        return img1.FileSize > img2.FileSize
    }

    // 3. Check EXIF presence
    has1 := img1.ExifData != nil && len(img1.ExifData) > 0
    has2 := img2.ExifData != nil && len(img2.ExifData) > 0
    if has1 != has2 {
        return has1
    }

    // 4. Compare modification dates
    return img1.ModifiedAt.After(img2.ModifiedAt)
}
```

**Frontend Changes:**
- Add quality indicators to each image in cluster modal
- Highlight recommended image with green border
- Show badge: "Recommended - Highest Quality"
- Display metrics: "4032×3024 • 3.5 MB • Has EXIF"

## Phase 3: Cluster Decision Workflow

### User Interface Flow

#### Cluster Modal Layout
```
┌─────────────────────────────────────────────────┐
│ Cluster #123 - 5 Similar Images                │
├─────────────────────────────────────────────────┤
│                                                 │
│  ┌──────────────┐  ┌────────┐  ┌────────┐     │
│  │   [Image]    │  │ [Img]  │  │ [Img]  │ ... │
│  │              │  │        │  │        │     │
│  │ ✓ RECOMMENDED│  │        │  │        │     │
│  │ 4032×3024    │  │ 1920×  │  │ 1920×  │     │
│  │ 3.5 MB       │  │ 1.2 MB │  │ 800 KB │     │
│  │ Has EXIF     │  │ No EXIF│  │ No EXIF│     │
│  └──────────────┘  └────────┘  └────────┘     │
│     [Selected]       [ ]         [ ]           │
│                                                 │
├─────────────────────────────────────────────────┤
│ Decision:                                       │
│  ○ Keep Recommended (Archive 4 duplicates)      │
│  ○ Keep Selected Image (Choose different)       │
│  ○ Keep Multiple (Select which to keep)         │
│  ○ Mark Reviewed (Keep all for now)             │
│                                                 │
│ [Preview Changes]  [Cancel]  [Apply Decision]  │
└─────────────────────────────────────────────────┘
```

### Backend API Design

#### New Methods

```go
// pkg/app/app.go

// GetClusterRecommendation returns the recommended image to keep
func (a *App) GetClusterRecommendation(clusterID uint) (*ClusterRecommendation, error)

// PreviewClusterAction shows what will happen without executing
func (a *App) PreviewClusterAction(clusterID uint, keepImageIDs []uint, action string) (*ClusterActionPreview, error)

// HandleClusterDecision executes the user's decision
func (a *App) HandleClusterDecision(clusterID uint, keepImageIDs []uint, action string) error
```

#### Data Models

```go
type ClusterRecommendation struct {
    ClusterID         uint                `json:"cluster_id"`
    RecommendedID     uint                `json:"recommended_id"`
    Reason            string              `json:"reason"`
    QualityMetrics    map[string]string   `json:"quality_metrics"`
}

type ClusterActionPreview struct {
    ClusterID         uint                `json:"cluster_id"`
    ImagesToKeep      []models.ImageFile  `json:"images_to_keep"`
    ImagesToArchive   []models.ImageFile  `json:"images_to_archive"`
    ArchivePath       string              `json:"archive_path"`
    TotalSizeReclaim  int64               `json:"total_size_reclaim"`
}

type ClusterDecision struct {
    ID              uint      `gorm:"primarykey"`
    ClusterID       uint      `gorm:"index" json:"cluster_id"`
    KeptImageIDs    string    `json:"kept_image_ids"`  // JSON array
    ArchivedIDs     string    `json:"archived_ids"`    // JSON array
    Action          string    `json:"action"`          // "archive", "delete", "keep_all"
    DecidedAt       time.Time `json:"decided_at"`
}
```

## Phase 4: Safe Duplicate Management Strategy

### Directory Structure

```
/path/to/photos/                              # User's original scan directory
├── IMG_001.jpg                               # Kept (highest quality)
├── IMG_002.jpg                               # Kept
├── Vacation/
│   ├── photo1.jpg                            # Kept
│   └── photo2.jpg                            # Kept
│
└── .duplicates/                              # Hidden archive folder
    ├── .manifest.json                        # Master tracking file
    ├── 2025-09-30_120000/                    # Session timestamp
    │   ├── cluster_123/
    │   │   ├── IMG_001_copy.jpg              # Archived duplicate
    │   │   └── IMG_001_low_res.jpg           # Archived duplicate
    │   └── cluster_124/
    │       └── photo1_duplicate.jpg
    │
    └── restored/                             # Previously restored items
        └── 2025-10-01_150000/
            └── IMG_001_copy.jpg              # User restored this
```

### Manifest File Format

**Purpose:** Track every archive operation for full reversibility and audit trail.

**Location:** `/path/to/photos/.duplicates/.manifest.json`

```json
{
  "version": "1.0.0",
  "created_at": "2025-09-30T12:00:00Z",
  "last_updated": "2025-09-30T14:30:00Z",
  "scan_directory": "/path/to/photos",
  "archive_sessions": [
    {
      "session_id": "2025-09-30_120000",
      "started_at": "2025-09-30T12:00:00Z",
      "completed_at": "2025-09-30T12:15:00Z",
      "scan_pass_id": 15,
      "clusters_processed": 150,
      "images_archived": 542,
      "space_reclaimed_bytes": 1234567890,
      "clusters": [
        {
          "cluster_id": 123,
          "processed_at": "2025-09-30T12:00:15Z",
          "decision": "keep_recommended",
          "kept_images": [
            {
              "image_id": 456,
              "file_path": "/path/to/photos/IMG_001.jpg",
              "file_size": 3670016,
              "resolution": "4032x3024",
              "reason_kept": "highest_quality"
            }
          ],
          "archived_images": [
            {
              "image_id": 457,
              "original_path": "/path/to/photos/IMG_001_copy.jpg",
              "archive_path": ".duplicates/2025-09-30_120000/cluster_123/IMG_001_copy.jpg",
              "file_size": 1234567,
              "resolution": "1920x1080",
              "reason_archived": "lower_resolution",
              "archived_at": "2025-09-30T12:00:15Z",
              "md5_checksum": "a1b2c3d4e5f6...",
              "verified": true
            },
            {
              "image_id": 458,
              "original_path": "/path/to/photos/IMG_001_low_res.jpg",
              "archive_path": ".duplicates/2025-09-30_120000/cluster_123/IMG_001_low_res.jpg",
              "file_size": 823456,
              "resolution": "1024x768",
              "reason_archived": "much_lower_resolution",
              "archived_at": "2025-09-30T12:00:15Z",
              "md5_checksum": "f6e5d4c3b2a1...",
              "verified": true
            }
          ]
        }
      ]
    }
  ],
  "restore_history": [
    {
      "restored_at": "2025-10-01T15:00:00Z",
      "session_id": "2025-09-30_120000",
      "cluster_id": 125,
      "image_id": 500,
      "from_path": ".duplicates/2025-09-30_120000/cluster_125/photo.jpg",
      "to_path": "/path/to/photos/photo.jpg",
      "reason": "user_requested"
    }
  ]
}
```

### Archive Operations Module

**New Package:** `pkg/archive/`

#### File: `pkg/archive/manager.go`
```go
package archive

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/szehnder/imagehoarder/pkg/models"
)

type ArchiveManager struct {
    scanDirectory string
    archiveDir    string
    manifest      *Manifest
}

func NewArchiveManager(scanDirectory string) (*ArchiveManager, error) {
    archiveDir := filepath.Join(scanDirectory, ".duplicates")

    am := &ArchiveManager{
        scanDirectory: scanDirectory,
        archiveDir:    archiveDir,
    }

    // Load or create manifest
    if err := am.loadManifest(); err != nil {
        return nil, err
    }

    return am, nil
}

// ArchiveCluster moves duplicate images to archive folder
func (am *ArchiveManager) ArchiveCluster(clusterID uint, keepIDs []uint, archiveImages []models.ImageFile) (*ArchiveSession, error) {
    session := am.createSession()

    for _, img := range archiveImages {
        // Create destination path
        destPath := am.generateArchivePath(session.ID, clusterID, img.FileName)

        // Copy file (don't move yet, for safety)
        if err := am.copyFile(img.FilePath, destPath); err != nil {
            return nil, fmt.Errorf("failed to copy %s: %w", img.FilePath, err)
        }

        // Verify copy
        if !am.verifyFileCopy(img.FilePath, destPath) {
            return nil, fmt.Errorf("verification failed for %s", img.FilePath)
        }

        // Record in manifest
        session.AddArchivedImage(clusterID, img, destPath)
    }

    // Update manifest
    am.manifest.AddSession(session)
    am.saveManifest()

    return session, nil
}

// RestoreImage moves archived image back to original location
func (am *ArchiveManager) RestoreImage(clusterID uint, imageID uint) error {
    // Find in manifest
    record := am.manifest.FindArchivedImage(clusterID, imageID)
    if record == nil {
        return fmt.Errorf("archived image not found")
    }

    // Verify archive file exists
    archivePath := filepath.Join(am.scanDirectory, record.ArchivePath)
    if !fileExists(archivePath) {
        return fmt.Errorf("archived file not found: %s", archivePath)
    }

    // Copy back to original location
    if err := am.copyFile(archivePath, record.OriginalPath); err != nil {
        return err
    }

    // Record restore in manifest
    am.manifest.RecordRestore(clusterID, imageID, record.OriginalPath)
    am.saveManifest()

    return nil
}

// GetArchiveStats returns statistics about archived images
func (am *ArchiveManager) GetArchiveStats() ArchiveStats {
    // Calculate from manifest
    return am.manifest.CalculateStats()
}
```

#### File: `pkg/archive/manifest.go`
```go
package archive

import (
    "crypto/md5"
    "encoding/json"
    "io"
    "os"
    "path/filepath"
    "time"
)

type Manifest struct {
    Version         string             `json:"version"`
    CreatedAt       time.Time          `json:"created_at"`
    LastUpdated     time.Time          `json:"last_updated"`
    ScanDirectory   string             `json:"scan_directory"`
    ArchiveSessions []ArchiveSession   `json:"archive_sessions"`
    RestoreHistory  []RestoreRecord    `json:"restore_history"`
}

type ArchiveSession struct {
    ID                  string          `json:"session_id"`
    StartedAt           time.Time       `json:"started_at"`
    CompletedAt         time.Time       `json:"completed_at"`
    ScanPassID          uint            `json:"scan_pass_id"`
    ClustersProcessed   int             `json:"clusters_processed"`
    ImagesArchived      int             `json:"images_archived"`
    SpaceReclaimedBytes int64           `json:"space_reclaimed_bytes"`
    Clusters            []ClusterRecord `json:"clusters"`
}

type ClusterRecord struct {
    ClusterID      uint              `json:"cluster_id"`
    ProcessedAt    time.Time         `json:"processed_at"`
    Decision       string            `json:"decision"`
    KeptImages     []ImageRecord     `json:"kept_images"`
    ArchivedImages []ArchivedImage   `json:"archived_images"`
}

type ImageRecord struct {
    ImageID     uint   `json:"image_id"`
    FilePath    string `json:"file_path"`
    FileSize    int64  `json:"file_size"`
    Resolution  string `json:"resolution"`
    ReasonKept  string `json:"reason_kept"`
}

type ArchivedImage struct {
    ImageID         uint      `json:"image_id"`
    OriginalPath    string    `json:"original_path"`
    ArchivePath     string    `json:"archive_path"`
    FileSize        int64     `json:"file_size"`
    Resolution      string    `json:"resolution"`
    ReasonArchived  string    `json:"reason_archived"`
    ArchivedAt      time.Time `json:"archived_at"`
    MD5Checksum     string    `json:"md5_checksum"`
    Verified        bool      `json:"verified"`
}

type RestoreRecord struct {
    RestoredAt time.Time `json:"restored_at"`
    SessionID  string    `json:"session_id"`
    ClusterID  uint      `json:"cluster_id"`
    ImageID    uint      `json:"image_id"`
    FromPath   string    `json:"from_path"`
    ToPath     string    `json:"to_path"`
    Reason     string    `json:"reason"`
}

func (m *Manifest) Save(path string) error {
    m.LastUpdated = time.Now()

    data, err := json.MarshalIndent(m, "", "  ")
    if err != nil {
        return err
    }

    return os.WriteFile(path, data, 0644)
}

func LoadManifest(path string) (*Manifest, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            // Create new manifest
            return &Manifest{
                Version:         "1.0.0",
                CreatedAt:       time.Now(),
                LastUpdated:     time.Now(),
                ArchiveSessions: []ArchiveSession{},
                RestoreHistory:  []RestoreRecord{},
            }, nil
        }
        return nil, err
    }

    var manifest Manifest
    if err := json.Unmarshal(data, &manifest); err != nil {
        return nil, err
    }

    return &manifest, nil
}

func calculateMD5(filePath string) (string, error) {
    file, err := os.Open(filePath)
    if err != nil {
        return "", err
    }
    defer file.Close()

    hash := md5.New()
    if _, err := io.Copy(hash, file); err != nil {
        return "", err
    }

    return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
```

### Safety Features

#### 1. Dry Run Mode
- Show preview of what will happen
- Calculate total space reclaimed
- List all files that will be moved
- User must explicitly confirm

#### 2. Copy-Then-Verify
- Never move files directly
- Always copy first
- Verify MD5 checksum matches
- Only delete original after verification
- Optional: Keep original for X days before deletion

#### 3. Disk Space Checks
- Check available space before archiving
- Require at least 10% free space remaining
- Abort if archive would fill disk

#### 4. Batch Confirmation
- Warn if >10 images will be archived in one action
- Require explicit confirmation for >100 images
- Show summary: "Archive 542 images, reclaim 1.2 GB"

## Phase 5: Enhanced UI Features

### Cluster Modal Component

**New Component:** `frontend/src/components/ClusterDetailsModal.svelte`

Features:
- Grid view of all cluster members
- Quality indicators for each image
- Recommended image pre-selected with visual indicator
- Side-by-side comparison mode (click to enlarge)
- Multi-select mode for keeping multiple images
- Preview panel showing decision impact

### Batch Review Workflow

**Component:** `frontend/src/components/BatchReviewWorkflow.svelte`

Features:
- Navigate through clusters (Next/Previous buttons)
- Progress indicator: "15 / 150 clusters reviewed"
- Keyboard shortcuts (N = next, P = previous, K = keep recommended, A = keep all)
- Auto-advance to next cluster after decision
- "Skip for now" option
- Undo last decision

### Settings Panel

**Section:** Duplicate Management Settings

Options:
- **Default Action:**
  - [ ] Always ask me
  - [x] Keep recommended (auto-select highest quality)
  - [ ] Keep all (just mark as reviewed)

- **Archive Location:**
  - [x] `.duplicates` in scan directory
  - [ ] Custom path: ___________

- **Safety Features:**
  - [x] Require confirmation for batches >10 images
  - [x] Enable dry-run preview before applying
  - [x] Create manifest file (recommended)
  - [ ] Keep original files for ___ days before deletion

- **Quality Ranking:**
  - [x] Prioritize resolution
  - [x] Prioritize file size
  - [x] Prioritize EXIF data
  - Minimum quality difference to auto-recommend: [ 20% ]

## Phase 6: Restore & Review Tools

### Restore Interface

**New View:** Archive Browser

Features:
- Browse archived images by session date
- View manifest details for each session
- Preview images before restoring
- Restore individual images or entire clusters
- "Undo entire session" option
- Statistics: Images archived, space reclaimed

### Audit Trail

**New View:** Archive History

Features:
- Chronological list of all archive operations
- Filter by date, cluster, action type
- Export to CSV for external analysis
- Verify integrity (check if archived files still exist)

## Database Schema Changes

### New Table: `cluster_decisions`

```sql
CREATE TABLE cluster_decisions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cluster_id INTEGER NOT NULL,
    scan_pass_id INTEGER NOT NULL,
    kept_image_ids TEXT NOT NULL,      -- JSON array: [456, 789]
    archived_image_ids TEXT NOT NULL,  -- JSON array: [457, 458, 460]
    action VARCHAR(50) NOT NULL,       -- 'archive', 'delete', 'keep_all'
    decided_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    archive_session_id VARCHAR(50),    -- Links to manifest session

    FOREIGN KEY (cluster_id) REFERENCES duplicate_clusters(id),
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id)
);

CREATE INDEX idx_cluster_decisions_cluster ON cluster_decisions(cluster_id);
CREATE INDEX idx_cluster_decisions_scan ON cluster_decisions(scan_pass_id);
```

### Update `image_files` Table

Add status field to track archived images:

```sql
ALTER TABLE image_files ADD COLUMN archive_status VARCHAR(20) DEFAULT 'active';
-- Values: 'active', 'archived', 'deleted', 'restored'

ALTER TABLE image_files ADD COLUMN archived_at TIMESTAMP NULL;
ALTER TABLE image_files ADD COLUMN archive_session_id VARCHAR(50) NULL;
```

## Implementation Roadmap

### Part A: Fix & Polish (1-2 hours) ✅ START HERE
1. ✅ Fix thumbnail display bug (ThumbnailBase64 field)
2. Add quality ranking function to cluster formation
3. Mark recommended image in GetClusterDetails()
4. Update cluster modal to show quality indicators
5. Highlight recommended image with badge

### Part B: Core Workflow (2-3 hours)
1. Create `pkg/archive/` package
2. Implement ArchiveManager and Manifest
3. Add HandleClusterDecision() backend method
4. Create cluster_decisions table migration
5. Build decision UI in cluster modal
6. Implement preview mode
7. Wire up decision flow (backend → frontend)

### Part C: Safety & UX (1-2 hours)
1. Add dry-run preview functionality
2. Implement undo mechanism
3. Build batch review workflow component
4. Create settings panel for duplicate management
5. Add confirmation dialogs for large batches

### Part D: Advanced Features (Optional)
1. Build restore interface
2. Implement archive browser
3. Add auto-resolve with recommendations
4. Export cleanup report (CSV, PDF)
5. Verify archive integrity check

## Testing Strategy

### Unit Tests
- Archive manager: copy, verify, restore operations
- Manifest: save, load, integrity
- Quality ranking: ensure correct image selection

### Integration Tests
1. **Small Batch Test (5-10 clusters)**
   - Archive duplicates
   - Verify files moved correctly
   - Check manifest accuracy
   - Restore one image
   - Verify roundtrip successful

2. **Re-Scan Test**
   - Archive duplicates to `.duplicates/`
   - Re-scan original directory
   - Verify archived folder is ignored
   - Verify no false positives

3. **Manifest Integrity**
   - Archive batch
   - Restart app
   - Load manifest
   - Verify all data preserved

4. **Edge Cases**
   - Insufficient disk space
   - File locked by another process
   - Corrupted manifest file
   - Missing archive files
   - Permission denied

## Success Metrics

### Before Implementation
- ❌ 4041 duplicate pairs overwhelming
- ❌ No way to safely remove duplicates
- ❌ Manual quality comparison required
- ❌ No undo mechanism

### After Implementation
- ✅ ~150 manageable clusters
- ✅ One-click duplicate archival with preview
- ✅ Auto-recommends highest quality image
- ✅ Fully reversible with manifest tracking
- ✅ Clean library ready for photo app import
- ✅ Audit trail of all operations

## Future Enhancements

### Post-MVP Features
1. **Cloud Integration**
   - Sync manifest to cloud storage
   - Restore from cloud backup

2. **Smart Categories**
   - "Vacation Photos" cluster labeling
   - Face detection for person-based grouping

3. **Compression Options**
   - Compress archived images (save space)
   - Lossless format conversion

4. **Advanced Filters**
   - "Show only clusters with >5 images"
   - "Show only low-confidence clusters"
   - "Show clusters with significant quality differences"

## Security & Privacy Considerations

1. **Local-Only Processing** - No images uploaded to cloud
2. **Manifest Encryption** - Optional password-protect manifest
3. **No Analytics** - No tracking of user decisions
4. **Secure Deletion** - Optional DoD 5220.22-M wipe for deleted files

## Conclusion

This strategy provides a **safe, efficient, and user-friendly** way to clean up photo libraries with thousands of duplicates. By combining:
- Smart clustering (reduce 4000+ pairs to ~150 groups)
- Quality-based recommendations (auto-select best image)
- Reversible archival (manifest-tracked moves)
- Transparent previews (see before you act)

...we give users confidence to process their photo library without fear of losing precious memories.

The implementation prioritizes **safety above all else**, honoring the user's requirement: "I need it to be careful and help ME be careful to not lose something really important."
