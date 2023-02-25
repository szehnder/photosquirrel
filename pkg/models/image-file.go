package models

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type ImageFile struct {
	gorm.Model
	FileName    string `json:"filename"`
	FilePath    string
	Thumbnail   []byte
	FileSize    int64
	ImageHash   decimal.Decimal `gorm:"index;type:decimal(40,0)"`
	HashKind    int
	HashError   *string
	ModifiedAt  time.Time
	Extension   string
	ScanPassID  uint `gorm:"index"`
	DecodeError *string
	ExifError   *string
	ExifData    datatypes.JSON
	UUID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4()"`
}

type ImageFileDAO struct {
	DB *gorm.DB
}

func NewImageFileDAO(db *gorm.DB) ImageFileDAO {
	return ImageFileDAO{DB: db}
}

func (dao *ImageFileDAO) Find(id uint) (ImageFile, error) {
	var imageFile ImageFile
	err := dao.DB.First(&imageFile, id).Error
	return imageFile, err
}
