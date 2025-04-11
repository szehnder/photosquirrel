package postgresdao

import (
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type PotentialMatchDetailsDAO struct {
	DB *gorm.DB
}

func NewPotentialMatchDetailsDAO(db *gorm.DB) *PotentialMatchDetailsDAO {
	return &PotentialMatchDetailsDAO{DB: db}
}

func (pmd *PotentialMatchDetailsDAO) FindByScanPassId(scanPassID int64) ([]models.PotentialMatchDetails, error) {
	var potentialMatchDetails []models.PotentialMatchDetails
	err := pmd.DB.Raw("SELECT * FROM potential_match_details WHERE target_scan_pass_id = ? OR match_scan_pass_id = ?", scanPassID, scanPassID).Scan(&potentialMatchDetails).Error
	return potentialMatchDetails, err
}
