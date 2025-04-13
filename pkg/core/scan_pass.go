package core

import (
	"context"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ScanPassService struct {
	db *gorm.DB
}

func NewScanPassService(injector *do.Injector) (*ScanPassService, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &ScanPassService{db: db}, nil
}

// GetScanPasses retrieves all scan passes ordered by creation date
func (s *ScanPassService) GetScanPasses(ctx context.Context) ([]models.ScanPass, error) {
	var scanPasses []models.ScanPass
	if err := s.db.Order("created_at desc").Find(&scanPasses).Error; err != nil {
		return nil, err
	}
	return scanPasses, nil
}

// GetScanPassDetails retrieves a specific scan pass by ID
func (s *ScanPassService) GetScanPassDetails(ctx context.Context, id int64) (*models.ScanPass, error) {
	var scanPass models.ScanPass
	if err := s.db.First(&scanPass, id).Error; err != nil {
		return nil, err
	}
	return &scanPass, nil
}

// DeleteScanPass deletes a scan pass and all related data
func (s *ScanPassService) DeleteScanPass(ctx context.Context, id int64) error {
	// Start a transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Delete potential matches first (due to foreign key constraints)
	if err := tx.Exec("DELETE FROM potential_matches WHERE target IN (SELECT id FROM image_files WHERE scan_pass_id = ?) OR match IN (SELECT id FROM image_files WHERE scan_pass_id = ?)", id, id).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Delete image files
	if err := tx.Exec("DELETE FROM image_files WHERE scan_pass_id = ?", id).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Delete the scan pass
	if err := tx.Delete(&models.ScanPass{}, id).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit the transaction
	return tx.Commit().Error
}
