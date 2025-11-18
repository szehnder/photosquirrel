package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
)

type ExportService struct {
	flaggedImageDAO   interfaces.FlaggedImageDAO
	exportSessionDAO  interfaces.ExportSessionDAO
	exportHistoryDAO  interfaces.ExportHistoryDAO
	imageFileDAO      interfaces.ImageFileDAO
}

func NewExportService(injector *do.Injector) (*ExportService, error) {
	return &ExportService{
		flaggedImageDAO:  do.MustInvoke[interfaces.FlaggedImageDAO](injector),
		exportSessionDAO: do.MustInvokeNamed[interfaces.ExportSessionDAO](injector, "ExportSessionDAO"),
		exportHistoryDAO: do.MustInvokeNamed[interfaces.ExportHistoryDAO](injector, "ExportHistoryDAO"),
		imageFileDAO:     do.MustInvoke[interfaces.ImageFileDAO](injector),
	}, nil
}

type ExportOptions struct {
	DestinationPath   string
	PreserveStructure bool   // Keep original directory structure
	IncludeMetadata   bool   // Create companion .json with notes/tags
	CopyMode          string // "copy" or "hardlink"
}

type ExportResult struct {
	ImageFileID  uint   `json:"image_file_id"`
	OriginalPath string `json:"original_path"`
	ExportedPath string `json:"exported_path"`
	Success      bool   `json:"success"`
	Error        string `json:"error,omitempty"`
}

type ExportPreview struct {
	ImageFileID    uint   `json:"image_file_id"`
	FileName       string `json:"file_name"`
	FilePath       string `json:"file_path"`
	Hash           string `json:"hash"`
	Status         string `json:"status"` // "new", "duplicate", "update"
	ExistingPath   string `json:"existing_path,omitempty"`
	ExportPath     string `json:"export_path"`
	SkipReason     string `json:"skip_reason,omitempty"`
}

type ExportSessionResult struct {
	SessionID     uint            `json:"session_id"`
	TotalImages   int             `json:"total_images"`
	ExportedCount int             `json:"exported_count"`
	SkippedCount  int             `json:"skipped_count"`
	UpdatedCount  int             `json:"updated_count"`
	Errors        []string        `json:"errors"`
}

// PreviewExport checks what would be exported and identifies duplicates
func (s *ExportService) PreviewExport(ctx context.Context, imageIDs []uint, targetFolder string) ([]ExportPreview, error) {
	previews := make([]ExportPreview, 0, len(imageIDs))

	for _, imageID := range imageIDs {
		imageFile, err := s.imageFileDAO.Find(imageID)
		if err != nil {
			log.Printf("Warning: Failed to load image %d: %v", imageID, err)
			continue
		}

		preview := ExportPreview{
			ImageFileID: imageFile.ID,
			FileName:    imageFile.FileName,
			FilePath:    imageFile.FilePath,
			Hash:        imageFile.ImageHash.String(),
			ExportPath:  s.generateExportPath(imageFile, targetFolder),
		}

		// Check for duplicates in export history
		if imageFile.ImageHash.String() != "" && imageFile.ImageHash.String() != "0" {
			existing, err := s.exportHistoryDAO.FindByHash(ctx, imageFile.ImageHash.String(), targetFolder)
			if err != nil {
				log.Printf("Warning: Failed to check export history: %v", err)
			} else if existing != nil {
				preview.Status = "duplicate"
				preview.ExistingPath = existing.ExportPath
				preview.SkipReason = "Already exported to this folder"
			} else {
				preview.Status = "new"
			}
		} else {
			preview.Status = "new"
		}

		previews = append(previews, preview)
	}

	return previews, nil
}

// StartExportSession creates a new export session
func (s *ExportService) StartExportSession(ctx context.Context, targetFolder string, totalImages int) (*models.ExportSession, error) {
	session := &models.ExportSession{
		TargetFolder: targetFolder,
		TotalImages:  totalImages,
		Status:       "pending",
	}

	if err := s.exportSessionDAO.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create export session: %w", err)
	}

	return session, nil
}

