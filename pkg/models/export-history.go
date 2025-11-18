package models

import (
	"time"
)

type ExportSession struct {
	ID            uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt     time.Time  `json:"created_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	TargetFolder  string     `gorm:"not null" json:"target_folder"`
	TotalImages   int        `gorm:"default:0" json:"total_images"`
	ExportedCount int        `gorm:"default:0" json:"exported_count"`
	SkippedCount  int        `gorm:"default:0" json:"skipped_count"`
	UpdatedCount  int        `gorm:"default:0" json:"updated_count"`
	Status        string     `gorm:"default:'pending';index" json:"status"`
}

func (ExportSession) TableName() string {
	return "export_sessions"
}

type ExportHistory struct {
	ID              uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt       time.Time `json:"created_at"`
	ImageFileID     uint      `gorm:"not null;index" json:"image_file_id"`
	ExportPath      string    `gorm:"not null;index" json:"export_path"`
	ImageHash       string    `gorm:"index" json:"image_hash"`
	FileSize        int64     `json:"file_size"`
	ExportSessionID *uint     `gorm:"index" json:"export_session_id"`

	// Relations
	ImageFile     *ImageFile     `json:"image_file,omitempty" gorm:"foreignKey:ImageFileID"`
	ExportSession *ExportSession `json:"export_session,omitempty" gorm:"foreignKey:ExportSessionID"`
}

func (ExportHistory) TableName() string {
	return "export_history"
}
