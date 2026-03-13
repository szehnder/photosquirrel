package archive

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// Manifest tracks all archive operations for reversibility
type Manifest struct {
	Version         string           `json:"version"`
	CreatedAt       time.Time        `json:"created_at"`
	LastUpdated     time.Time        `json:"last_updated"`
	ScanDirectory   string           `json:"scan_directory"`
	ArchiveSessions []ArchiveSession `json:"archive_sessions"`
	RestoreHistory  []RestoreRecord  `json:"restore_history"`
}

// ArchiveSession represents a batch of cluster decisions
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

// ClusterRecord tracks a single cluster's decision
type ClusterRecord struct {
	ClusterID      uint               `json:"cluster_id"`
	ProcessedAt    time.Time          `json:"processed_at"`
	Decision       string             `json:"decision"`
	KeptImages     []ImageRecord      `json:"kept_images"`
	ArchivedImages []ArchivedImage    `json:"archived_images"`
	MissingFiles   []MissingFileRecord `json:"missing_files,omitempty"`
}

// MissingFileRecord records an image that could not be found on disk during archiving.
type MissingFileRecord struct {
	ImageID  uint   `json:"image_id"`
	FilePath string `json:"file_path"`
	Error    string `json:"error"`
}

// ImageRecord stores info about a kept image
type ImageRecord struct {
	ImageID    uint   `json:"image_id"`
	FilePath   string `json:"file_path"`
	FileSize   int64  `json:"file_size"`
	Resolution string `json:"resolution"`
	ReasonKept string `json:"reason_kept"`
}

// ArchivedImage stores detailed info about an archived duplicate
type ArchivedImage struct {
	ImageID        uint      `json:"image_id"`
	OriginalPath   string    `json:"original_path"`
	ArchivePath    string    `json:"archive_path"`
	FileSize       int64     `json:"file_size"`
	Resolution     string    `json:"resolution"`
	ReasonArchived string    `json:"reason_archived"`
	ArchivedAt     time.Time `json:"archived_at"`
	MD5Checksum    string    `json:"md5_checksum"`
	Verified       bool      `json:"verified"`
}

// RestoreRecord tracks restored images
type RestoreRecord struct {
	RestoredAt time.Time `json:"restored_at"`
	SessionID  string    `json:"session_id"`
	ClusterID  uint      `json:"cluster_id"`
	ImageID    uint      `json:"image_id"`
	FromPath   string    `json:"from_path"`
	ToPath     string    `json:"to_path"`
	Reason     string    `json:"reason"`
}

// Save writes manifest to disk
func (m *Manifest) Save(path string) error {
	m.LastUpdated = time.Now()

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// LoadManifest reads manifest from disk or creates new one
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

// AddSession adds an archive session to the manifest
func (m *Manifest) AddSession(session *ArchiveSession) {
	m.ArchiveSessions = append(m.ArchiveSessions, *session)
	m.LastUpdated = time.Now()
}

// FindArchivedImage searches for an archived image record
func (m *Manifest) FindArchivedImage(clusterID uint, imageID uint) *ArchivedImage {
	for _, session := range m.ArchiveSessions {
		for _, cluster := range session.Clusters {
			if cluster.ClusterID == clusterID {
				for i := range cluster.ArchivedImages {
					if cluster.ArchivedImages[i].ImageID == imageID {
						return &cluster.ArchivedImages[i]
					}
				}
			}
		}
	}
	return nil
}

// RecordRestore adds a restore record to the manifest
func (m *Manifest) RecordRestore(clusterID uint, imageID uint, toPath string) {
	record := RestoreRecord{
		RestoredAt: time.Now(),
		ClusterID:  clusterID,
		ImageID:    imageID,
		ToPath:     toPath,
		Reason:     "user_requested",
	}
	m.RestoreHistory = append(m.RestoreHistory, record)
	m.LastUpdated = time.Now()
}

// CalculateStats returns summary statistics
func (m *Manifest) CalculateStats() ArchiveStats {
	stats := ArchiveStats{}

	for _, session := range m.ArchiveSessions {
		stats.TotalSessions++
		stats.TotalClusters += session.ClustersProcessed
		stats.TotalImagesArchived += session.ImagesArchived
		stats.TotalSpaceReclaimed += session.SpaceReclaimedBytes
	}

	stats.TotalRestores = len(m.RestoreHistory)

	return stats
}

// ArchiveStats summary statistics
type ArchiveStats struct {
	TotalSessions       int   `json:"total_sessions"`
	TotalClusters       int   `json:"total_clusters"`
	TotalImagesArchived int   `json:"total_images_archived"`
	TotalSpaceReclaimed int64 `json:"total_space_reclaimed"`
	TotalRestores       int   `json:"total_restores"`
}

// CalculateMD5 computes MD5 hash of a file
func CalculateMD5(filePath string) (string, error) {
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
