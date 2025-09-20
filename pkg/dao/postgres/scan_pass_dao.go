package postgres

import (
	"fmt"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ScanPassDAO struct {
	DB *gorm.DB
}

func NewScanPassDAO(injector *do.Injector) (interfaces.ScanPassDAO, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &ScanPassDAO{DB: db}, nil
}

func (dao *ScanPassDAO) Find(id uint) (models.ScanPass, error) {
	var scanPass models.ScanPass
	err := dao.DB.Debug().Model(&scanPass).First(&scanPass, id).Error
	if err != nil {
		return scanPass, fmt.Errorf("failed to find scan pass with id %d: %w", id, err)
	}
	return scanPass, nil
}

func (dao *ScanPassDAO) FindAll(includeArchive bool) ([]models.ScanPass, error) {
	var scanPasses []models.ScanPass
	query := dao.DB.Debug().Model(&scanPasses)
	if !includeArchive {
		query = query.Where("archived_at IS NULL")
	}
	err := query.Order("id desc").Find(&scanPasses).Error
	if err != nil {
		return scanPasses, fmt.Errorf("failed to find all scan passes: %w", err)
	}
	return scanPasses, nil
}

func (dao *ScanPassDAO) FindMostRecent() (models.ScanPass, error) {
	var scanPass models.ScanPass
	err := dao.DB.Debug().Model(&scanPass).Where("archived_at IS NULL").Order("id desc").First(&scanPass).Error
	if err != nil {
		return scanPass, fmt.Errorf("failed to find most recent scan pass: %w", err)
	}
	return scanPass, nil
}

func (dao *ScanPassDAO) Archive(id uint) error {
	err := dao.DB.Debug().Exec("UPDATE scan_passes SET archived_at = NOW() WHERE id = ?", id).Error
	if err != nil {
		return fmt.Errorf("failed to archive scan pass with id %d: %w", id, err)
	}
	return nil
}
