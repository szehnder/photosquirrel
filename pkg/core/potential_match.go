package core

import (
	"context"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type PotentialMatchService struct {
	db         *gorm.DB
	detailsDAO interfaces.PotentialMatchDetailsDAO
	matchDAO   interfaces.PotentialMatchDAO
}

func NewPotentialMatchService(injector *do.Injector) (*PotentialMatchService, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	detailsDAO := do.MustInvoke[interfaces.PotentialMatchDetailsDAO](injector)
	matchDAO := do.MustInvoke[interfaces.PotentialMatchDAO](injector)
	return &PotentialMatchService{
		db:         db,
		detailsDAO: detailsDAO,
		matchDAO:   matchDAO,
	}, nil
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
		if targetThumb, err := LoadImageThumbnail(matches[i].TargetFilepath); err == nil {
			matches[i].TargetBase64 = targetThumb
		}
		// Load match image thumbnail
		if matchThumb, err := LoadImageThumbnail(matches[i].MatchFilepath); err == nil {
			matches[i].MatchBase64 = matchThumb
		}
	}

	return matches, nil
}

// IgnorePotentialMatch marks a potential match as ignored
func (s *PotentialMatchService) IgnorePotentialMatch(ctx context.Context, matchID int64) error {
	return s.matchDAO.Ignore(matchID)
}

// ArchivePotentialMatch marks a potential match as archived
func (s *PotentialMatchService) ArchivePotentialMatch(ctx context.Context, matchID int64) error {
	return s.matchDAO.Archive(matchID)
}
