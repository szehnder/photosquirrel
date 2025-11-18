package sqlite

import (
	"context"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ImportSessionDAO struct {
	db *gorm.DB
}

func NewImportSessionDAO(db *gorm.DB) *ImportSessionDAO {
	return &ImportSessionDAO{db: db}
}

func (dao *ImportSessionDAO) Create(ctx context.Context, session *models.ImportSession) error {
	return dao.db.WithContext(ctx).Create(session).Error
}

func (dao *ImportSessionDAO) GetByID(ctx context.Context, id uint) (*models.ImportSession, error) {
	var session models.ImportSession
	err := dao.db.WithContext(ctx).
		Preload("ScanPass").
		Preload("BaselineScan").
		First(&session, id).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (dao *ImportSessionDAO) Update(ctx context.Context, session *models.ImportSession) error {
	return dao.db.WithContext(ctx).Save(session).Error
}

func (dao *ImportSessionDAO) List(ctx context.Context, limit int) ([]*models.ImportSession, error) {
	var sessions []*models.ImportSession
	query := dao.db.WithContext(ctx).
		Preload("ScanPass").
		Preload("BaselineScan").
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&sessions).Error
	return sessions, err
}

func (dao *ImportSessionDAO) Delete(ctx context.Context, id uint) error {
	return dao.db.WithContext(ctx).Delete(&models.ImportSession{}, id).Error
}
