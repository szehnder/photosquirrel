package archive

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// ArchiveManager handles moving duplicate images to archive folder
type ArchiveManager struct {
	scanDirectory string
	archiveDir    string
	manifest      *Manifest
	manifestPath  string
}

// NewArchiveManager creates a new archive manager for a scan directory
func NewArchiveManager(scanDirectory string) (*ArchiveManager, error) {
	archiveDir := filepath.Join(scanDirectory, ".duplicates")
	manifestPath := filepath.Join(archiveDir, ".manifest.json")

	am := &ArchiveManager{
		scanDirectory: scanDirectory,
		archiveDir:    archiveDir,
		manifestPath:  manifestPath,
	}

	// Ensure archive directory exists
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create archive directory: %w", err)
	}

	// Load or create manifest
	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load manifest: %w", err)
	}
	manifest.ScanDirectory = scanDirectory
	am.manifest = manifest

	return am, nil
}

// CreateSession starts a new archive session
func (am *ArchiveManager) CreateSession(scanPassID uint) *ArchiveSession {
	sessionID := time.Now().Format("2006-01-02_150405")

	return &ArchiveSession{
		ID:                  sessionID,
		StartedAt:           time.Now(),
		ScanPassID:          scanPassID,
		ClustersProcessed:   0,
		ImagesArchived:      0,
		SpaceReclaimedBytes: 0,
		Clusters:            []ClusterRecord{},
	}
}

// MissingFileInfo describes an image file that could not be found on disk during archiving.
type MissingFileInfo struct {
	Image models.ImageFile
	Error string
}

// ArchiveCluster moves duplicate images to archive folder.
// It continues past individual missing files, collecting them in the returned slice rather
// than aborting the whole operation. A non-nil error is returned only for fatal failures.
func (am *ArchiveManager) ArchiveCluster(
	session *ArchiveSession,
	clusterID uint,
	keptImages []models.ImageFile,
	archiveImages []models.ImageFile,
) ([]MissingFileInfo, error) {
	log.Printf("Archiving cluster %d: keeping %d images, archiving %d images", clusterID, len(keptImages), len(archiveImages))

	clusterRecord := ClusterRecord{
		ClusterID:      clusterID,
		ProcessedAt:    time.Now(),
		Decision:       "keep_recommended",
		KeptImages:     []ImageRecord{},
		ArchivedImages: []ArchivedImage{},
		MissingFiles:   []MissingFileRecord{},
	}

	// Record kept images
	for _, img := range keptImages {
		resolution := fmt.Sprintf("%dx%d", valueOrZero(img.Width), valueOrZero(img.Height))
		clusterRecord.KeptImages = append(clusterRecord.KeptImages, ImageRecord{
			ImageID:    img.ID,
			FilePath:   img.FilePath,
			FileSize:   img.FileSize,
			Resolution: resolution,
			ReasonKept: "highest_quality",
		})
	}

	var missing []MissingFileInfo

	// Archive duplicate images
	for _, img := range archiveImages {
		destPath := am.generateArchivePath(session.ID, clusterID, img.FileName)

		// Copy file to archive — if the source is missing, record it and continue
		if err := am.copyFile(img.FilePath, destPath); err != nil {
			errMsg := err.Error()
			log.Printf("Warning: skipping missing/unreadable file %s (image ID %d): %v", img.FilePath, img.ID, err)
			missing = append(missing, MissingFileInfo{Image: img, Error: errMsg})
			clusterRecord.MissingFiles = append(clusterRecord.MissingFiles, MissingFileRecord{
				ImageID:  img.ID,
				FilePath: img.FilePath,
				Error:    errMsg,
			})
			continue
		}

		// Verify copy
		originalMD5, err := CalculateMD5(img.FilePath)
		if err != nil {
			log.Printf("Warning: couldn't calculate MD5 for %s: %v", img.FilePath, err)
			originalMD5 = ""
		}

		archiveMD5 := ""
		if originalMD5 != "" {
			archiveMD5, err = CalculateMD5(destPath)
			if err != nil {
				return missing, fmt.Errorf("failed to verify %s: %w", destPath, err)
			}

			if originalMD5 != archiveMD5 {
				return missing, fmt.Errorf("verification failed for %s (MD5 mismatch)", img.FilePath)
			}
		}

		resolution := fmt.Sprintf("%dx%d", valueOrZero(img.Width), valueOrZero(img.Height))

		// Record archived image
		archivedImage := ArchivedImage{
			ImageID:        img.ID,
			OriginalPath:   img.FilePath,
			ArchivePath:    destPath,
			FileSize:       img.FileSize,
			Resolution:     resolution,
			ReasonArchived: "duplicate_lower_quality",
			ArchivedAt:     time.Now(),
			MD5Checksum:    originalMD5,
			Verified:       originalMD5 != "" && originalMD5 == archiveMD5,
		}

		clusterRecord.ArchivedImages = append(clusterRecord.ArchivedImages, archivedImage)

		// Update session stats
		session.ImagesArchived++
		session.SpaceReclaimedBytes += img.FileSize

		log.Printf("Archived %s to %s (verified: %v)", img.FileName, destPath, archivedImage.Verified)
	}

	session.Clusters = append(session.Clusters, clusterRecord)
	session.ClustersProcessed++

	return missing, nil
}

