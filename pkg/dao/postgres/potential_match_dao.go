package postgres

import (
	"fmt"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"gorm.io/gorm"
)

type PotentialMatchDAO struct {
	DB *gorm.DB
}

func NewPotentialMatchDAO(injector *do.Injector) (interfaces.PotentialMatchDAO, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return &PotentialMatchDAO{DB: db}, nil
}

func (dao *PotentialMatchDAO) Ignore(ID int64) error {
	err := dao.DB.Update("ignored_at", gorm.Expr("NOW()")).Where("ID = ?", ID).Error
	if err != nil {
		return fmt.Errorf("failed to ignore potential match with id %d: %w", ID, err)
	}
	return nil
}

func (dao *PotentialMatchDAO) Archive(ID int64) error {
	err := dao.DB.Update("archived_at", gorm.Expr("NOW()")).Where("ID = ?", ID).Error
	if err != nil {
		return fmt.Errorf("failed to archive potential match with id %d: %w", ID, err)
	}
	return nil
}
