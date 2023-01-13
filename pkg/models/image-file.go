package models

import (
	"gorm.io/gorm"
	"time"
)

type ImageFile struct {
	gorm.Model
	FileName   string
	FilePath   string
	Thumbnail  []byte
	FileSize   int64
	Hash       string
	ModifiedAt time.Time
	Extension  string
}
