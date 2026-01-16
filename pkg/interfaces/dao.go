package interfaces

import (
	"context"

	models "github.com/szehnder/imagehoarder/pkg/models"
)

type ScanPassDAO interface {
	Find(id uint) (models.ScanPass, error)
	FindAll(includeArchive bool) ([]models.ScanPass, error)
	FindMostRecent() (models.ScanPass, error)
	Archive(id uint) error
}

type PotentialMatchDetailsDAO interface {
	FindByScanPassId(scanPassID int64) ([]models.PotentialMatchDetails, error)
}

type PotentialMatchDAO interface {
	Ignore(ID int64) error
	Archive(ID int64) error
}

type ImageFileDAO interface {
	Find(id uint) (models.ImageFile, error)
	FindByScanPassId(scanPassID uint, page int, pageSize int, sortBy string, sortOrder string) ([]models.ImageFile, int64, error)
	FindByScanPassIdAll(scanPassID uint) ([]models.ImageFile, error)
	Update(image *models.ImageFile) error
	MarkAsBaseline(ctx context.Context, scanPassID uint) error
	GetByHashInFolder(ctx context.Context, hash string, folderPath string) ([]models.ImageFile, error)
}

type FolderScanHistoryDAO interface {
	Find(folderPath string) (*models.FolderScanHistory, error)
	CreateOrUpdate(history *models.FolderScanHistory) error
	Delete(folderPath string) error
}

type FlaggedImageDAO interface {
	FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error)
	UnflagImage(imageFileID uint) error
	UpdateFlaggedImageNotes(imageFileID uint, notes string) error
	UpdateFlaggedImageTags(imageFileID uint, tags []string) error
	MarkAsImportedToBaseline(imageFileID uint, baselinePath string) error
	MarkAsExported(imageFileID uint, exportPath string) error // Deprecated - use MarkAsImportedToBaseline
	GetFlaggedImage(imageFileID uint) (*models.FlaggedImage, error)
	GetAllFlaggedImages() ([]models.FlaggedImage, error)
	IsFlagged(imageFileID uint) (bool, error)
}

type BaselineScanDAO interface {
	Create(ctx context.Context, baseline *models.BaselineScan) error
	GetByID(ctx context.Context, id uint) (*models.BaselineScan, error)
	GetEnabled(ctx context.Context) (*models.BaselineScan, error)
	SetEnabled(ctx context.Context, id uint, enabled bool) error
	List(ctx context.Context) ([]*models.BaselineScan, error)
	Delete(ctx context.Context, id uint) error
}

type ImportSessionDAO interface {
	Create(ctx context.Context, session *models.ImportSession) error
	GetByID(ctx context.Context, id uint) (*models.ImportSession, error)
	Update(ctx context.Context, session *models.ImportSession) error
	List(ctx context.Context, limit int) ([]*models.ImportSession, error)
	Delete(ctx context.Context, id uint) error
}

type ImportDecisionDAO interface {
	Create(ctx context.Context, decision *models.ImportDecision) error
	CreateBatch(ctx context.Context, decisions []*models.ImportDecision) error
	GetByID(ctx context.Context, id uint) (*models.ImportDecision, error)
	GetBySessionID(ctx context.Context, sessionID uint) ([]*models.ImportDecision, error)
	Update(ctx context.Context, decision *models.ImportDecision) error
	GetPendingCount(ctx context.Context, sessionID uint) (int, error)
}

type ExportSessionDAO interface {
	Create(ctx context.Context, session *models.ExportSession) error
	GetByID(ctx context.Context, id uint) (*models.ExportSession, error)
	Update(ctx context.Context, session *models.ExportSession) error
	List(ctx context.Context, limit int) ([]*models.ExportSession, error)
	Delete(ctx context.Context, id uint) error
}

type ExportHistoryDAO interface {
	Create(ctx context.Context, history *models.ExportHistory) error
	CreateBatch(ctx context.Context, histories []*models.ExportHistory) error
	GetByImageID(ctx context.Context, imageID uint) ([]*models.ExportHistory, error)
	GetByExportPath(ctx context.Context, exportPath string) ([]*models.ExportHistory, error)
	FindByHash(ctx context.Context, hash string, targetFolder string) (*models.ExportHistory, error)
	Delete(ctx context.Context, id uint) error
}
