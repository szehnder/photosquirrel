# Plan 004: Export Deduplication System

## Objective
Enhance the existing export functionality to prevent creating duplicates when exporting flagged images to a target folder. This ensures the target folder stays "clean" and deduplicated.

## Context
Currently, `ExportService.ExportFlaggedImages()` copies flagged images to a destination without checking for duplicates. We need to:
1. Check if image already exists in target folder (by hash)
2. Optionally verify against baseline folder
3. Skip or warn user before creating duplicates
4. Maintain export history for tracking

## User Scenarios

### Scenario 1: Export to Baseline Folder
```
User flags 50 images for export
Target folder: /Users/me/Photos (baseline folder)
Expected: Only export images not already in baseline
Result: "Exported 12 new images, skipped 38 duplicates"
```

### Scenario 2: Export to New Folder
```
User exports to external drive
Target folder: /Volumes/Backup
No baseline configured for this folder
Expected: Check for duplicates within target folder
Result: "Exported 50 images (5 updated existing files)"
```

### Scenario 3: Re-export Protection
```
User previously exported 20 images to folder
Flags same 20 images again
Expected: Detect previous export, offer to skip or overwrite
Result: "All 20 images already exported. Skip or overwrite?"
```

## Implementation Steps

### 1. Export History Tracking

**Add table: `export_history`**
```sql
CREATE TABLE export_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    image_file_id INTEGER NOT NULL,
    export_path TEXT NOT NULL,
    image_hash TEXT,
    file_size INTEGER,
    exported_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    export_session_id INTEGER,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE
);

CREATE INDEX idx_export_history_image ON export_history(image_file_id);
CREATE INDEX idx_export_history_path ON export_history(export_path);
CREATE INDEX idx_export_history_hash ON export_history(image_hash);
CREATE INDEX idx_export_history_session ON export_history(export_session_id);
```

**Add table: `export_sessions`**
```sql
CREATE TABLE export_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    target_folder TEXT NOT NULL,
    total_images INTEGER DEFAULT 0,
    exported_count INTEGER DEFAULT 0,
    skipped_count INTEGER DEFAULT 0,
    updated_count INTEGER DEFAULT 0,
    status TEXT DEFAULT 'pending', -- pending, exporting, completed, cancelled
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);
```

### 2. Models

**File: `pkg/models/export-history.go`** (new file)
```go
package models

import "time"

type ExportHistory struct {
    ID              int64     `json:"id" gorm:"primaryKey;autoIncrement"`
    ImageFileID     int64     `json:"image_file_id" gorm:"not null;index"`
    ExportPath      string    `json:"export_path" gorm:"not null;index"`
    ImageHash       string    `json:"image_hash" gorm:"index"`
    FileSize        int64     `json:"file_size"`
    ExportedAt      time.Time `json:"exported_at" gorm:"autoCreateTime"`
    ExportSessionID *int64    `json:"export_session_id" gorm:"index"`

    // Relations
    ImageFile *ImageFile `json:"image_file,omitempty" gorm:"foreignKey:ImageFileID"`
}

func (ExportHistory) TableName() string {
    return "export_history"
}

type ExportSession struct {
    ID            int64      `json:"id" gorm:"primaryKey;autoIncrement"`
    TargetFolder  string     `json:"target_folder" gorm:"not null"`
    TotalImages   int        `json:"total_images" gorm:"default:0"`
    ExportedCount int        `json:"exported_count" gorm:"default:0"`
    SkippedCount  int        `json:"skipped_count" gorm:"default:0"`
    UpdatedCount  int        `json:"updated_count" gorm:"default:0"`
    Status        string     `json:"status" gorm:"default:'pending';index"`
    CreatedAt     time.Time  `json:"created_at" gorm:"autoCreateTime"`
    CompletedAt   *time.Time `json:"completed_at"`
}

func (ExportSession) TableName() string {
    return "export_sessions"
}
```

### 3. DAO Interfaces

