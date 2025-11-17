# Plan 003: Import Workflow with Deduplication

## Objective
Implement a user-friendly import workflow that allows users to:
1. Review images from inserted external storage
2. Automatically detect duplicates against baseline folder
3. Selectively choose which images to import
4. Copy selected images to target folder with duplicate prevention

## Context
Building on Plans 001 (baseline database) and 002 (storage detection), this plan implements the actual import business logic and UI workflow.

## User Flow

```
External storage detected
  ↓
[Notification: "SD Card with 245 photos detected. Import?"]
  ↓
User clicks "Review Import"
  ↓
[Scan external storage - show progress]
  ↓
[Compare against baseline - show progress]
  ↓
[Import Review UI]
- Summary: 245 total, 78 duplicates, 167 unique
- Grid view with 3 categories:
  * Unique (safe to import)
  * Possible duplicates (user decision)
  * Exact duplicates (auto-skip)
  ↓
User reviews and selects images
  ↓
[Confirm import to target folder]
  ↓
[Copy files with progress]
  ↓
[Complete: Show results]
```

## Implementation Steps

### 1. Import Service

**File: `pkg/services/import_service.go`** (new file)
```go
package services

import (
    "context"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    "photosquirrel/pkg/dao"
    "photosquirrel/pkg/finder"
    "photosquirrel/pkg/models"
    "photosquirrel/pkg/compare"
)

type ImportService struct {
    importSessionDAO  dao.ImportSessionDAO
    importDecisionDAO dao.ImportDecisionDAO
    baselineScanDAO   dao.BaselineScanDAO
    imageFileDAO      dao.ImageFileDAO
    scanPassDAO       dao.ScanPassDAO
    finderService     *finder.Finder
    compareService    *compare.CompareService
}

type ImportProgress struct {
    SessionID       int64     `json:"session_id"`
    Stage           string    `json:"stage"` // scanning, hashing, comparing, ready, importing
    TotalImages     int       `json:"total_images"`
    ProcessedImages int       `json:"processed_images"`
    DuplicateCount  int       `json:"duplicate_count"`
    UniqueCount     int       `json:"unique_count"`
    Message         string    `json:"message"`
}

type ImportResult struct {
    SessionID      int64    `json:"session_id"`
    ImportedCount  int      `json:"imported_count"`
    SkippedCount   int      `json:"skipped_count"`
    Errors         []string `json:"errors"`
}

// StartImportSession begins the import process for an external device
func (s *ImportService) StartImportSession(ctx context.Context, sourcePath string) (*models.ImportSession, error) {
    // Get active baseline
    baseline, err := s.baselineScanDAO.GetEnabled(ctx)
    if err != nil {
        return nil, fmt.Errorf("no baseline folder configured: %w", err)
    }

    // Create import session
    session := &models.ImportSession{
        SourcePath:     sourcePath,
        BaselineScanID: &baseline.ID,
        Status:         "scanning",
    }

    if err := s.importSessionDAO.Create(ctx, session); err != nil {
        return nil, fmt.Errorf("failed to create import session: %w", err)
    }

    // Start async processing
    go s.processImportSession(context.Background(), session.ID)

    return session, nil
}

func (s *ImportService) processImportSession(ctx context.Context, sessionID int64) {
    session, err := s.importSessionDAO.GetByID(ctx, sessionID)
    if err != nil {
        return
    }

    // Stage 1: Scan source directory
    scanPass, err := s.scanSourceDirectory(ctx, session)
    if err != nil {
        s.updateSessionStatus(ctx, sessionID, "error", err.Error())
        return
    }

    session.ScanPassID = &scanPass.ID
    session.TotalImages = scanPass.TotalImages
    session.Status = "hashing"
    s.importSessionDAO.Update(ctx, session)

    // Stage 2: Wait for hash/EXIF processing to complete
    if err := s.waitForProcessing(ctx, scanPass.ID); err != nil {
        s.updateSessionStatus(ctx, sessionID, "error", err.Error())
        return
    }

    // Stage 3: Compare against baseline
    session.Status = "comparing"
    s.importSessionDAO.Update(ctx, session)

    if err := s.compareWithBaseline(ctx, session); err != nil {
        s.updateSessionStatus(ctx, sessionID, "error", err.Error())
        return
    }

    // Stage 4: Ready for user review
    session.Status = "ready"
    s.importSessionDAO.Update(ctx, session)
}

func (s *ImportService) scanSourceDirectory(ctx context.Context, session *models.ImportSession) (*models.ScanPass, error) {
    // Create scan pass for import
    scanPass := &models.ScanPass{
        FolderPath: session.SourcePath,
        Status:     "running",
        ScanType:   "import",
    }

    if err := s.scanPassDAO.Create(ctx, scanPass); err != nil {
        return nil, err
    }

    // Run finder to discover and process images
    // Uses existing finder infrastructure with queued processing
    if err := s.finderService.RunWithQueuedProcessingForScan(scanPass.ID, session.SourcePath); err != nil {
        return nil, err
    }

    return scanPass, nil
}

func (s *ImportService) waitForProcessing(ctx context.Context, scanPassID int64) error {
    // Poll until all hash and EXIF tasks complete
    // Check queue metrics or database status
    ticker := time.NewTicker(2 * time.Second)
    defer ticker.Stop()

    timeout := time.After(30 * time.Minute)

    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-timeout:
            return fmt.Errorf("processing timeout")
        case <-ticker.C:
            scanPass, err := s.scanPassDAO.GetByID(ctx, scanPassID)
            if err != nil {
                return err
            }

            if scanPass.Status == "completed" || scanPass.Status == "hashed" {
                return nil
            }
        }
    }
}

func (s *ImportService) compareWithBaseline(ctx context.Context, session *models.ImportSession) error {
    // Get baseline images
    baselineImages, err := s.imageFileDAO.GetByScanPassID(ctx, *session.BaselineScanID)
    if err != nil {
        return err
    }

    // Get import images
    importImages, err := s.imageFileDAO.GetByScanPassID(ctx, *session.ScanPassID)
    if err != nil {
        return err
    }

    // Build hash map for baseline
    baselineHashes := make(map[string]*models.ImageFile)
    for _, img := range baselineImages {
        if img.ImageHash != "" {
            baselineHashes[img.ImageHash] = img
        }
    }

    // Compare each import image against baseline
    decisions := make([]*models.ImportDecision, 0, len(importImages))
    duplicateCount := 0
    uniqueCount := 0

    for _, importImg := range importImages {
        decision := &models.ImportDecision{
            ImportSessionID: session.ID,
            ImageFileID:     importImg.ID,
            Decision:        "pending",
        }

        // Check for exact hash match
        if baselineImg, exists := baselineHashes[importImg.ImageHash]; exists {
            decision.MatchedBaselineImageID = &baselineImg.ID
            decision.Confidence = 100.0
            decision.Decision = "skip" // Auto-skip exact duplicates
            duplicateCount++
        } else {
            // Check for near-duplicates using hamming distance
            bestMatch, confidence := s.findBestMatch(importImg, baselineImages)
            if confidence > 85.0 {
                decision.MatchedBaselineImageID = &bestMatch.ID
                decision.Confidence = confidence
                // Leave as "pending" for user review
                duplicateCount++
            } else {
                // Unique image
                decision.Decision = "import"
                uniqueCount++
            }
        }

        decisions = append(decisions, decision)
    }

    // Batch create decisions
    if err := s.importDecisionDAO.CreateBatch(ctx, decisions); err != nil {
        return err
    }

    // Update session stats
    session.DuplicateCount = duplicateCount
    session.UniqueCount = uniqueCount
    return s.importSessionDAO.Update(ctx, session)
}

func (s *ImportService) findBestMatch(target *models.ImageFile, candidates []*models.ImageFile) (*models.ImageFile, float64) {
    // Use existing hamming distance logic from compare package
    // Returns best match and confidence score
    var bestMatch *models.ImageFile
    var bestConfidence float64 = 0.0

    targetHash := target.ImageHash
    if targetHash == "" {
        return nil, 0.0
    }

    for _, candidate := range candidates {
        if candidate.ImageHash == "" {
            continue
        }

        distance := hammingDistance(targetHash, candidate.ImageHash)
        confidence := s.calculateConfidence(distance, target, candidate)

        if confidence > bestConfidence {
            bestConfidence = confidence
            bestMatch = candidate
        }
    }

    return bestMatch, bestConfidence
}

func (s *ImportService) calculateConfidence(distance int, img1, img2 *models.ImageFile) float64 {
    // Use compare package's confidence calculation
    // Factors: hash distance, file size, dimensions, EXIF date
    baseConfidence := (64.0 - float64(distance)) / 64.0 * 100.0

    // Adjust based on file size similarity
    if img1.FileSize > 0 && img2.FileSize > 0 {
        sizeDiff := float64(abs(img1.FileSize-img2.FileSize)) / float64(max(img1.FileSize, img2.FileSize))
        if sizeDiff < 0.1 {
            baseConfidence += 5.0
        }
    }

    // Adjust based on dimensions
    if img1.Width == img2.Width && img1.Height == img2.Height {
        baseConfidence += 5.0
    }

    return min(baseConfidence, 100.0)
}

// GetImportSession retrieves session with decisions
func (s *ImportService) GetImportSession(ctx context.Context, sessionID int64) (*models.ImportSession, []*models.ImportDecision, error) {
    session, err := s.importSessionDAO.GetByID(ctx, sessionID)
    if err != nil {
        return nil, nil, err
    }

    decisions, err := s.importDecisionDAO.GetBySessionID(ctx, sessionID)
    if err != nil {
        return nil, nil, err
    }

    return session, decisions, nil
}

// UpdateImportDecision allows user to change decision
func (s *ImportService) UpdateImportDecision(ctx context.Context, decisionID int64, newDecision string, notes string) error {
    decision, err := s.importDecisionDAO.GetByID(ctx, decisionID)
    if err != nil {
        return err
    }

    decision.Decision = newDecision
    decision.Notes = notes

    return s.importDecisionDAO.Update(ctx, decision)
}

// ExecuteImport copies selected images to target folder
func (s *ImportService) ExecuteImport(ctx context.Context, sessionID int64, targetFolder string) (*ImportResult, error) {
    session, decisions, err := s.GetImportSession(ctx, sessionID)
    if err != nil {
        return nil, err
    }

    if session.Status != "ready" {
        return nil, fmt.Errorf("session not ready for import (status: %s)", session.Status)
    }

    session.Status = "importing"
    s.importSessionDAO.Update(ctx, session)

    result := &ImportResult{
        SessionID: sessionID,
        Errors:    make([]string, 0),
    }

    // Get images to import
    for _, decision := range decisions {
        if decision.Decision != "import" {
            result.SkippedCount++
            continue
        }

        // Load image file
        imageFile, err := s.imageFileDAO.GetByID(ctx, decision.ImageFileID)
        if err != nil {
            result.Errors = append(result.Errors, fmt.Sprintf("Failed to load image %d: %v", decision.ImageFileID, err))
            continue
        }

        // Copy file to target
        if err := s.copyImageToTarget(imageFile, targetFolder); err != nil {
            result.Errors = append(result.Errors, fmt.Sprintf("Failed to copy %s: %v", imageFile.Filename, err))
            continue
        }

        result.ImportedCount++
    }

    // Update session
    session.Status = "completed"
    session.ImportedCount = result.ImportedCount
    s.importSessionDAO.Update(ctx, session)

    return result, nil
}

func (s *ImportService) copyImageToTarget(imageFile *models.ImageFile, targetFolder string) error {
    // Preserve directory structure or flatten based on config
    // For now: flatten with date-based organization

    // Extract date from EXIF or file mod time
    var datePath string
    if imageFile.DateTaken != nil {
        datePath = imageFile.DateTaken.Format("2006/01-January")
    } else {
        datePath = imageFile.CreatedAt.Format("2006/01-January")
    }

    destDir := filepath.Join(targetFolder, datePath)
    if err := os.MkdirAll(destDir, 0755); err != nil {
        return err
    }

    // Handle filename conflicts
    destPath := filepath.Join(destDir, imageFile.Filename)
    destPath = getUniqueFilename(destPath)

    // Copy file
    return copyFile(imageFile.FilePath, destPath)
}

func getUniqueFilename(path string) string {
    if _, err := os.Stat(path); os.IsNotExist(err) {
        return path
    }

    dir := filepath.Dir(path)
    ext := filepath.Ext(path)
    base := filepath.Base(path[:len(path)-len(ext)])

    for i := 1; ; i++ {
        newPath := filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
        if _, err := os.Stat(newPath); os.IsNotExist(err) {
            return newPath
        }
    }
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

    return nil
}

func (s *ImportService) updateSessionStatus(ctx context.Context, sessionID int64, status, message string) {
    session, err := s.importSessionDAO.GetByID(ctx, sessionID)
    if err != nil {
        return
    }

    session.Status = status
    s.importSessionDAO.Update(ctx, session)
}

// Helper functions
func abs(n int64) int64 {
    if n < 0 {
        return -n
    }
    return n
}

func max(a, b int64) int64 {
    if a > b {
        return a
    }
    return b
}

func min(a, b float64) float64 {
    if a < b {
        return a
    }
    return b
}

func hammingDistance(hash1, hash2 string) int {
    // Convert hash strings to binary and count differing bits
    // Implementation depends on hash format
    // Placeholder for now
    return 0
}
```

