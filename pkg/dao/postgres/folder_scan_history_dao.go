package postgres

import (
	"fmt"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type FolderScanHistoryDAO struct {
	db *gorm.DB
}

func NewFolderScanHistoryDAO(injector *do.Injector) (interfaces.FolderScanHistoryDAO, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &FolderScanHistoryDAO{db: db}, nil
}

func (d *FolderScanHistoryDAO) Find(folderPath string) (*models.FolderScanHistory, error) {
	var history models.FolderScanHistory
	err := d.db.Where("folder_path = ?", folderPath).First(&history).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Return nil for not found, not an error
		}
		return nil, fmt.Errorf("failed to find folder scan history for path %s: %w", folderPath, err)
	}
	return &history, nil
}

func (d *FolderScanHistoryDAO) CreateOrUpdate(history *models.FolderScanHistory) error {
	err := d.db.Save(history).Error
	if err != nil {
		return fmt.Errorf("failed to save folder scan history for path %s: %w", history.FolderPath, err)
	}
	return nil
}

func (d *FolderScanHistoryDAO) Delete(folderPath string) error {
	err := d.db.Where("folder_path = ?", folderPath).Delete(&models.FolderScanHistory{}).Error
	if err != nil {
		return fmt.Errorf("failed to delete folder scan history for path %s: %w", folderPath, err)
	}
	return nil
}