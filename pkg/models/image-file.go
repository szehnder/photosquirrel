package models

import "gorm.io/gorm"

type ImageFile struct {
	gorm.Model
	FileName  string
	FilePath  string
	Thumbnail []byte
	FileSize  int64
	Hash      string
}
