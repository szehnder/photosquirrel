package models

import (
	"time"
)

// FlaggedImage represents an image that has been marked as important by the user
type FlaggedImage struct {
	ID          uint       `gorm:"primarykey" json:"id"`
	ImageFileID uint       `gorm:"not null;uniqueIndex" json:"image_file_id"`
	ImageFile   ImageFile  `gorm:"foreignKey:ImageFileID" json:"image_file,omitempty"`
	FlaggedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"flagged_at"`
	Notes       string     `gorm:"type:text" json:"notes"`
	Tags        string     `gorm:"type:text" json:"tags"` // JSON array stored as string
	ExportedAt  *time.Time `gorm:"default:null" json:"exported_at,omitempty"`
	ExportPath  string     `gorm:"type:text" json:"export_path"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName specifies the table name for the FlaggedImage model
func (FlaggedImage) TableName() string {
	return "flagged_images"
}
