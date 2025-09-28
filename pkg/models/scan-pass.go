package models

import (
	"time"
)

type ScanPass struct {
	ID                uint `gorm:"primarykey" json:"id"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Target            string      `json:"target"`
	FilesFound        int64       `json:"files_found"`
	ImagesFound       int64       `json:"images_found"`
	StartTime         time.Time   `json:"start_time"`
	FinishedTime      time.Time   `json:"finished_time"`
	Duration          int64       `json:"duration"`
	ErrorMsg          string      `json:"error_msg"`
	ImageFiles        []ImageFile `json:"image_files"`
	ArchivedAt        *time.Time  `json:"archived_at"`
	SizeThreshold     uint        `json:"size_threshold"`
	DistanceThreshold uint        `json:"distance_threshold"`
	ConcurrentWorkers uint        `json:"concurrent_workers"`
	PotentialMatches  uint        `json:"potential_matches"`
	PreviousScanID    *uint       `json:"previous_scan_id" gorm:"index"`
	ScanType          string      `json:"scan_type" gorm:"default:full"`
	BaselineCreated   bool        `json:"baseline_created" gorm:"default:false"`
	ImagesProcessed   int64       `json:"images_processed" gorm:"default:0"`
	Status            string      `json:"status" gorm:"default:pending"`
	CurrentStep       string      `json:"current_step"`
}
