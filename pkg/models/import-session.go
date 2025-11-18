package models

import (
	"time"
)

type ImportSession struct {
	ID             uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	SourcePath     string     `gorm:"not null" json:"source_path"`
	ScanPassID     *uint      `gorm:"index" json:"scan_pass_id"`
	BaselineScanID *uint      `gorm:"index" json:"baseline_scan_id"`
	Status         string     `gorm:"default:'scanning';index" json:"status"` // scanning, comparing, ready, importing, completed, cancelled
	TotalImages    int        `gorm:"default:0" json:"total_images"`
	DuplicateCount int        `gorm:"default:0" json:"duplicate_count"`
	UniqueCount    int        `gorm:"default:0" json:"unique_count"`
	ImportedCount  int        `gorm:"default:0" json:"imported_count"`

	// Relations
	ScanPass     *ScanPass     `json:"scan_pass,omitempty" gorm:"foreignKey:ScanPassID"`
	BaselineScan *BaselineScan `json:"baseline_scan,omitempty" gorm:"foreignKey:BaselineScanID"`
}

func (ImportSession) TableName() string {
	return "import_sessions"
}

type ImportDecision struct {
	ID                     uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt              time.Time `json:"created_at"`
	ImportSessionID        uint      `gorm:"not null;index" json:"import_session_id"`
	ImageFileID            uint      `gorm:"not null;index" json:"image_file_id"`
	Decision               string    `gorm:"default:'pending';index" json:"decision"` // pending, import, skip
	MatchedBaselineImageID *uint     `gorm:"index" json:"matched_baseline_image_id"`
	Confidence             float64   `json:"confidence"`
	Notes                  string    `json:"notes"`

	// Relations
	ImportSession        *ImportSession `json:"import_session,omitempty" gorm:"foreignKey:ImportSessionID"`
	ImageFile            *ImageFile     `json:"image_file,omitempty" gorm:"foreignKey:ImageFileID"`
	MatchedBaselineImage *ImageFile     `json:"matched_baseline_image,omitempty" gorm:"foreignKey:MatchedBaselineImageID"`
}

func (ImportDecision) TableName() string {
	return "import_decisions"
}
