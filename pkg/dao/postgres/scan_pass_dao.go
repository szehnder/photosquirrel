package postgres

import (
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
	return scanPass, err
}

func (dao *ScanPassDAO) FindAll(includeArchive bool) ([]models.ScanPass, error) {
	var scanPasses []models.ScanPass
	query := dao.DB.Debug().Model(&scanPasses)
	if !includeArchive {
		query = query.Where("archived_at IS NULL OR archived_at = 0")
	}
	err := query.Order("id desc").Find(&scanPasses).Error
	return scanPasses, err
}

func (dao *ScanPassDAO) Archive(id uint) error {
	return dao.DB.Debug().Exec("UPDATE scan_passes SET archived_at = EXTRACT(EPOCH FROM now()) WHERE id = ?", id).Error
}
