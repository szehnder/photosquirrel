package interfaces

import (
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
}

type FolderScanHistoryDAO interface {
	Find(folderPath string) (*models.FolderScanHistory, error)
	CreateOrUpdate(history *models.FolderScanHistory) error
	Delete(folderPath string) error
}
