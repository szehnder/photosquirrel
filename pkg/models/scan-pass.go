package models

import (
	"gorm.io/gorm"
	"time"
)

type ScanPass struct {
	gorm.Model
	Target            string
	FilesFound        int64
	ImagesFound       int64
	StartTime         time.Time
	FinishedTime      time.Time
	Duration          time.Duration
	ErrorMsg          string
	ImageFiles        []ImageFile
	ArchivedAt        *time.Time
	SizeThreshold     uint // loaded from config
	DistanceThreshold uint // loaded from config
	ConcurrentWorkers uint // loaded from config
	PotentialMatches  uint // how many were found
}

type ScanPassDAO struct {
	DB *gorm.DB
}

func NewScanPassDAO(db *gorm.DB) ScanPassDAO {
	return ScanPassDAO{DB: db}
}

func (dao *ScanPassDAO) Find(id uint) (ScanPass, error) {
	var scanPass ScanPass
	err := dao.DB.Debug().Model(&scanPass).First(&scanPass, id).Error
	return scanPass, err
}

func (dao *ScanPassDAO) FindAll(includeArchive bool) ([]ScanPass, error) {
	var scanPasses []ScanPass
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
