package sqlite

import (
	"context"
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
	validSortFields := map[string]string{
		"filename":    "file_name",   // Frontend sends "filename", map to database column
		"file_name":   "file_name",   // Also accept direct database column name
		"file_size":   "file_size",
		"created_at":  "created_at",
		"modified_at": "modified_at",
	}

	if mappedField, exists := validSortFields[sortBy]; exists {
		sortBy = mappedField
	} else {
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

func (d *ImageFileDAO) Update(image *models.ImageFile) error {
	return d.db.Save(image).Error
}

func (d *ImageFileDAO) MarkAsBaseline(ctx context.Context, scanPassID uint) error {
	return d.db.WithContext(ctx).
		Model(&models.ImageFile{}).
		Where("scan_pass_id = ?", scanPassID).
		Update("is_baseline", true).Error
}

func (d *ImageFileDAO) GetByHashInFolder(ctx context.Context, hash string, folderPath string) ([]models.ImageFile, error) {
	var images []models.ImageFile

	// Use LIKE to match folder path prefix
	err := d.db.WithContext(ctx).
		Where("image_hash = ? AND file_path LIKE ?", hash, folderPath+"%").
		Find(&images).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find images by hash in folder: %w", err)
	}

	return images, nil
}