package sqlite

import (
	"context"
	"fmt"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type BaselineScanDAO struct {
	db *gorm.DB
}

func NewBaselineScanDAO(db *gorm.DB) *BaselineScanDAO {
	return &BaselineScanDAO{db: db}
}

func (dao *BaselineScanDAO) Create(ctx context.Context, baseline *models.BaselineScan) error {
	return dao.db.WithContext(ctx).Create(baseline).Error
}

func (dao *BaselineScanDAO) GetByID(ctx context.Context, id uint) (*models.BaselineScan, error) {
	var baseline models.BaselineScan
	err := dao.db.WithContext(ctx).
		Preload("ScanPass").
		First(&baseline, id).Error
	if err != nil {
		return nil, err
	}
	return &baseline, nil
}

func (dao *BaselineScanDAO) GetEnabled(ctx context.Context) (*models.BaselineScan, error) {
	var baseline models.BaselineScan
	err := dao.db.WithContext(ctx).
		Preload("ScanPass").
		Where("enabled = ?", true).
		First(&baseline).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no baseline folder configured")
		}
		return nil, err
	}
	return &baseline, nil
}

func (dao *BaselineScanDAO) SetEnabled(ctx context.Context, id uint, enabled bool) error {
	// If enabling, first disable all others
	if enabled {
		if err := dao.db.WithContext(ctx).
			Model(&models.BaselineScan{}).
			Where("id != ?", id).
			Update("enabled", false).Error; err != nil {
			return err
		}
	}

	return dao.db.WithContext(ctx).
		Model(&models.BaselineScan{}).
		Where("id = ?", id).
		Update("enabled", enabled).Error
}

func (dao *BaselineScanDAO) List(ctx context.Context) ([]*models.BaselineScan, error) {
	var baselines []*models.BaselineScan
	err := dao.db.WithContext(ctx).
		Preload("ScanPass").
		Order("created_at DESC").
		Find(&baselines).Error
	return baselines, err
}

func (dao *BaselineScanDAO) Delete(ctx context.Context, id uint) error {
	return dao.db.WithContext(ctx).Delete(&models.BaselineScan{}, id).Error
}
