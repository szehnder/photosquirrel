package postgres

import (
	"fmt"
	"strings"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ImageFileDAO struct {
	db *gorm.DB
}

func NewImageFileDAO(injector *do.Injector) (interfaces.ImageFileDAO, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &ImageFileDAO{db: db}, nil
}

func (d *ImageFileDAO) Find(id uint) (models.ImageFile, error) {
	var image models.ImageFile
	err := d.db.First(&image, id).Error
	if err != nil {
		return image, fmt.Errorf("failed to find image file with id %d: %w", id, err)
	}
	return image, nil
}

func (d *ImageFileDAO) FindByScanPassId(scanPassID uint, page int, pageSize int, sortBy string, sortOrder string) ([]models.ImageFile, int64, error) {
	// Validate sort parameters
	validSortFields := map[string]bool{
		"file_name":   true,
		"file_size":   true,
		"created_at":  true,
		"modified_at": true,
	}

	if !validSortFields[sortBy] {
		sortBy = "created_at" // Default sort field
	}

	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc" // Default sort order
	}

	// Calculate offset
	offset := (page - 1) * pageSize

	// Get total count
	var total int64
	if err := d.db.Model(&models.ImageFile{}).Where("scan_pass_id = ?", scanPassID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count image files for scan pass id %d: %w", scanPassID, err)
	}

	// Get paginated results
	var images []models.ImageFile
	query := d.db.Where("scan_pass_id = ?", scanPassID).
		Order(fmt.Sprintf("%s %s", sortBy, strings.ToUpper(sortOrder))).
		Offset(offset).
		Limit(pageSize)

	if err := query.Find(&images).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find image files for scan pass id %d: %w", scanPassID, err)
	}

	return images, total, nil
}

func (d *ImageFileDAO) FindByScanPassIdAll(scanPassID uint) ([]models.ImageFile, error) {
	var images []models.ImageFile
	if err := d.db.Where("scan_pass_id = ?", scanPassID).Find(&images).Error; err != nil {
		return nil, fmt.Errorf("failed to find all image files for scan pass id %d: %w", scanPassID, err)
	}
	return images, nil
}
