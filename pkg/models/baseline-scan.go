package models

import (
	"time"
)

type BaselineScan struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	ScanPassID uint      `gorm:"not null;index" json:"scan_pass_id"`
	FolderPath string    `gorm:"not null;index" json:"folder_path"`
	Enabled    bool      `gorm:"default:true;index" json:"enabled"`

	// Relations
	ScanPass *ScanPass `json:"scan_pass,omitempty" gorm:"foreignKey:ScanPassID;constraint:OnDelete:CASCADE"`
}

func (BaselineScan) TableName() string {
	return "baseline_scans"
}
