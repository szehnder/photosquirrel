package models

import (
	"time"
)

type FileChangeReport struct {
	NewFiles       []FileInfo  `json:"new_files"`
	ModifiedFiles  []FileInfo  `json:"modified_files"`
	DeletedFiles   []ImageFile `json:"deleted_files"`
	UnchangedFiles []ImageFile `json:"unchanged_files"`
	Summary        ChangeSummary `json:"summary"`
}

type FileInfo struct {
	Path         string    `json:"path"`
	Size         int64     `json:"size"`
	ModifiedAt   time.Time `json:"modified_at"`
	Extension    string    `json:"extension"`
}

type ChangeSummary struct {
	NewCount       int `json:"new_count"`
	ModifiedCount  int `json:"modified_count"`
	DeletedCount   int `json:"deleted_count"`
	UnchangedCount int `json:"unchanged_count"`
	TotalFiles     int `json:"total_files"`
}

type ScanOptions struct {
	ScanType             string `json:"scan_type"`             // full, incremental, reprocess_classification, reprocess_hash
	SizeThreshold        *int64 `json:"size_threshold"`
	EnableClassification *bool  `json:"enable_classification"`
	ForceReprocess       bool   `json:"force_reprocess"`
}

type ScanPreview struct {
	FolderPath         string             `json:"folder_path"`
	PreviousScan       *ScanPass          `json:"previous_scan"`
	ChangeReport       *FileChangeReport  `json:"change_report"`
	RecommendedOptions []string           `json:"recommended_options"`
	TimeEstimates      map[string]int     `json:"time_estimates"` // scanType -> estimated minutes
}