package postgresdao

import (
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ImageFileDAO struct {
	DB *gorm.DB
}

func NewImageFileDAO(db *gorm.DB) *ImageFileDAO {
	return &ImageFileDAO{DB: db}
}

func (dao *ImageFileDAO) Find(id uint) (models.ImageFile, error) {
	var imageFile models.ImageFile
	err := dao.DB.First(&imageFile, id).Error
	return imageFile, err
}
