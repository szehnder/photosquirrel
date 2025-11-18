package sqlite

import (
	"context"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type ImportDecisionDAO struct {
	db *gorm.DB
}

func NewImportDecisionDAO(db *gorm.DB) *ImportDecisionDAO {
	return &ImportDecisionDAO{db: db}
}

func (dao *ImportDecisionDAO) Create(ctx context.Context, decision *models.ImportDecision) error {
	return dao.db.WithContext(ctx).Create(decision).Error
}

func (dao *ImportDecisionDAO) CreateBatch(ctx context.Context, decisions []*models.ImportDecision) error {
	return dao.db.WithContext(ctx).CreateInBatches(decisions, 100).Error
}

func (dao *ImportDecisionDAO) GetByID(ctx context.Context, id uint) (*models.ImportDecision, error) {
	var decision models.ImportDecision
	err := dao.db.WithContext(ctx).
		Preload("ImportSession").
		Preload("ImageFile").
		Preload("MatchedBaselineImage").
		First(&decision, id).Error
	if err != nil {
		return nil, err
	}
	return &decision, nil
}

func (dao *ImportDecisionDAO) GetBySessionID(ctx context.Context, sessionID uint) ([]*models.ImportDecision, error) {
	var decisions []*models.ImportDecision
	err := dao.db.WithContext(ctx).
		Preload("ImageFile").
		Preload("MatchedBaselineImage").
		Where("import_session_id = ?", sessionID).
		Find(&decisions).Error
	return decisions, err
}

func (dao *ImportDecisionDAO) Update(ctx context.Context, decision *models.ImportDecision) error {
	return dao.db.WithContext(ctx).Save(decision).Error
}

func (dao *ImportDecisionDAO) GetPendingCount(ctx context.Context, sessionID uint) (int, error) {
	var count int64
	err := dao.db.WithContext(ctx).
		Model(&models.ImportDecision{}).
		Where("import_session_id = ? AND decision = ?", sessionID, "pending").
		Count(&count).Error
	return int(count), err
}
