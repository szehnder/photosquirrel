package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"time"
)

type PotentialMatch struct {
	gorm.Model
	Target       int64 `gorm:"uniqueIndex:compositeindex;index;not null"`
	Match        int64 `gorm:"uniqueIndex:compositeindex;index;not null"`
	Confidence   uint
	MatchDetails datatypes.JSON // this field is used for additional information such as the kind of match performed
	IgnoredAt    time.Time
	ArchivedAt   time.Time
}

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
