package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type ImageFile struct {
	gorm.Model
	FileName    string
	FilePath    string
	Thumbnail   []byte
	FileSize    int64
	Hash        int64
	HashKind    int
	ModifiedAt  time.Time
	Extension   string
	ScanPassID  uint
	DecodeError *string
	ExifError   *string
	ExifData    datatypes.JSON
}