**Update: `pkg/interfaces/dao.go`**
```go
type ExportHistoryDAO interface {
    Create(ctx context.Context, history *models.ExportHistory) error
    CreateBatch(ctx context.Context, histories []*models.ExportHistory) error
    GetByImageID(ctx context.Context, imageID int64) ([]*models.ExportHistory, error)
    GetByExportPath(ctx context.Context, exportPath string) ([]*models.ExportHistory, error)
    FindByHash(ctx context.Context, hash string, targetFolder string) (*models.ExportHistory, error)
    Delete(ctx context.Context, id int64) error
}

type ExportSessionDAO interface {
    Create(ctx context.Context, session *models.ExportSession) error
    GetByID(ctx context.Context, id int64) (*models.ExportSession, error)
    Update(ctx context.Context, session *models.ExportSession) error
    List(ctx context.Context, limit int) ([]*models.ExportSession, error)
}

// Add to ImageFileDAO
type ImageFileDAO interface {
    // ... existing methods ...

    // GetByHashInFolder finds images with matching hash in a folder
    GetByHashInFolder(ctx context.Context, hash string, folderPath string) ([]*models.ImageFile, error)
}
```

### 4. Enhanced Export Service

**Update: `pkg/services/export_service.go`**
```go
package services

import (
    "context"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "strings"

    "photosquirrel/pkg/dao"
    "photosquirrel/pkg/models"
)

type ExportService struct {
    exportHistoryDAO  dao.ExportHistoryDAO
    exportSessionDAO  dao.ExportSessionDAO
    imageFileDAO      dao.ImageFileDAO
    baselineScanDAO   dao.BaselineScanDAO
}

type ExportOptions struct {
    TargetFolder         string
    PreserveStructure    bool
    IncludeMetadataJSON  bool
    CheckDuplicates      bool   // New: enable duplicate checking
    DuplicateAction      string // skip, overwrite, rename
    CheckBaseline        bool   // New: check against baseline folder
}

type ExportResult struct {
    SessionID      int64            `json:"session_id"`
    ExportedCount  int              `json:"exported_count"`
    SkippedCount   int              `json:"skipped_count"`
    UpdatedCount   int              `json:"updated_count"`
    Errors         []string         `json:"errors"`
    SkippedImages  []*SkippedImage  `json:"skipped_images"`
}

type SkippedImage struct {
    ImageID        int64   `json:"image_id"`
    Filename       string  `json:"filename"`
    Reason         string  `json:"reason"` // duplicate_in_target, duplicate_in_baseline, already_exported
    ExistingPath   string  `json:"existing_path"`
}

func (s *ExportService) ExportFlaggedImages(ctx context.Context, flaggedImages []*models.FlaggedImage, opts ExportOptions) (*ExportResult, error) {
    // Create export session
    session := &models.ExportSession{
        TargetFolder: opts.TargetFolder,
        TotalImages:  len(flaggedImages),
        Status:       "pending",
    }

    if err := s.exportSessionDAO.Create(ctx, session); err != nil {
        return nil, err
    }

    result := &ExportResult{
        SessionID:     session.ID,
        Errors:        make([]string, 0),
        SkippedImages: make([]*SkippedImage, 0),
    }

    // Get baseline if checking is enabled
    var baselineFolder string
    if opts.CheckBaseline {
        baseline, err := s.baselineScanDAO.GetEnabled(ctx)
        if err == nil && baseline != nil {
            baselineFolder = baseline.FolderPath
        }
    }

    // Update session status
    session.Status = "exporting"
    s.exportSessionDAO.Update(ctx, session)

    // Process each flagged image
    for _, flagged := range flaggedImages {
        // Load full image file
        imageFile, err := s.imageFileDAO.GetByID(ctx, flagged.ImageFileID)
        if err != nil {
            result.Errors = append(result.Errors, fmt.Sprintf("Failed to load image %d: %v", flagged.ImageFileID, err))
            continue
        }

        // Check for duplicates if enabled
        if opts.CheckDuplicates {
            skip, reason := s.checkForDuplicate(ctx, imageFile, opts.TargetFolder, baselineFolder)
            if skip {
                result.SkippedImages = append(result.SkippedImages, &SkippedImage{
                    ImageID:  imageFile.ID,
                    Filename: imageFile.Filename,
                    Reason:   reason.Reason,
                    ExistingPath: reason.ExistingPath,
                })
                result.SkippedCount++
                continue
            }
        }

        // Determine export path
        exportPath := s.determineExportPath(imageFile, opts.TargetFolder, opts.PreserveStructure)

        // Check if file exists at export path
        fileExists := false
        if _, err := os.Stat(exportPath); err == nil {
            fileExists = true

            switch opts.DuplicateAction {
            case "skip":
                result.SkippedImages = append(result.SkippedImages, &SkippedImage{
                    ImageID:      imageFile.ID,
                    Filename:     imageFile.Filename,
                    Reason:       "file_exists_at_target",
                    ExistingPath: exportPath,
                })
                result.SkippedCount++
                continue

            case "rename":
                exportPath = s.getUniqueExportPath(exportPath)

            case "overwrite":
                // Continue with export
            }
        }

        // Export the file
        if err := s.exportFile(imageFile, exportPath, opts.IncludeMetadataJSON); err != nil {
            result.Errors = append(result.Errors, fmt.Sprintf("Failed to export %s: %v", imageFile.Filename, err))
            continue
        }

        // Record export history
        history := &models.ExportHistory{
            ImageFileID:     imageFile.ID,
            ExportPath:      exportPath,
            ImageHash:       imageFile.ImageHash,
            FileSize:        imageFile.FileSize,
            ExportSessionID: &session.ID,
        }

        if err := s.exportHistoryDAO.Create(ctx, history); err != nil {
            // Log but don't fail export
            result.Errors = append(result.Errors, fmt.Sprintf("Failed to record export history: %v", err))
        }

        if fileExists {
            result.UpdatedCount++
        } else {
            result.ExportedCount++
        }
    }

    // Update session
    session.Status = "completed"
    session.ExportedCount = result.ExportedCount
    session.SkippedCount = result.SkippedCount
    session.UpdatedCount = result.UpdatedCount
    now := time.Now()
    session.CompletedAt = &now
    s.exportSessionDAO.Update(ctx, session)

    return result, nil
}

type DuplicateCheckResult struct {
    IsDuplicate  bool
    Reason       string
    ExistingPath string
}

func (s *ExportService) checkForDuplicate(ctx context.Context, imageFile *models.ImageFile, targetFolder, baselineFolder string) (bool, *DuplicateCheckResult) {
    // Check 1: Already exported to this target?
    existing, err := s.exportHistoryDAO.FindByHash(ctx, imageFile.ImageHash, targetFolder)
    if err == nil && existing != nil {
        // Verify file still exists
        if _, err := os.Stat(existing.ExportPath); err == nil {
            return true, &DuplicateCheckResult{
                IsDuplicate:  true,
                Reason:       "already_exported",
                ExistingPath: existing.ExportPath,
            }
        }
    }

    // Check 2: Exists in target folder by hash?
    if imageFile.ImageHash != "" {
        matches, err := s.imageFileDAO.GetByHashInFolder(ctx, imageFile.ImageHash, targetFolder)
        if err == nil && len(matches) > 0 {
            return true, &DuplicateCheckResult{
                IsDuplicate:  true,
                Reason:       "duplicate_in_target",
                ExistingPath: matches[0].FilePath,
            }
        }
    }

    // Check 3: Exists in baseline folder?
    if baselineFolder != "" && imageFile.ImageHash != "" {
        matches, err := s.imageFileDAO.GetByHashInFolder(ctx, imageFile.ImageHash, baselineFolder)
        if err == nil && len(matches) > 0 {
            // Only skip if target is NOT the baseline folder
            if !strings.HasPrefix(targetFolder, baselineFolder) {
                return true, &DuplicateCheckResult{
                    IsDuplicate:  true,
                    Reason:       "duplicate_in_baseline",
                    ExistingPath: matches[0].FilePath,
                }
            }
        }
    }

    return false, nil
}

func (s *ExportService) determineExportPath(imageFile *models.ImageFile, targetFolder string, preserveStructure bool) string {
    if preserveStructure && imageFile.FilePath != "" {
        // Preserve directory structure relative to scan root
        // This requires storing scan root in ScanPass or ImageFile
        // For now, just use flat structure
    }

    // Flat structure with date organization
    var dateFolder string
    if imageFile.DateTaken != nil {
        dateFolder = imageFile.DateTaken.Format("2006/01-January")
    } else {
        dateFolder = imageFile.CreatedAt.Format("2006/01-January")
    }

    destDir := filepath.Join(targetFolder, dateFolder)
    return filepath.Join(destDir, imageFile.Filename)
}

func (s *ExportService) getUniqueExportPath(basePath string) string {
    if _, err := os.Stat(basePath); os.IsNotExist(err) {
        return basePath
    }

    dir := filepath.Dir(basePath)
    ext := filepath.Ext(basePath)
    name := strings.TrimSuffix(filepath.Base(basePath), ext)

    for i := 1; ; i++ {
        newPath := filepath.Join(dir, fmt.Sprintf("%s_%d%s", name, i, ext))
        if _, err := os.Stat(newPath); os.IsNotExist(err) {
            return newPath
        }
    }
}

func (s *ExportService) exportFile(imageFile *models.ImageFile, exportPath string, includeMetadata bool) error {
    // Create directory
    if err := os.MkdirAll(filepath.Dir(exportPath), 0755); err != nil {
        return fmt.Errorf("failed to create directory: %w", err)
    }

    // Copy file
    if err := copyFile(imageFile.FilePath, exportPath); err != nil {
        return fmt.Errorf("failed to copy file: %w", err)
    }

    // Export metadata JSON if requested
    if includeMetadata {
        metadataPath := exportPath + ".metadata.json"
        if err := s.exportMetadata(imageFile, metadataPath); err != nil {
            // Don't fail export, just log
            log.Printf("Failed to export metadata for %s: %v", exportPath, err)
        }
    }

    return nil
}

func (s *ExportService) exportMetadata(imageFile *models.ImageFile, metadataPath string) error {
    // Create metadata JSON with notes, tags, classification, etc.
    metadata := map[string]interface{}{
        "filename":       imageFile.Filename,
        "file_size":      imageFile.FileSize,
        "width":          imageFile.Width,
        "height":         imageFile.Height,
        "classification": imageFile.Classification,
        "date_taken":     imageFile.DateTaken,
        "exif_data":      imageFile.EXIFData,
        "hash":           imageFile.ImageHash,
    }

    data, err := json.MarshalIndent(metadata, "", "  ")
    if err != nil {
        return err
    }

    return os.WriteFile(metadataPath, data, 0644)
}

// CheckExportDuplicates previews duplicates before export
func (s *ExportService) CheckExportDuplicates(ctx context.Context, imageIDs []int64, targetFolder string) ([]*SkippedImage, error) {
    skipped := make([]*SkippedImage, 0)

    // Get baseline if exists
    var baselineFolder string
    baseline, err := s.baselineScanDAO.GetEnabled(ctx)
    if err == nil && baseline != nil {
        baselineFolder = baseline.FolderPath
    }

    for _, imageID := range imageIDs {
        imageFile, err := s.imageFileDAO.GetByID(ctx, imageID)
        if err != nil {
            continue
        }

        isDupe, result := s.checkForDuplicate(ctx, imageFile, targetFolder, baselineFolder)
        if isDupe {
            skipped = append(skipped, &SkippedImage{
                ImageID:      imageFile.ID,
                Filename:     imageFile.Filename,
                Reason:       result.Reason,
                ExistingPath: result.ExistingPath,
            })
        }
    }

    return skipped, nil
}

func copyFile(src, dst string) error {
    sourceFile, err := os.Open(src)
    if err != nil {
        return err
    }
    defer sourceFile.Close()

    destFile, err := os.Create(dst)
    if err != nil {
        return err
    }
    defer destFile.Close()

    if _, err := io.Copy(destFile, sourceFile); err != nil {
        return err
    }

    // Preserve timestamps
    srcInfo, err := os.Stat(src)
    if err == nil {
        os.Chtimes(dst, srcInfo.ModTime(), srcInfo.ModTime())
    }

    return destFile.Sync()
}
```

