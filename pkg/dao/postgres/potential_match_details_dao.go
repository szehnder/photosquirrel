package postgres

import (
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
