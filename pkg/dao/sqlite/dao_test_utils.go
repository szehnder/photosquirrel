package sqlite

import (
	"testing"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) (*do.Injector, *gorm.DB) {
	// Create in-memory database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Run migrations
	err = db.AutoMigrate(
		&models.ImageFile{},
		&models.ScanPass{},
		&models.PotentialMatch{},
		&models.FolderScanHistory{},
		&models.FlaggedImage{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	// Setup DI injector
	injector := do.New()
	do.ProvideValue(injector, db)

	return injector, db
}

// createTestImageFile creates a test image file record
func createTestImageFile(db *gorm.DB, scanPassID uint) (*models.ImageFile, error) {
	image := &models.ImageFile{
		ScanPassID: scanPassID,
		FilePath:   "/test/path/image.jpg",
		FileName:   "image.jpg",
		FileSize:   1024,
	}
	err := db.Create(image).Error
	return image, err
}

// createTestImageFileWithDetails creates a test image with specific attributes
func createTestImageFileWithDetails(db *gorm.DB, scanPassID uint, fileName string, fileSize int64) (*models.ImageFile, error) {
	image := &models.ImageFile{
		ScanPassID: scanPassID,
		FilePath:   "/test/path/" + fileName,
		FileName:   fileName,
		FileSize:   fileSize,
	}
	err := db.Create(image).Error
	return image, err
}

// createTestScanPass creates a test scan pass record
func createTestScanPass(db *gorm.DB) (*models.ScanPass, error) {
	scanPass := &models.ScanPass{
		Target: "/test/directory",
		Status: "completed",
	}
	err := db.Create(scanPass).Error
	return scanPass, err
}

// createTestScanPassWithStatus creates a test scan pass with specific status
func createTestScanPassWithStatus(db *gorm.DB, status string) (*models.ScanPass, error) {
	scanPass := &models.ScanPass{
		Target: "/test/directory",
		Status: status,
	}
	err := db.Create(scanPass).Error
	return scanPass, err
}

// createTestPotentialMatch creates a test potential match record
func createTestPotentialMatch(db *gorm.DB, targetID, matchID int64, confidence uint) (*models.PotentialMatch, error) {
	match := &models.PotentialMatch{
		Target:     targetID,
		Match:      matchID,
		Confidence: confidence,
	}
	err := db.Create(match).Error
	return match, err
}

// createTestFolderScanHistory creates a test folder scan history record
func createTestFolderScanHistory(db *gorm.DB, folderPath string) (*models.FolderScanHistory, error) {
	history := &models.FolderScanHistory{
		FolderPath: folderPath,
	}
	err := db.Create(history).Error
	return history, err
}

// createTestFlaggedImage creates a test flagged image record
func createTestFlaggedImage(db *gorm.DB, imageFileID uint, notes string) (*models.FlaggedImage, error) {
	flagged := &models.FlaggedImage{
		ImageFileID: imageFileID,
		Notes:       notes,
	}
	err := db.Create(flagged).Error
	return flagged, err
}