### 2. App API Methods

**Update: `pkg/app/app.go`**
```go
// Add import service field
importService *services.ImportService

// Wails methods

func (a *App) StartImportFromDevice(devicePath string) (*models.ImportSession, error) {
    return a.importService.StartImportSession(context.Background(), devicePath)
}

func (a *App) GetImportSession(sessionID int64) (*models.ImportSession, error) {
    session, _, err := a.importService.GetImportSession(context.Background(), sessionID)
    return session, err
}

func (a *App) GetImportDecisions(sessionID int64) ([]*models.ImportDecision, error) {
    _, decisions, err := a.importService.GetImportSession(context.Background(), sessionID)
    return decisions, err
}

func (a *App) UpdateImportDecision(decisionID int64, decision string, notes string) error {
    return a.importService.UpdateImportDecision(context.Background(), decisionID, decision, notes)
}

func (a *App) ExecuteImport(sessionID int64, targetFolder string) (*services.ImportResult, error) {
    return a.importService.ExecuteImport(context.Background(), sessionID, targetFolder)
}

func (a *App) GetBaselineFolder() (string, error) {
    baseline, err := a.baselineScanDAO.GetEnabled(context.Background())
    if err != nil {
        return "", err
    }
    return baseline.FolderPath, nil
}

func (a *App) SetBaselineFolder(folderPath string) error {
    ctx := context.Background()

    // Scan the folder first
    scanPass := &models.ScanPass{
        FolderPath: folderPath,
        Status:     "running",
        ScanType:   "baseline",
    }

    if err := a.scanPassDAO.Create(ctx, scanPass); err != nil {
        return err
    }

    // Run scan
    if err := a.finderService.RunWithQueuedProcessingForScan(scanPass.ID, folderPath); err != nil {
        return err
    }

    // Mark all images as baseline
    if err := a.imageFileDAO.MarkAsBaseline(ctx, scanPass.ID); err != nil {
        return err
    }

    // Disable existing baselines
    existing, _ := a.baselineScanDAO.GetEnabled(ctx)
    if existing != nil {
        a.baselineScanDAO.SetEnabled(ctx, existing.ID, false)
    }

    // Create new baseline
    baseline := &models.BaselineScan{
        ScanPassID: scanPass.ID,
        FolderPath: folderPath,
        Enabled:    true,
    }

    return a.baselineScanDAO.Create(ctx, baseline)
}
```

