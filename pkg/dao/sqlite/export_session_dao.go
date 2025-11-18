package sqlite

import (
	"context"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ExportSessionDAO struct {
	db *gorm.DB
}

func NewExportSessionDAO(db *gorm.DB) *ExportSessionDAO {
	return &ExportSessionDAO{db: db}
}

func (dao *ExportSessionDAO) Create(ctx context.Context, session *models.ExportSession) error {
	return dao.db.WithContext(ctx).Create(session).Error
}

func (dao *ExportSessionDAO) GetByID(ctx context.Context, id uint) (*models.ExportSession, error) {
	var session models.ExportSession
	err := dao.db.WithContext(ctx).First(&session, id).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (dao *ExportSessionDAO) Update(ctx context.Context, session *models.ExportSession) error {
	return dao.db.WithContext(ctx).Save(session).Error
}

func (dao *ExportSessionDAO) List(ctx context.Context, limit int) ([]*models.ExportSession, error) {
	var sessions []*models.ExportSession
	query := dao.db.WithContext(ctx).Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&sessions).Error
	return sessions, err
}

func (dao *ExportSessionDAO) Delete(ctx context.Context, id uint) error {
	return dao.db.WithContext(ctx).Delete(&models.ExportSession{}, id).Error
}
