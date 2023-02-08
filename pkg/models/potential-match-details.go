package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Corresponds to the potential_match_details view
type PotentialMatchDetails struct {
	TargetID         int64
	MatchID          int64
	TargetFilename   string
	MatchFilename    string
	TargetFilepath   string
	MatchFilepath    string
	TargetFilesize   int64
	MatchFilesize    int64
	TargetExtension  string
	MatchExtension   string
	TargetScanPassId int64
	MatchScanPassId  int64
	TargetExifData   datatypes.JSON
	MatchExifData    datatypes.JSON
	TargetHash       string
	MatchHash        string
	TargetHashkind   string
	MatchHashkind    string
	TargetBase64     string `gorm:"-"` // not stored in the database
	MatchBase64      string `gorm:"-"` // not stored in the database
}

type PotentialMatchDetailsDAO struct {
	DB *gorm.DB
}

func NewPotentialMatchDetailsDAO(db *gorm.DB) *PotentialMatchDetailsDAO {
	return &PotentialMatchDetailsDAO{DB: db}
}

func (pmd *PotentialMatchDetailsDAO) FindByScanPassId(scanPassID int64) ([]PotentialMatchDetails, error) {
	var potentialMatchDetails []PotentialMatchDetails
	err := pmd.DB.Raw("SELECT * FROM potential_match_details WHERE target_scan_pass_id = ? OR match_scan_pass_id = ?", scanPassID, scanPassID).Scan(&potentialMatchDetails).Error
	return potentialMatchDetails, err
}