### 3. Frontend Components

**File: `frontend/src/components/ImportNotification.svelte`** (new file)
```svelte
<script lang="ts">
    import { EventsOn } from '../../wailsjs/runtime/runtime';
    import { onMount } from 'svelte';

    let deviceName = '';
    let imageCount = 0;
    let devicePath = '';
    let showNotification = false;

    onMount(() => {
        EventsOn('storage:device-inserted', (device: any) => {
            deviceName = device.name;
            imageCount = device.image_count;
            devicePath = device.path;
            showNotification = true;
        });
    });

    function handleReview() {
        window.location.href = `/import?device=${encodeURIComponent(devicePath)}`;
    }

    function handleDismiss() {
        showNotification = false;
    }
</script>

{#if showNotification}
    <div class="notification-toast">
        <div class="notification-content">
            <h3>External Storage Detected</h3>
            <p>{deviceName} with {imageCount} photos</p>
            <div class="notification-actions">
                <button on:click={handleReview} class="btn-primary">
                    Review Import
                </button>
                <button on:click={handleDismiss} class="btn-secondary">
                    Dismiss
                </button>
            </div>
        </div>
    </div>
{/if}

<style>
    .notification-toast {
        position: fixed;
        top: 20px;
        right: 20px;
        background: white;
        border-radius: 8px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        padding: 16px;
        z-index: 1000;
        min-width: 300px;
    }
</style>
```

