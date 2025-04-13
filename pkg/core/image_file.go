package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ImageFileService struct {
	db *gorm.DB
}

func NewImageFileService(injector *do.Injector) (*ImageFileService, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &ImageFileService{db: db}, nil
}

// GetScanImages returns paginated images for a scan pass
func (s *ImageFileService) GetScanImages(ctx context.Context, scanPassID int64, page int, pageSize int, sortBy string, sortOrder string) ([]models.ImageFile, int64, error) {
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
	if err := s.db.Model(&models.ImageFile{}).Where("scan_pass_id = ?", scanPassID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	var images []models.ImageFile
	query := s.db.Where("scan_pass_id = ?", scanPassID).
		Order(fmt.Sprintf("%s %s", sortBy, strings.ToUpper(sortOrder))).
		Offset(offset).
		Limit(pageSize)

	if err := query.Find(&images).Error; err != nil {
		return nil, 0, err
	}

	return images, total, nil
}