### 5. App API Methods

**Update: `pkg/app/app.go`**
```go
// Enhanced export method
func (a *App) ExportFlaggedImagesWithOptions(opts services.ExportOptions) (*services.ExportResult, error) {
    // Get flagged images
    flaggedImages, err := a.flaggedImageDAO.GetAll(context.Background())
    if err != nil {
        return nil, err
    }

    return a.exportService.ExportFlaggedImages(context.Background(), flaggedImages, opts)
}

// Preview duplicates before export
func (a *App) CheckExportDuplicates(imageIDs []int64, targetFolder string) ([]*services.SkippedImage, error) {
    return a.exportService.CheckExportDuplicates(context.Background(), imageIDs, targetFolder)
}

// Get export history for an image
func (a *App) GetImageExportHistory(imageID int64) ([]*models.ExportHistory, error) {
    return a.exportHistoryDAO.GetByImageID(context.Background(), imageID)
}
```

### 6. Frontend Integration

**Update: `frontend/src/components/FlaggedImagesModal.svelte`**
```svelte
<script lang="ts">
    import { CheckExportDuplicates, ExportFlaggedImagesWithOptions } from '../wailsjs/go/app/App';

    let targetFolder = '';
    let checkDuplicates = true;
    let checkBaseline = true;
    let duplicateAction = 'skip'; // skip, overwrite, rename
    let previewDuplicates: any[] = [];
    let showPreview = false;

    async function handleExport() {
        if (checkDuplicates) {
            // Preview duplicates first
            const imageIDs = flaggedImages.map(img => img.id);
            previewDuplicates = await CheckExportDuplicates(imageIDs, targetFolder);

            if (previewDuplicates.length > 0) {
                showPreview = true;
                return;
            }
        }

        await executeExport();
    }

    async function executeExport() {
        const opts = {
            target_folder: targetFolder,
            preserve_structure: false,
            include_metadata_json: true,
            check_duplicates: checkDuplicates,
            duplicate_action: duplicateAction,
            check_baseline: checkBaseline,
        };

        const result = await ExportFlaggedImagesWithOptions(opts);
        alert(`Exported: ${result.exported_count}, Skipped: ${result.skipped_count}`);
    }
</script>

<div class="export-options">
    <input type="text" bind:value={targetFolder} placeholder="Target folder" />

    <label>
        <input type="checkbox" bind:checked={checkDuplicates} />
        Check for duplicates
    </label>

    <label>
        <input type="checkbox" bind:checked={checkBaseline} />
        Check against baseline folder
    </label>

    {#if checkDuplicates}
        <select bind:value={duplicateAction}>
            <option value="skip">Skip duplicates</option>
            <option value="overwrite">Overwrite existing</option>
            <option value="rename">Rename new files</option>
        </select>
    {/if}

    <button on:click={handleExport}>Export</button>
</div>

{#if showPreview}
    <div class="duplicate-preview">
        <h3>Duplicate Warning</h3>
        <p>{previewDuplicates.length} images are duplicates:</p>
        <ul>
            {#each previewDuplicates as dupe}
                <li>{dupe.filename} - {dupe.reason}</li>
            {/each}
        </ul>
        <button on:click={() => showPreview = false}>Cancel</button>
        <button on:click={executeExport}>Export Anyway</button>
    </div>
{/if}
```

