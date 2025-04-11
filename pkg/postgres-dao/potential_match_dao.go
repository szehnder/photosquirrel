package postgresdao

import (
	"gorm.io/gorm"
)

type PotentialMatchDAO struct {
	DB *gorm.DB
}

func NewPotentialMatchDAO(db *gorm.DB) PotentialMatchDAO {
	return PotentialMatchDAO{DB: db}
}

func (dao *PotentialMatchDAO) Ignore(ID int64) error {
	return dao.DB.Update("ignored_at", gorm.Expr("NOW()")).Where("ID = ?", ID).Error
}

func (dao *PotentialMatchDAO) Archive(ID int64) error {
	return dao.DB.Update("archived_at", gorm.Expr("NOW()")).Where("ID = ?", ID).Error
}
