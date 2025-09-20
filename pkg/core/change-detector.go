package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
)

type ChangeDetector struct {
	folderHistoryDAO interfaces.FolderScanHistoryDAO
	imageFileDAO     interfaces.ImageFileDAO
	scanPassDAO      interfaces.ScanPassDAO
}

func NewChangeDetector(injector *do.Injector) (*ChangeDetector, error) {
	folderHistoryDAO := do.MustInvoke[interfaces.FolderScanHistoryDAO](injector)
	imageFileDAO := do.MustInvoke[interfaces.ImageFileDAO](injector)
	scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector)

	return &ChangeDetector{
		folderHistoryDAO: folderHistoryDAO,
		imageFileDAO:     imageFileDAO,
		scanPassDAO:      scanPassDAO,
	}, nil
}

// GetPreviousScan retrieves the most recent complete scan for a folder
func (cd *ChangeDetector) GetPreviousScan(folderPath string) (*models.ScanPass, error) {
	// Normalize the folder path
	normalizedPath := filepath.Clean(folderPath)

	// Get the folder scan history
	history, err := cd.folderHistoryDAO.Find(normalizedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to query folder history: %w", err)
	}

	if history == nil {
		return nil, nil // No previous scan
	}

	// Get the scan pass details
	scanPass, err := cd.scanPassDAO.Find(history.LastScanID)
	if err != nil {
		return nil, fmt.Errorf("failed to find previous scan pass: %w", err)
	}

	// Verify the scan completed successfully
	if scanPass.FinishedTime.IsZero() {
		return nil, nil // Previous scan didn't complete
	}

	return &scanPass, nil
}

// AnalyzeChanges performs comprehensive change detection between current filesystem and previous scan
func (cd *ChangeDetector) AnalyzeChanges(folderPath string, previousScan *models.ScanPass) (*models.FileChangeReport, error) {
	// Get current filesystem state
	currentFiles, err := cd.walkDirectory(folderPath)
	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	// Get previous scan files if available
	var previousFiles []models.ImageFile
	if previousScan != nil {
		previousFiles, err = cd.imageFileDAO.FindByScanPassIdAll(previousScan.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve previous scan files: %w", err)
		}
	}

	// Create lookup maps for efficient comparison
	currentFileMap := make(map[string]models.FileInfo)
	for _, file := range currentFiles {
		currentFileMap[file.Path] = file
	}

	previousFileMap := make(map[string]models.ImageFile)
	for _, file := range previousFiles {
		previousFileMap[file.FilePath] = file
	}

	// Analyze changes
	var newFiles []models.FileInfo
	var modifiedFiles []models.FileInfo
	var deletedFiles []models.ImageFile
	var unchangedFiles []models.ImageFile

	// Find new and modified files
	for path, currentFile := range currentFileMap {
		if previousFile, exists := previousFileMap[path]; exists {
			// File existed in previous scan, check if modified
			if cd.isFileModified(currentFile, previousFile) {
				modifiedFiles = append(modifiedFiles, currentFile)
			} else {
				unchangedFiles = append(unchangedFiles, previousFile)
			}
		} else {
			// New file
			newFiles = append(newFiles, currentFile)
		}
	}

	// Find deleted files
	for path, previousFile := range previousFileMap {
		if _, exists := currentFileMap[path]; !exists {
			deletedFiles = append(deletedFiles, previousFile)
		}
	}

	// Create summary
	summary := models.ChangeSummary{
		NewCount:       len(newFiles),
		ModifiedCount:  len(modifiedFiles),
		DeletedCount:   len(deletedFiles),
		UnchangedCount: len(unchangedFiles),
		TotalFiles:     len(currentFiles),
	}

	return &models.FileChangeReport{
		NewFiles:       newFiles,
		ModifiedFiles:  modifiedFiles,
		DeletedFiles:   deletedFiles,
		UnchangedFiles: unchangedFiles,
		Summary:        summary,
	}, nil
}

// UpdateFolderHistory updates or creates folder scan history record
func (cd *ChangeDetector) UpdateFolderHistory(folderPath string, scanPass *models.ScanPass) error {
	normalizedPath := filepath.Clean(folderPath)

	history := &models.FolderScanHistory{
		FolderPath:   normalizedPath,
		LastScanID:   scanPass.ID,
		LastScanDate: scanPass.FinishedTime,
		FileCount:    scanPass.FilesFound,
		ImageCount:   scanPass.ImagesFound,
	}

	return cd.folderHistoryDAO.CreateOrUpdate(history)
}

