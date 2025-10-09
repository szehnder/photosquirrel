# Plan 004: Export Service for Flagged Images

## Objective
Implement service to copy flagged images to a designated export folder with optional metadata preservation.

## Implementation Steps

### 1. Create Export Service

Create `pkg/services/export_service.go`:

```go
package services

import (
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    "github.com/samber/do"
    "imagehoarder/pkg/interfaces"
    "imagehoarder/pkg/models"
)

type ExportService struct {
    logger interfaces.Logger
    dao    interfaces.ImageFileDAO
}

func NewExportService(injector *do.Injector) (*ExportService, error) {
    return &ExportService{
        logger: do.MustInvoke[interfaces.Logger](injector),
        dao:    do.MustInvoke[interfaces.ImageFileDAO](injector),
    }, nil
}

type ExportOptions struct {
    DestinationPath string
    PreserveStructure bool  // Keep original directory structure
    IncludeMetadata bool    // Create companion .json with notes/tags
    CopyMode        string  // "copy" or "hardlink"
}

type ExportResult struct {
    ImageFileID     uint
    OriginalPath    string
    ExportedPath    string
    Success         bool
    Error           string
}

func (s *ExportService) ExportFlaggedImages(opts ExportOptions) ([]ExportResult, error) {
    s.logger.Info("Starting export of flagged images")

    // Get all flagged images
    flaggedImages, err := s.dao.GetAllFlaggedImages()
    if err != nil {
        return nil, fmt.Errorf("failed to get flagged images: %w", err)
    }

    if len(flaggedImages) == 0 {
        return []ExportResult{}, nil
    }

    // Ensure destination exists
    if err := os.MkdirAll(opts.DestinationPath, 0755); err != nil {
        return nil, fmt.Errorf("failed to create destination: %w", err)
    }

    results := make([]ExportResult, 0, len(flaggedImages))

    for _, flagged := range flaggedImages {
        result := s.exportSingleImage(flagged, opts)
        results = append(results, result)
    }

    successCount := 0
    for _, r := range results {
        if r.Success {
            successCount++
        }
    }

    s.logger.Infof("Export complete: %d/%d successful", successCount, len(results))

    return results, nil
}

func (s *ExportService) exportSingleImage(flagged models.FlaggedImage, opts ExportOptions) ExportResult {
    result := ExportResult{
        ImageFileID:  flagged.ImageFileID,
        OriginalPath: flagged.ImageFile.FullPath,
    }

    // Determine destination path
    var destPath string
    if opts.PreserveStructure {
        // Keep directory structure relative to some base
        destPath = filepath.Join(opts.DestinationPath, filepath.Base(flagged.ImageFile.FullPath))
    } else {
        // Flat structure with unique naming
        filename := fmt.Sprintf("%d_%s", flagged.ImageFileID, filepath.Base(flagged.ImageFile.FullPath))
        destPath = filepath.Join(opts.DestinationPath, filename)
    }

    result.ExportedPath = destPath

    // Create parent directory
    if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
        result.Error = fmt.Sprintf("failed to create directory: %v", err)
        return result
    }

    // Copy file
    if err := s.copyFile(flagged.ImageFile.FullPath, destPath); err != nil {
        result.Error = fmt.Sprintf("failed to copy file: %v", err)
        return result
    }

    // Optionally write metadata
    if opts.IncludeMetadata {
        if err := s.writeMetadata(destPath, flagged); err != nil {
            s.logger.Warnf("Failed to write metadata for %s: %v", destPath, err)
            // Don't fail the export for metadata issues
        }
    }

    result.Success = true
    return result
}

func (s *ExportService) copyFile(src, dst string) error {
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

    _, err = io.Copy(destFile, sourceFile)
    if err != nil {
        return err
    }

    // Copy file permissions
    sourceInfo, err := os.Stat(src)
    if err != nil {
        return err
    }

    return os.Chmod(dst, sourceInfo.Mode())
}

func (s *ExportService) writeMetadata(imagePath string, flagged models.FlaggedImage) error {
    metadataPath := imagePath + ".metadata.json"

    metadata := map[string]interface{}{
        "flagged_at":    flagged.FlaggedAt,
        "notes":         flagged.Notes,
        "tags":          flagged.Tags,
        "original_path": flagged.ImageFile.FullPath,
        "exported_at":   time.Now(),
    }

    // Write JSON file
    file, err := os.Create(metadataPath)
    if err != nil {
        return err
    }
    defer file.Close()

    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")
    return encoder.Encode(metadata)
}
```

### 2. Register Service in DI Container

In `pkg/config/dependencies.go`:

```go
do.Provide(injector, services.NewExportService)
```

### 3. Add Export API Methods

In `pkg/app/export.go` (new file):

```go
package app

import (
    "github.com/samber/do"
    "imagehoarder/pkg/services"
)

// ExportFlaggedImages exports all flagged images to the specified destination
func (a *App) ExportFlaggedImages(destinationPath string, preserveStructure bool, includeMetadata bool) ([]services.ExportResult, error) {
    logger := do.MustInvoke[interfaces.Logger](a.injector)
    exportService := do.MustInvoke[*services.ExportService](a.injector)

    logger.Infof("Exporting flagged images to: %s", destinationPath)

    opts := services.ExportOptions{
        DestinationPath:   destinationPath,
        PreserveStructure: preserveStructure,
        IncludeMetadata:   includeMetadata,
        CopyMode:          "copy",
    }

    results, err := exportService.ExportFlaggedImages(opts)
    if err != nil {
        logger.Errorf("Export failed: %v", err)
        return nil, err
    }

    return results, nil
}

// ExportFlaggedImagesToDefault exports to the default configured path
func (a *App) ExportFlaggedImagesToDefault(includeMetadata bool) ([]services.ExportResult, error) {
    defaultPath, err := a.GetDefaultExportPath()
    if err != nil {
        return nil, err
    }

    return a.ExportFlaggedImages(defaultPath, false, includeMetadata)
}
```

### 4. Generate TypeScript Bindings
```bash
wails generate module
```

## Testing Checklist
- [ ] Can export single flagged image
- [ ] Can export multiple flagged images
- [ ] Flat structure export works
- [ ] Preserved structure export works
- [ ] Metadata files created correctly
- [ ] File permissions preserved
- [ ] Export results returned correctly
- [ ] Handles missing source files gracefully

## Files to Create/Modify
- `pkg/services/export_service.go` (new)
- `pkg/app/export.go` (new)
- `pkg/config/dependencies.go` (modify)

## Completion Criteria
- Export service implemented
- API methods exposed
- TypeScript bindings generated
- Files copy successfully
- Metadata preservation works
- Error handling comprehensive