// ExecuteExportWithDeduplication exports images while checking for duplicates
func (s *ExportService) ExecuteExportWithDeduplication(ctx context.Context, imageIDs []uint, targetFolder string, skipDuplicates bool) (*ExportSessionResult, error) {
	// Create export session
	session, err := s.StartExportSession(ctx, targetFolder, len(imageIDs))
	if err != nil {
		return nil, err
	}

	session.Status = "exporting"
	s.exportSessionDAO.Update(ctx, session)

	result := &ExportSessionResult{
		SessionID:   session.ID,
		TotalImages: len(imageIDs),
		Errors:      make([]string, 0),
	}

	// Ensure destination exists
	if err := os.MkdirAll(targetFolder, 0755); err != nil {
		return nil, fmt.Errorf("failed to create destination: %w", err)
	}

	// Track export history for this session
	histories := make([]*models.ExportHistory, 0)

	for _, imageID := range imageIDs {
		imageFile, err := s.imageFileDAO.Find(imageID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to load image %d: %v", imageID, err))
			continue
		}

		// Check for duplicates
		isDuplicate := false
		if skipDuplicates && imageFile.ImageHash.String() != "" && imageFile.ImageHash.String() != "0" {
			existing, err := s.exportHistoryDAO.FindByHash(ctx, imageFile.ImageHash.String(), targetFolder)
			if err != nil {
				log.Printf("Warning: Failed to check export history: %v", err)
			} else if existing != nil {
				isDuplicate = true
				result.SkippedCount++
				log.Printf("Skipping duplicate: %s (already at %s)", imageFile.FileName, existing.ExportPath)
				continue
			}
		}

		// Generate export path
		exportPath := s.generateExportPath(imageFile, targetFolder)

		// Check if file exists at destination
		if _, err := os.Stat(exportPath); err == nil {
			// File exists - check if it's the same
			if skipDuplicates {
				result.SkippedCount++
				log.Printf("Skipping existing file: %s", exportPath)
				continue
			}
			// Get unique filename
			exportPath = getUniqueFilename(exportPath)
			result.UpdatedCount++
		}

		// Copy file
		if err := s.copyFile(imageFile.FilePath, exportPath); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to copy %s: %v", imageFile.FileName, err))
			continue
		}

		// Record export history
		history := &models.ExportHistory{
			ImageFileID:     imageFile.ID,
			ExportPath:      exportPath,
			ImageHash:       imageFile.ImageHash.String(),
			FileSize:        imageFile.FileSize,
			ExportSessionID: &session.ID,
		}
		histories = append(histories, history)

		if !isDuplicate && result.UpdatedCount == 0 {
			result.ExportedCount++
		}
	}

	// Batch save export history
	if len(histories) > 0 {
		if err := s.exportHistoryDAO.CreateBatch(ctx, histories); err != nil {
			log.Printf("Warning: Failed to save export history: %v", err)
		}
	}

	// Update session
	now := time.Now()
	session.CompletedAt = &now
	session.Status = "completed"
	session.ExportedCount = result.ExportedCount
	session.SkippedCount = result.SkippedCount
	session.UpdatedCount = result.UpdatedCount
	s.exportSessionDAO.Update(ctx, session)

	log.Printf("Export complete: %d exported, %d skipped, %d updated, %d errors",
		result.ExportedCount, result.SkippedCount, result.UpdatedCount, len(result.Errors))

	return result, nil
}

// generateExportPath creates the destination path for an image
func (s *ExportService) generateExportPath(imageFile models.ImageFile, targetFolder string) string {
	// Use date-based organization
	var datePath string
	if imageFile.ModifiedAt.Year() > 1970 {
		datePath = imageFile.ModifiedAt.Format("2006/01-January")
	} else {
		datePath = imageFile.CreatedAt.Format("2006/01-January")
	}

	destDir := filepath.Join(targetFolder, datePath)
	return filepath.Join(destDir, imageFile.FileName)
}

func (s *ExportService) ExportFlaggedImages(opts ExportOptions) ([]ExportResult, error) {
	log.Println("Starting export of flagged images")

	// Get all flagged images
	flaggedImages, err := s.flaggedImageDAO.GetAllFlaggedImages()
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

	log.Printf("Export complete: %d/%d successful", successCount, len(results))

	return results, nil
}

func (s *ExportService) exportSingleImage(flagged models.FlaggedImage, opts ExportOptions) ExportResult {
	result := ExportResult{
		ImageFileID:  flagged.ImageFileID,
		OriginalPath: flagged.ImageFile.FilePath,
	}

	// Determine destination path
	var destPath string
	if opts.PreserveStructure {
		// Keep directory structure - just use base filename
		destPath = filepath.Join(opts.DestinationPath, filepath.Base(flagged.ImageFile.FilePath))
	} else {
		// Flat structure with unique naming using image file ID
		filename := fmt.Sprintf("%d_%s", flagged.ImageFileID, filepath.Base(flagged.ImageFile.FilePath))
		destPath = filepath.Join(opts.DestinationPath, filename)
	}

	result.ExportedPath = destPath

	// Create parent directory
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		result.Error = fmt.Sprintf("failed to create directory: %v", err)
		return result
	}

	// Check if source file exists
	if _, err := os.Stat(flagged.ImageFile.FilePath); os.IsNotExist(err) {
		result.Error = fmt.Sprintf("source file does not exist: %s", flagged.ImageFile.FilePath)
		return result
	}

	// Copy file
	if err := s.copyFile(flagged.ImageFile.FilePath, destPath); err != nil {
		result.Error = fmt.Sprintf("failed to copy file: %v", err)
		return result
	}

	// Optionally write metadata
	if opts.IncludeMetadata {
		if err := s.writeMetadata(destPath, flagged); err != nil {
			log.Printf("Warning: Failed to write metadata for %s: %v", destPath, err)
			// Don't fail the export for metadata issues
		}
	}

	// Mark image as exported in the database
	if err := s.flaggedImageDAO.MarkAsExported(flagged.ImageFileID, opts.DestinationPath); err != nil {
		log.Printf("Warning: Failed to mark image as exported: %v", err)
		// Don't fail the export for this
	}

	result.Success = true
	return result
}

func (s *ExportService) copyFile(src, dst string) error {
	// Create parent directory if needed
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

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

func (s *ExportService) writeMetadata(imagePath string, flagged models.FlaggedImage) error {
	metadataPath := imagePath + ".metadata.json"

	metadata := map[string]interface{}{
		"flagged_at":    flagged.FlaggedAt,
		"notes":         flagged.Notes,
		"tags":          flagged.Tags,
		"original_path": flagged.ImageFile.FilePath,
		"exported_at":   time.Now(),
		"file_name":     flagged.ImageFile.FileName,
		"file_size":     flagged.ImageFile.FileSize,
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
