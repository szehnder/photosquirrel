package sqlite

import (
	"context"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ExportHistoryDAO struct {
	db *gorm.DB
}

func NewExportHistoryDAO(db *gorm.DB) *ExportHistoryDAO {
	return &ExportHistoryDAO{db: db}
}

func (dao *ExportHistoryDAO) Create(ctx context.Context, history *models.ExportHistory) error {
	return dao.db.WithContext(ctx).Create(history).Error
}

func (dao *ExportHistoryDAO) CreateBatch(ctx context.Context, histories []*models.ExportHistory) error {
	return dao.db.WithContext(ctx).CreateInBatches(histories, 100).Error
}

func (dao *ExportHistoryDAO) GetByImageID(ctx context.Context, imageID uint) ([]*models.ExportHistory, error) {
	var histories []*models.ExportHistory
	err := dao.db.WithContext(ctx).
		Where("image_file_id = ?", imageID).
		Order("created_at DESC").
		Find(&histories).Error
	return histories, err
}

func (dao *ExportHistoryDAO) GetByExportPath(ctx context.Context, exportPath string) ([]*models.ExportHistory, error) {
	var histories []*models.ExportHistory
	err := dao.db.WithContext(ctx).
		Where("export_path = ?", exportPath).
		Find(&histories).Error
	return histories, err
}

func (dao *ExportHistoryDAO) FindByHash(ctx context.Context, hash string, targetFolder string) (*models.ExportHistory, error) {
	var history models.ExportHistory
	err := dao.db.WithContext(ctx).
		Where("image_hash = ? AND export_path LIKE ?", hash, targetFolder+"%").
		First(&history).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &history, nil
}

func (dao *ExportHistoryDAO) Delete(ctx context.Context, id uint) error {
	return dao.db.WithContext(ctx).Delete(&models.ExportHistory{}, id).Error
}
