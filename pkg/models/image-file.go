package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ImageFile struct {
	ID              uint `gorm:"primarykey"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	FileName        string           `json:"filename"`
	FilePath        string           `json:"file_path"`
	Thumbnail       []byte           `json:"-"`                              // Don't serialize raw bytes
	ThumbnailBase64 string           `gorm:"-" json:"thumbnail_base64"`      // Base64 string for frontend (not stored in DB)
	FileSize        int64            `json:"file_size"`
	ImageHash       decimal.Decimal  `gorm:"index;type:decimal(40,0)" json:"image_hash"`
	HashKind        int              `json:"hash_kind"`
	HashError       *string          `json:"hash_error"`
	ModifiedAt      time.Time        `json:"modified_at"`
	PhotoCapturedAt *time.Time       `json:"photo_captured_at"` // Extracted from EXIF DateTimeOriginal
	Extension       string           `json:"extension"`
	ScanPassID      uint             `gorm:"index" json:"scan_pass_id"`
	DecodeError     *string          `json:"decode_error"`
	ExifError       *string          `json:"exif_error"`
	ExifData        datatypes.JSON   `json:"exif_data"`
	UUID            uuid.UUID        `gorm:"type:string;size:36" json:"uuid"`
	Width           *int             `json:"width"`
	Height          *int             `json:"height"`
	AspectRatio     *decimal.Decimal `json:"aspect_ratio"`
	Status          string           `json:"status" gorm:"default:active"`
	Classification  *string          `json:"classification"`
	IsBaseline      bool             `gorm:"default:false;index" json:"is_baseline"`
	IsFlagged       bool             `gorm:"-" json:"is_flagged"` // Computed field, not stored in DB
}

// BeforeCreate hook to generate UUID before creating the record
func (i *ImageFile) BeforeCreate(tx *gorm.DB) error {
	if i.UUID == (uuid.UUID{}) {
		i.UUID = uuid.New()
	}
	return nil
}

// GetResolution returns width × height (megapixels)
func (i *ImageFile) GetResolution() int {
	if i.Width != nil && i.Height != nil {
		return (*i.Width) * (*i.Height)
	}
	return 0
}

// HasEXIF returns true if image has EXIF data
func (i *ImageFile) HasEXIF() bool {
	return i.ExifData != nil && len(i.ExifData) > 0
}

// GetQualityScore returns a comparable quality score for ranking
// Higher score = better quality
func (i *ImageFile) GetQualityScore() int64 {
	score := int64(0)

	// Resolution is most important (weight: 1000)
	score += int64(i.GetResolution())

	// File size is secondary indicator (weight: 1)
	score += i.FileSize

	// EXIF data presence bonus (equivalent to ~1MB file)
	if i.HasEXIF() {
		score += 1000000
	}

	return score
}

// IsHigherQualityThan compares this image to another
func (i *ImageFile) IsHigherQualityThan(other ImageFile) bool {
	// Compare resolution first
	res1 := i.GetResolution()
	res2 := other.GetResolution()
	if res1 != res2 {
		return res1 > res2
	}

	// Compare file size
	if i.FileSize != other.FileSize {
		return i.FileSize > other.FileSize
	}

	// Check EXIF presence
	has1 := i.HasEXIF()
	has2 := other.HasEXIF()
	if has1 != has2 {
		return has1
	}

	// Compare modification dates (more recent is better)
	return i.ModifiedAt.After(other.ModifiedAt)
}
