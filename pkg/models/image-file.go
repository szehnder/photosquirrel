package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type (
	ImageFileDAO interface {
		//All() ([]ImageFile, error)
		Find(id uint) ImageFileDAOResponse
		//Delete(id uint) error
	}
	ImageFileDAOResponse struct {
		Error     error
		ImageFile ImageFile
	}
)

type ImageFile struct {
	gorm.Model
	FileName    string `json:"filename"`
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
