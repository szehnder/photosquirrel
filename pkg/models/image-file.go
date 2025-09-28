package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ImageFile struct {
	ID             uint `gorm:"primarykey"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	FileName       string           `json:"filename"`
	FilePath       string           `json:"file_path"`
	Thumbnail      []byte           `json:"thumbnail"`
	FileSize       int64            `json:"file_size"`
	ImageHash      decimal.Decimal  `gorm:"index;type:decimal(40,0)" json:"image_hash"`
	HashKind       int              `json:"hash_kind"`
	HashError      *string          `json:"hash_error"`
	ModifiedAt     time.Time        `json:"modified_at"`
	Extension      string           `json:"extension"`
	ScanPassID     uint             `gorm:"index" json:"scan_pass_id"`
	DecodeError    *string          `json:"decode_error"`
	ExifError      *string          `json:"exif_error"`
	ExifData       datatypes.JSON   `json:"exif_data"`
	UUID           uuid.UUID        `gorm:"type:string;size:36" json:"uuid"`
	Width          *int             `json:"width"`
	Height         *int             `json:"height"`
	AspectRatio    *decimal.Decimal `json:"aspect_ratio"`
	Status         string           `json:"status" gorm:"default:active"`
	Classification *string          `json:"classification"`
}

// BeforeCreate hook to generate UUID before creating the record
func (i *ImageFile) BeforeCreate(tx *gorm.DB) error {
	if i.UUID == (uuid.UUID{}) {
		i.UUID = uuid.New()
	}
	return nil
}
