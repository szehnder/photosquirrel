package models

import (
	"gorm.io/gorm"
)

// Wrapper types for Wails compatibility
// type ScanPass struct {
// 	ID               uint   `json:"id"`
// 	Target           string `json:"target"`
// 	StartTime        string `json:"start_time"`
// 	FinishedTime     string `json:"finished_time"`
// 	FilesFound       int64  `json:"files_found"`
// 	ImagesFound      int64  `json:"images_found"`
// 	PotentialMatches uint   `json:"potential_matches"`
// 	ErrorMsg         string `json:"error_msg"`
// }

type ScanPass struct {
	gorm.Model
	ID                uint        `json:"id"`
	Target            string      `json:"target"`
	FilesFound        int64       `json:"files_found"`
	ImagesFound       int64       `json:"images_found"`
	StartTime         int64       `json:"start_time"`
	FinishedTime      int64       `json:"finished_time"`
	Duration          int64       `json:"duration"`
	ErrorMsg          string      `json:"error_msg"`
	ImageFiles        []ImageFile `json:"image_files"`
	ArchivedAt        int64       `json:"archived_at"`
	SizeThreshold     uint        `json:"size_threshold"`
	DistanceThreshold uint        `json:"distance_threshold"`
	ConcurrentWorkers uint        `json:"concurrent_workers"`
	PotentialMatches  uint        `json:"potential_matches"`
}
