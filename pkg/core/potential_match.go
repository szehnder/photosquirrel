package core

import (
	"context"
	"encoding/base64"
	"os"

	"github.com/szehnder/imagehoarder/pkg/models"
	postgresdao "github.com/szehnder/imagehoarder/pkg/postgres-dao"
	"gorm.io/gorm"
)

type PotentialMatchService struct {
	db *gorm.DB
}

func NewPotentialMatchService(db *gorm.DB) *PotentialMatchService {
	return &PotentialMatchService{db: db}
}

// GetPotentialMatches retrieves all potential matches for a scan pass
func (s *PotentialMatchService) GetPotentialMatches(ctx context.Context, scanPassID int64) ([]models.PotentialMatchDetails, error) {
	var matches []models.PotentialMatchDetails
	if err := s.db.Raw("SELECT * FROM potential_match_details WHERE target_scan_pass_id = ? OR match_scan_pass_id = ?", scanPassID, scanPassID).Scan(&matches).Error; err != nil {
		return nil, err
	}

	// Load image thumbnails
	for i := range matches {
		// Load target image thumbnail
		if targetThumb, err := loadImageThumbnail(matches[i].TargetFilepath); err == nil {
			matches[i].TargetBase64 = targetThumb
		}
		// Load match image thumbnail
		if matchThumb, err := loadImageThumbnail(matches[i].MatchFilepath); err == nil {
			matches[i].MatchBase64 = matchThumb
		}
	}

	return matches, nil
}

// IgnorePotentialMatch marks a potential match as ignored
func (s *PotentialMatchService) IgnorePotentialMatch(ctx context.Context, matchID int64) error {
	dao := postgresdao.NewPotentialMatchDAO(s.db)
	return dao.Ignore(matchID)
}

// ArchivePotentialMatch marks a potential match as archived
func (s *PotentialMatchService) ArchivePotentialMatch(ctx context.Context, matchID int64) error {
	dao := postgresdao.NewPotentialMatchDAO(s.db)
	return dao.Archive(matchID)
}

// Helper function to load and encode image thumbnails
func loadImageThumbnail(filepath string) (string, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
