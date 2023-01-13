package models

import (
	"gorm.io/gorm"
	"time"
)

type ScanPass struct {
	gorm.Model
	Target      string
	FilesFound  int64
	ImagesFound int64
	StartTime   time.Time
	ErrorMsg    string
}
