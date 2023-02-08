package models

import (
	"gorm.io/gorm"
	"time"
)

type ScanPass struct {
	gorm.Model
	Target       string
	FilesFound   int64
	ImagesFound  int64
	StartTime    time.Time
	FinishedTime time.Time
	ErrorMsg     string
	ImageFiles   []ImageFile
	ArchivedAt   *time.Time
}

type ScanPassDAO struct {
	DB *gorm.DB
}

func NewScanPassDAO(db *gorm.DB) ScanPassDAO {
	return ScanPassDAO{DB: db}
}

func (dao *ScanPassDAO) Find(id uint) (ScanPass, error) {
	var scanPass ScanPass
	err := dao.DB.Debug().Model(&scanPass).Where("id = ?", id).Limit(1).First(&scanPass).Error
	return scanPass, err
}

func (dao *ScanPassDAO) FindAll() ([]ScanPass, error) {
	var scanPasses []ScanPass
	err := dao.DB.Where("archived_at IS null").Find(&scanPasses).Error
	return scanPasses, err
}

func (dao *ScanPassDAO) Archive(ID uint) error {
	return dao.DB.Update("archived_at", gorm.Expr("NOW()")).Where("ID = ?", ID).Error
}