**File: `frontend/src/routes/import/+page.svelte`** (new file)
```svelte
<script lang="ts">
    import { onMount } from 'svelte';
    import { StartImportFromDevice, GetImportSession, GetImportDecisions } from '../../wailsjs/go/app/App';
    import ImportReviewGrid from '../../components/ImportReviewGrid.svelte';

    let devicePath = '';
    let session: any = null;
    let decisions: any[] = [];
    let loading = true;
    let stage = 'scanning';

    onMount(async () => {
        const params = new URLSearchParams(window.location.search);
        devicePath = params.get('device') || '';

        if (devicePath) {
            await startImport();
        }
    });

    async function startImport() {
        try {
            session = await StartImportFromDevice(devicePath);
            pollSessionStatus();
        } catch (err) {
            console.error('Import start failed:', err);
        }
    }

    async function pollSessionStatus() {
        const interval = setInterval(async () => {
            try {
                session = await GetImportSession(session.id);
                stage = session.status;

                if (session.status === 'ready') {
                    clearInterval(interval);
                    decisions = await GetImportDecisions(session.id);
                    loading = false;
                } else if (session.status === 'error') {
                    clearInterval(interval);
                    loading = false;
                }
            } catch (err) {
                clearInterval(interval);
            }
        }, 2000);
    }
</script>

<div class="import-container">
    {#if loading}
        <div class="import-progress">
            <h2>Preparing Import</h2>
            <p>Stage: {stage}</p>
            {#if session}
                <progress value={session.processed_images} max={session.total_images}></progress>
                <p>{session.processed_images} / {session.total_images} images processed</p>
            {/if}
        </div>
    {:else}
        <ImportReviewGrid {session} {decisions} />
    {/if}
</div>
```

