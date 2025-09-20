package postgres

import (
	"fmt"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type PotentialMatchDetailsDAO struct {
	DB *gorm.DB
}

func NewPotentialMatchDetailsDAO(injector *do.Injector) (interfaces.PotentialMatchDetailsDAO, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &PotentialMatchDetailsDAO{DB: db}, nil
}

func (pmd *PotentialMatchDetailsDAO) FindByScanPassId(scanPassID int64) ([]models.PotentialMatchDetails, error) {
	var matches []models.PotentialMatchDetails
	err := pmd.DB.Raw("SELECT * FROM potential_match_details WHERE target_scan_pass_id = ? OR match_scan_pass_id = ?", scanPassID, scanPassID).Scan(&matches).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find potential match details for scan pass id %d: %w", scanPassID, err)
	}

	// Debug logging
	for i, match := range matches {
		fmt.Printf("Match %d - Confidence: %v\n", i, match.Confidence)
	}

	// Load image thumbnails
	for i := range matches {
		// Load target image thumbnail
		if targetThumb, err := core.LoadImageThumbnail(matches[i].TargetFilepath); err == nil {
			matches[i].TargetBase64 = targetThumb
		}
		// Load match image thumbnail
		if matchThumb, err := core.LoadImageThumbnail(matches[i].MatchFilepath); err == nil {
			matches[i].MatchBase64 = matchThumb
		}
	}
	return matches, err
}
