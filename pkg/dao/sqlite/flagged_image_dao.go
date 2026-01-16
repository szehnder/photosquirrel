package sqlite

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type FlaggedImageDAO struct {
	db *gorm.DB
}

func NewFlaggedImageDAO(injector *do.Injector) (interfaces.FlaggedImageDAO, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &FlaggedImageDAO{db: db}, nil
}

// FlagImage marks an image as flagged with optional notes and tags
func (d *FlaggedImageDAO) FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error) {
	// Convert tags to JSON string
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal tags: %w", err)
	}

	flagged := &models.FlaggedImage{
		ImageFileID: imageFileID,
		FlaggedAt:   time.Now(),
		Notes:       notes,
		Tags:        string(tagsJSON),
	}

	if err := d.db.Create(flagged).Error; err != nil {
		return nil, fmt.Errorf("failed to flag image: %w", err)
	}

	// Load the associated image file
	if err := d.db.Preload("ImageFile").First(flagged, flagged.ID).Error; err != nil {
		return nil, fmt.Errorf("failed to load flagged image: %w", err)
	}

	return flagged, nil
}

// UnflagImage removes the flag from an image
func (d *FlaggedImageDAO) UnflagImage(imageFileID uint) error {
	result := d.db.Where("image_file_id = ?", imageFileID).Delete(&models.FlaggedImage{})
	if result.Error != nil {
		return fmt.Errorf("failed to unflag image: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("image not flagged")
	}
	return nil
}

// UpdateFlaggedImageNotes updates the notes for a flagged image
func (d *FlaggedImageDAO) UpdateFlaggedImageNotes(imageFileID uint, notes string) error {
	result := d.db.Model(&models.FlaggedImage{}).
		Where("image_file_id = ?", imageFileID).
		Update("notes", notes)

	if result.Error != nil {
		return fmt.Errorf("failed to update notes: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("image not flagged")
	}
	return nil
}

// UpdateFlaggedImageTags updates the tags for a flagged image
func (d *FlaggedImageDAO) UpdateFlaggedImageTags(imageFileID uint, tags []string) error {
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	result := d.db.Model(&models.FlaggedImage{}).
		Where("image_file_id = ?", imageFileID).
		Update("tags", string(tagsJSON))

	if result.Error != nil {
		return fmt.Errorf("failed to update tags: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("image not flagged")
	}
	return nil
}

// GetFlaggedImage retrieves a flagged image by image file ID
func (d *FlaggedImageDAO) GetFlaggedImage(imageFileID uint) (*models.FlaggedImage, error) {
	var flagged models.FlaggedImage
	if err := d.db.Preload("ImageFile").Where("image_file_id = ?", imageFileID).First(&flagged).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get flagged image: %w", err)
	}
	return &flagged, nil
}

// GetAllFlaggedImages retrieves all flagged images with their associated image files
// Only returns images that have NOT been imported to baseline yet
func (d *FlaggedImageDAO) GetAllFlaggedImages() ([]models.FlaggedImage, error) {
	var flagged []models.FlaggedImage
	if err := d.db.Preload("ImageFile").
		Where("imported_to_baseline_at IS NULL").
		Order("flagged_at DESC").
		Find(&flagged).Error; err != nil {
		return nil, fmt.Errorf("failed to get all flagged images: %w", err)
	}
	return flagged, nil
}

// IsFlagged checks if an image is flagged
func (d *FlaggedImageDAO) IsFlagged(imageFileID uint) (bool, error) {
	var count int64
	if err := d.db.Model(&models.FlaggedImage{}).Where("image_file_id = ?", imageFileID).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check if image is flagged: %w", err)
	}
	return count > 0, nil
}

// MarkAsImportedToBaseline marks a flagged image as imported to baseline with timestamp and path
func (d *FlaggedImageDAO) MarkAsImportedToBaseline(imageFileID uint, baselinePath string) error {
	now := time.Now()
	result := d.db.Model(&models.FlaggedImage{}).
		Where("image_file_id = ?", imageFileID).
		Updates(map[string]interface{}{
			"imported_to_baseline_at": now,
			"baseline_import_path":    baselinePath,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to mark image as imported to baseline: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("image not flagged")
	}
	return nil
}

// MarkAsExported is deprecated - use MarkAsImportedToBaseline instead
// Kept for backward compatibility
func (d *FlaggedImageDAO) MarkAsExported(imageFileID uint, exportPath string) error {
	return d.MarkAsImportedToBaseline(imageFileID, exportPath)
}