// CompleteSession finalizes a session and saves manifest
func (am *ArchiveManager) CompleteSession(session *ArchiveSession) error {
	session.CompletedAt = time.Now()

	// Add session to manifest
	am.manifest.AddSession(session)

	// Save manifest
	if err := am.manifest.Save(am.manifestPath); err != nil {
		return fmt.Errorf("failed to save manifest: %w", err)
	}

	log.Printf("Completed archive session %s: processed %d clusters, archived %d images, reclaimed %d bytes",
		session.ID, session.ClustersProcessed, session.ImagesArchived, session.SpaceReclaimedBytes)

	return nil
}

// RestoreImage moves archived image back to original location
func (am *ArchiveManager) RestoreImage(clusterID uint, imageID uint) error {
	// Find in manifest
	record := am.manifest.FindArchivedImage(clusterID, imageID)
	if record == nil {
		return fmt.Errorf("archived image not found in manifest")
	}

	// Verify archive file exists
	if !fileExists(record.ArchivePath) {
		return fmt.Errorf("archived file not found: %s", record.ArchivePath)
	}

	// Copy back to original location
	if err := am.copyFile(record.ArchivePath, record.OriginalPath); err != nil {
		return fmt.Errorf("failed to restore %s: %w", record.OriginalPath, err)
	}

	// Record restore
	am.manifest.RecordRestore(clusterID, imageID, record.OriginalPath)
	if err := am.manifest.Save(am.manifestPath); err != nil {
		log.Printf("Warning: failed to save manifest after restore: %v", err)
	}

	log.Printf("Restored image %d from %s to %s", imageID, record.ArchivePath, record.OriginalPath)

	return nil
}

// GetStats returns archive statistics
func (am *ArchiveManager) GetStats() ArchiveStats {
	return am.manifest.CalculateStats()
}

// generateArchivePath creates the destination path for an archived image
func (am *ArchiveManager) generateArchivePath(sessionID string, clusterID uint, filename string) string {
	return filepath.Join(am.archiveDir, sessionID, fmt.Sprintf("cluster_%d", clusterID), filename)
}

// copyFile copies a file from src to dst
func (am *ArchiveManager) copyFile(src, dst string) error {
	// Check if source and destination are the same
	srcAbs, err := filepath.Abs(src)
	if err != nil {
		return fmt.Errorf("failed to resolve source path: %w", err)
	}
	dstAbs, err := filepath.Abs(dst)
	if err != nil {
		return fmt.Errorf("failed to resolve destination path: %w", err)
	}
	if srcAbs == dstAbs {
		return fmt.Errorf("source and destination are the same: %s", srcAbs)
	}

	// Check if source file exists
	if !fileExists(src) {
		return fmt.Errorf("source file does not exist: %s", src)
	}

	// Create destination directory
	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Open source file
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	// Create destination file
	dstFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	// Copy contents
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file contents: %w", err)
	}

	// Sync to ensure data is written
	if err := dstFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync destination file: %w", err)
	}

	return nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// valueOrZero returns the value or 0 if pointer is nil
func valueOrZero(ptr *int) int {
	if ptr == nil {
		return 0
	}
	return *ptr
}
