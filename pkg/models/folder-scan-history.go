package models

import (
	"time"
)

type FolderScanHistory struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	FolderPath   string    `json:"folder_path" gorm:"uniqueIndex"`
	LastScanID   uint      `json:"last_scan_id"`
	LastScanDate time.Time `json:"last_scan_date"`
	FileCount    int64     `json:"file_count"`
	ImageCount   int64     `json:"image_count"`
}