**File: `frontend/src/components/ImportReviewGrid.svelte`** (new file)
```svelte
<script lang="ts">
    import { UpdateImportDecision, ExecuteImport, GetBaselineFolder } from '../../wailsjs/go/app/App';

    export let session: any;
    export let decisions: any[];

    let targetFolder = '';
    let selectedTab = 'unique'; // unique, duplicates, all
    let importing = false;

    $: uniqueDecisions = decisions.filter(d => d.decision === 'import' && !d.matched_baseline_image_id);
    $: duplicateDecisions = decisions.filter(d => d.matched_baseline_image_id);
    $: autoSkipped = decisions.filter(d => d.decision === 'skip');

    async function loadBaselineFolder() {
        targetFolder = await GetBaselineFolder();
    }

    async function handleDecisionChange(decisionId: number, newDecision: string) {
        await UpdateImportDecision(decisionId, newDecision, '');
        // Refresh decisions
    }

    async function handleImport() {
        if (!targetFolder) {
            alert('Please select target folder');
            return;
        }

        importing = true;
        try {
            const result = await ExecuteImport(session.id, targetFolder);
            alert(`Imported ${result.imported_count} images, skipped ${result.skipped_count}`);
        } catch (err) {
            alert('Import failed: ' + err);
        } finally {
            importing = false;
        }
    }

    loadBaselineFolder();
</script>

<div class="import-review">
    <header>
        <h2>Import Review: {session.source_path}</h2>
        <div class="summary">
            <span class="stat">Total: {session.total_images}</span>
            <span class="stat">Unique: {session.unique_count}</span>
            <span class="stat">Duplicates: {session.duplicate_count}</span>
        </div>
    </header>

    <nav class="tabs">
        <button class:active={selectedTab === 'unique'} on:click={() => selectedTab = 'unique'}>
            Unique ({uniqueDecisions.length})
        </button>
        <button class:active={selectedTab === 'duplicates'} on:click={() => selectedTab = 'duplicates'}>
            Possible Duplicates ({duplicateDecisions.length})
        </button>
        <button class:active={selectedTab === 'all'} on:click={() => selectedTab = 'all'}>
            All Images
        </button>
    </nav>

    <div class="grid">
        {#each (selectedTab === 'unique' ? uniqueDecisions : selectedTab === 'duplicates' ? duplicateDecisions : decisions) as decision}
            <div class="image-card">
                <!-- Image thumbnail, metadata, decision controls -->
            </div>
        {/each}
    </div>

    <footer>
        <input type="text" bind:value={targetFolder} placeholder="Target folder" />
        <button on:click={handleImport} disabled={importing}>
            Import Selected Images
        </button>
    </footer>
</div>
```

