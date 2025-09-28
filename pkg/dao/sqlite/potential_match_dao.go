package sqlite

import (
	"fmt"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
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
	// SQLite equivalent using actual timestamp instead of NOW()
	now := time.Now().Unix()
	err := dao.DB.Model(&models.PotentialMatch{}).Where("id = ?", ID).Update("ignored_at", now).Error
	if err != nil {
		return fmt.Errorf("failed to ignore potential match with id %d: %w", ID, err)
	}
	return nil
}

func (dao *PotentialMatchDAO) Archive(ID int64) error {
	// SQLite equivalent using actual timestamp instead of NOW()
	now := time.Now()
	err := dao.DB.Model(&models.PotentialMatch{}).Where("id = ?", ID).Update("archived_at", now).Error
	if err != nil {
		return fmt.Errorf("failed to archive potential match with id %d: %w", ID, err)
	}
	return nil
}