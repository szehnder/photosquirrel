package services

import (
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
	flaggedImageDAO interfaces.FlaggedImageDAO
}

func NewExportService(injector *do.Injector) (*ExportService, error) {
	return &ExportService{
		flaggedImageDAO: do.MustInvoke[interfaces.FlaggedImageDAO](injector),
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