## Files to Create/Modify

### New Files
- `migrations/YYYYMMDDHHMMSS_add_export_tracking_tables.sql`
- `pkg/models/export-history.go`
- `pkg/dao/sqlite/export_history_dao.go`
- `pkg/dao/sqlite/export_session_dao.go`

### Modified Files
- `pkg/services/export_service.go` (major enhancement)
- `pkg/interfaces/dao.go` (add export DAOs)
- `pkg/dao/sqlite/image_file_dao.go` (add GetByHashInFolder)
- `pkg/app/app.go` (add new export methods)
- `frontend/src/components/FlaggedImagesModal.svelte` (add duplicate checking UI)

## Testing Checklist

- [ ] Export history recorded for each export
- [ ] Duplicate detection by hash works
- [ ] Already-exported detection works
- [ ] Baseline folder checking works
- [ ] Skip action prevents export
- [ ] Overwrite action replaces file
- [ ] Rename action creates unique filename
- [ ] Export preview shows accurate duplicate count
- [ ] Export result returns correct counts
- [ ] Metadata JSON files created when enabled
- [ ] File timestamps preserved
- [ ] Export session tracking works
- [ ] UI shows duplicate warnings
- [ ] Can export even with duplicates if user confirms

## Completion Criteria

1. Export deduplication working for all scenarios
2. Export history tracking functional
3. UI provides clear duplicate warnings
4. User has full control over duplicate handling
5. No accidental duplicate creation
6. All tests passing
7. Performance acceptable for large exports

## Notes

- Default behavior: Skip duplicates for safety
- User can override with explicit confirmation
- Export history helps track what's been exported where
- Future: Add "export diff" to show what would be exported
- Future: Support for updating existing exports (sync mode)
