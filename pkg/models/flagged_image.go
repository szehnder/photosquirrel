package models

import (
	"time"
)

// FlaggedImage represents an image that has been marked for import to baseline
type FlaggedImage struct {
	ID                    uint       `gorm:"primarykey" json:"id"`
	ImageFileID           uint       `gorm:"not null;uniqueIndex" json:"image_file_id"`
	ImageFile             ImageFile  `gorm:"foreignKey:ImageFileID" json:"image_file,omitempty"`
	FlaggedAt             time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"flagged_at"`
	Notes                 string     `gorm:"type:text" json:"notes"`
	Tags                  string     `gorm:"type:text" json:"tags"` // JSON array stored as string
	ImportedToBaselineAt  *time.Time `gorm:"column:imported_to_baseline_at;default:null" json:"imported_to_baseline_at,omitempty"`
	BaselineImportPath    string     `gorm:"column:baseline_import_path;type:text" json:"baseline_import_path"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// TableName specifies the table name for the FlaggedImage model
func (FlaggedImage) TableName() string {
	return "flagged_images"
}
