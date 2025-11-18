package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/shopspring/decimal"
)

type ImportService struct {
	importSessionDAO  interfaces.ImportSessionDAO
	importDecisionDAO interfaces.ImportDecisionDAO
	baselineScanDAO   interfaces.BaselineScanDAO
	imageFileDAO      interfaces.ImageFileDAO
	scanPassDAO       interfaces.ScanPassDAO
}

func NewImportService(
	importSessionDAO interfaces.ImportSessionDAO,
	importDecisionDAO interfaces.ImportDecisionDAO,
	baselineScanDAO interfaces.BaselineScanDAO,
	imageFileDAO interfaces.ImageFileDAO,
	scanPassDAO interfaces.ScanPassDAO,
) *ImportService {
	return &ImportService{
		importSessionDAO:  importSessionDAO,
		importDecisionDAO: importDecisionDAO,
		baselineScanDAO:   baselineScanDAO,
		imageFileDAO:      imageFileDAO,
		scanPassDAO:       scanPassDAO,
	}
}

type ImportProgress struct {
	SessionID       uint   `json:"session_id"`
	Stage           string `json:"stage"` // scanning, hashing, comparing, ready, importing
	TotalImages     int    `json:"total_images"`
	ProcessedImages int    `json:"processed_images"`
	DuplicateCount  int    `json:"duplicate_count"`
	UniqueCount     int    `json:"unique_count"`
	Message         string `json:"message"`
}

type ImportResult struct {
	SessionID     uint     `json:"session_id"`
	ImportedCount int      `json:"imported_count"`
	SkippedCount  int      `json:"skipped_count"`
	Errors        []string `json:"errors"`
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

	return session, nil
}

// CompareWithBaseline compares import images against baseline
func (s *ImportService) CompareWithBaseline(ctx context.Context, sessionID uint) error {
	session, err := s.importSessionDAO.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}

	if session.ScanPassID == nil {
		return fmt.Errorf("session has no scan pass")
	}

	// Get baseline images
	baseline, err := s.baselineScanDAO.GetByID(ctx, *session.BaselineScanID)
	if err != nil {
		return err
	}

	baselineImages, err := s.imageFileDAO.FindByScanPassIdAll(baseline.ScanPassID)
	if err != nil {
		return err
	}

	// Get import images
	importImages, err := s.imageFileDAO.FindByScanPassIdAll(*session.ScanPassID)
	if err != nil {
		return err
	}

	// Build hash map for baseline (for exact matching)
	baselineHashes := make(map[string]*models.ImageFile)
	for i := range baselineImages {
		hashStr := baselineImages[i].ImageHash.String()
		if hashStr != "" && hashStr != "0" {
			baselineHashes[hashStr] = &baselineImages[i]
		}
	}

	// Compare each import image against baseline
	decisions := make([]*models.ImportDecision, 0, len(importImages))
	duplicateCount := 0
	uniqueCount := 0

	for i := range importImages {
		importImg := &importImages[i]
		decision := &models.ImportDecision{
			ImportSessionID: session.ID,
			ImageFileID:     importImg.ID,
			Decision:        "pending",
		}

		hashStr := importImg.ImageHash.String()

		// Check for exact hash match
		if hashStr != "" && hashStr != "0" {
			if baselineImg, exists := baselineHashes[hashStr]; exists {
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
					// Unique image - auto-select for import
					decision.Decision = "import"
					uniqueCount++
				}
			}
		} else {
			// No hash, assume unique
			decision.Decision = "import"
			uniqueCount++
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
	session.TotalImages = len(importImages)
	session.Status = "ready"
	return s.importSessionDAO.Update(ctx, session)
}

func (s *ImportService) findBestMatch(target *models.ImageFile, candidates []models.ImageFile) (*models.ImageFile, float64) {
	var bestMatch *models.ImageFile
	var bestConfidence float64 = 0.0

	targetHashStr := target.ImageHash.String()
	if targetHashStr == "" || targetHashStr == "0" {
		return nil, 0.0
	}

	targetHash, err := decimal.NewFromString(targetHashStr)
	if err != nil {
		return nil, 0.0
	}

	for i := range candidates {
		candidate := &candidates[i]
		candidateHashStr := candidate.ImageHash.String()
		if candidateHashStr == "" || candidateHashStr == "0" {
			continue
		}

		candidateHash, err := decimal.NewFromString(candidateHashStr)
		if err != nil {
			continue
		}

		distance := hammingDistance(targetHash, candidateHash)
		confidence := s.calculateConfidence(distance, target, candidate)

		if confidence > bestConfidence {
			bestConfidence = confidence
			bestMatch = candidate
		}
	}

	return bestMatch, bestConfidence
}

func hammingDistance(hash1, hash2 decimal.Decimal) int {
	// XOR the two hashes and count the number of 1 bits
	xor := hash1.Sub(hash2).Abs()

	// Convert to int64 for bit counting
	bits := xor.IntPart()

	// Count set bits
	count := 0
	for bits > 0 {
		count += int(bits & 1)
		bits >>= 1
	}

	return count
}

func (s *ImportService) calculateConfidence(distance int, img1, img2 *models.ImageFile) float64 {
	// Base confidence from hash distance (assuming 64-bit hash)
	baseConfidence := (64.0 - float64(distance)) / 64.0 * 100.0

	// Adjust based on file size similarity
	if img1.FileSize > 0 && img2.FileSize > 0 {
		sizeDiff := float64(abs(img1.FileSize-img2.FileSize)) / float64(max(img1.FileSize, img2.FileSize))
		if sizeDiff < 0.1 {
			baseConfidence += 5.0
		}
	}

	// Adjust based on dimensions
	if img1.Width != nil && img2.Width != nil && img1.Height != nil && img2.Height != nil {
		if *img1.Width == *img2.Width && *img1.Height == *img2.Height {
			baseConfidence += 5.0
		}
	}

	return min(baseConfidence, 100.0)
}

// GetImportSession retrieves session with decisions
func (s *ImportService) GetImportSession(ctx context.Context, sessionID uint) (*models.ImportSession, []*models.ImportDecision, error) {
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
func (s *ImportService) UpdateImportDecision(ctx context.Context, decisionID uint, newDecision string, notes string) error {
	decision, err := s.importDecisionDAO.GetByID(ctx, decisionID)
	if err != nil {
		return err
	}

	decision.Decision = newDecision
	decision.Notes = notes

	return s.importDecisionDAO.Update(ctx, decision)
}

// ExecuteImport copies selected images to target folder
func (s *ImportService) ExecuteImport(ctx context.Context, sessionID uint, targetFolder string) (*ImportResult, error) {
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
		imageFile, err := s.imageFileDAO.Find(decision.ImageFileID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to load image %d: %v", decision.ImageFileID, err))
			continue
		}

		// Copy file to target
		if err := s.copyImageToTarget(&imageFile, targetFolder); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to copy %s: %v", imageFile.FileName, err))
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
	// Extract date from EXIF or file mod time for organization
	var datePath string
	if imageFile.ModifiedAt.Year() > 1970 {
		datePath = imageFile.ModifiedAt.Format("2006/01-January")
	} else {
		datePath = imageFile.CreatedAt.Format("2006/01-January")
	}

	destDir := filepath.Join(targetFolder, datePath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	// Handle filename conflicts
	destPath := filepath.Join(destDir, imageFile.FileName)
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
