package postgresdao

import (
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ScanPassDAO struct {
	DB *gorm.DB
}

func NewScanPassDAO(db *gorm.DB) ScanPassDAO {
	return ScanPassDAO{DB: db}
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
		query = query.Where("archived_at IS NULL")
	}
	err := query.Order("id desc").Find(&scanPasses).Error
	return scanPasses, err
}

func (dao *ScanPassDAO) Archive(id uint) error {
	//pass := ScanPass{
	//	Model: gorm.Model{ID: id},
	//}
	return dao.DB.Debug().Exec("UPDATE scan_passes SET archived_at = NOW() WHERE id = ?", id).Error
}