// walkDirectory recursively walks the directory and returns file information
func (cd *ChangeDetector) walkDirectory(folderPath string) ([]models.FileInfo, error) {
	var files []models.FileInfo

	// Supported image extensions
	imageExtensions := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".bmp":  true,
		".tiff": true,
		".tif":  true,
		".webp": true,
		".ico":  true,
		".svg":  true,
	}

	err := filepath.Walk(folderPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Log the error but continue walking
			return nil
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Check if it's an image file
		ext := strings.ToLower(filepath.Ext(path))
		if !imageExtensions[ext] {
			return nil
		}

		files = append(files, models.FileInfo{
			Path:       path,
			Size:       info.Size(),
			ModifiedAt: info.ModTime(),
			Extension:  ext,
		})

		return nil
	})

	return files, err
}

// isFileModified determines if a file has been modified since the previous scan
func (cd *ChangeDetector) isFileModified(current models.FileInfo, previous models.ImageFile) bool {
	// Compare file size first (fastest check)
	if current.Size != previous.FileSize {
		return true
	}

	// Compare modification time
	// Use a small tolerance (1 second) to account for filesystem precision differences
	timeDiff := current.ModifiedAt.Sub(previous.ModifiedAt)
	if timeDiff < -time.Second || timeDiff > time.Second {
		return true
	}

	return false
}

// GenerateScanPreview creates a preview with change analysis and recommendations
func (cd *ChangeDetector) GenerateScanPreview(folderPath string) (*models.ScanPreview, error) {
	normalizedPath := filepath.Clean(folderPath)

	// Get previous scan
	previousScan, err := cd.GetPreviousScan(normalizedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get previous scan: %w", err)
	}

	// Analyze changes
	changeReport, err := cd.AnalyzeChanges(normalizedPath, previousScan)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze changes: %w", err)
	}

	// Generate recommendations
	recommendations := cd.generateRecommendations(changeReport, previousScan)

	// Generate time estimates
	timeEstimates := cd.generateTimeEstimates(changeReport)

	return &models.ScanPreview{
		FolderPath:         normalizedPath,
		PreviousScan:       previousScan,
		ChangeReport:       changeReport,
		RecommendedOptions: recommendations,
		TimeEstimates:      timeEstimates,
	}, nil
}

// generateRecommendations suggests appropriate scan types based on changes
func (cd *ChangeDetector) generateRecommendations(report *models.FileChangeReport, previousScan *models.ScanPass) []string {
	var recommendations []string

	if previousScan == nil {
		recommendations = append(recommendations, "full")
		return recommendations
	}

	totalFiles := report.Summary.TotalFiles
	changedFiles := report.Summary.NewCount + report.Summary.ModifiedCount

	// Calculate change percentage
	changePercentage := float64(changedFiles) / float64(totalFiles) * 100

	if changePercentage < 10 {
		recommendations = append(recommendations, "incremental")
	} else if changePercentage < 30 {
		recommendations = append(recommendations, "incremental", "reprocess_classification")
	} else {
		recommendations = append(recommendations, "full", "incremental")
	}

	return recommendations
}

// generateTimeEstimates provides rough time estimates for different scan types
func (cd *ChangeDetector) generateTimeEstimates(report *models.FileChangeReport) map[string]int {
	estimates := make(map[string]int)

	totalFiles := report.Summary.TotalFiles
	newAndModified := report.Summary.NewCount + report.Summary.ModifiedCount

	// Base estimates (very rough, in minutes)
	// These should be calibrated based on actual performance metrics
	baseTimePerFile := 0.1  // 0.1 minutes per file for full processing
	classificationTime := 0.05 // 0.05 minutes per file for classification only
	hashTime := 0.02 // 0.02 minutes per file for hash generation only

	estimates["incremental"] = int(float64(newAndModified) * baseTimePerFile)
	estimates["reprocess_classification"] = int(float64(totalFiles) * classificationTime)
	estimates["reprocess_hash"] = int(float64(totalFiles) * hashTime)
	estimates["full"] = int(float64(totalFiles) * baseTimePerFile)

	// Minimum of 1 minute for any operation
	for scanType := range estimates {
		if estimates[scanType] < 1 {
			estimates[scanType] = 1
		}
	}

	return estimates
}