## Files to Create/Modify

### New Files
- `pkg/services/import_service.go`
- `frontend/src/components/ImportNotification.svelte`
- `frontend/src/routes/import/+page.svelte`
- `frontend/src/components/ImportReviewGrid.svelte`

### Modified Files
- `pkg/app/app.go` (add import service and API methods)
- `pkg/interfaces/dao.go` (add MarkAsBaseline method)
- `pkg/dao/sqlite/image_file_dao.go` (implement MarkAsBaseline)

## Testing Checklist

- [ ] Import session created successfully
- [ ] Source directory scanned correctly
- [ ] Hash and EXIF processing completes
- [ ] Baseline comparison detects exact duplicates (confidence = 100)
- [ ] Baseline comparison detects near-duplicates (confidence > 85)
- [ ] Import decisions created for all images
- [ ] User can change decision (import/skip)
- [ ] ExecuteImport copies only "import" decision images
- [ ] Files copied to target with unique names
- [ ] Directory structure created (date-based organization)
- [ ] File timestamps preserved
- [ ] Frontend shows real-time progress
- [ ] Import result shows accurate counts
- [ ] Session status updates correctly (scanning → comparing → ready → importing → completed)

## Completion Criteria

1. Full import workflow functional end-to-end
2. Duplicate detection against baseline working
3. User can review and modify decisions
4. Files copy successfully to target folder
5. Progress indication working in UI
6. Error handling for all edge cases
7. No data loss or corruption
8. All tests passing

## Notes

- Date-based folder organization (YYYY/MM-Month format)
- Unique filename generation handles conflicts
- Preserves file timestamps
- Future: Add option for custom folder structures
- Future: Support batch decision changes (select all unique → import)
