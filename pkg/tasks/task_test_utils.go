package tasks

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory database for testing
func setupTestDB(t *testing.T) (*gorm.DB, func()) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Run migrations
	err = db.AutoMigrate(
		&models.ImageFile{},
		&models.ScanPass{},
		&models.PotentialMatch{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	// Create hash_distance_view (SQLite compatible version)
	// This view simulates hamming distance calculation for testing
	db.Exec(`
		CREATE VIEW IF NOT EXISTS hash_distance_view AS
		SELECT
			a.id as target,
			b.id as comparison,
			a.scan_pass_id,
			ABS(CAST(a.image_hash AS INTEGER) - CAST(b.image_hash AS INTEGER)) as abs_distance,
			CAST(a.image_hash AS INTEGER) - CAST(b.image_hash AS INTEGER) as distance,
			a.file_size as target_size,
			b.file_size as comparison_size,
			a.file_name as target_name,
			b.file_name as comparison_name,
			a.width as target_width,
			b.width as comparison_width,
			a.height as target_height,
			b.height as comparison_height
		FROM image_files a
		CROSS JOIN image_files b
		WHERE a.id != b.id
		AND a.scan_pass_id = b.scan_pass_id
	`)

	cleanup := func() {
		db.Migrator().DropTable(
			&models.ImageFile{},
			&models.ScanPass{},
			&models.PotentialMatch{},
		)
		db.Exec("DROP VIEW IF EXISTS hash_distance_view")
	}

	return db, cleanup
}

// createTestImageComparator creates a test ImageComparator
func createTestImageComparator(db *gorm.DB) *ImageComparator {
	return &ImageComparator{
		Conf: config.AppConfig{
			DistanceThreshold: 10,
		},
		DB:             db,
		processedCount: 0,
	}
}

// createTestImageClassifier creates a test ImageClassifier
func createTestImageClassifier(db *gorm.DB) *ImageClassifier {
	return &ImageClassifier{
		Conf: config.AppConfig{},
		DB:   db,
	}
}

// createTestScanPass creates a test scan pass
func createTestScanPass(db *gorm.DB) (*models.ScanPass, error) {
	scanPass := &models.ScanPass{
		Target: "/test/path",
		Status: "in_progress",
	}
	err := db.Create(scanPass).Error
	return scanPass, err
}

// createTestImageWithHash creates a test image with hash
func createTestImageWithHash(db *gorm.DB, scanPassID uint, hash string, fileSize int64, width, height int) (*models.ImageFile, error) {
	hashDecimal, err := decimal.NewFromString(hash)
	if err != nil {
		return nil, err
	}

	fileName := "test_" + hash + ".jpg"
	image := &models.ImageFile{
		ScanPassID: scanPassID,
		FilePath:   "/test/" + fileName,
		FileName:   fileName,
		FileSize:   fileSize,
		ImageHash:  hashDecimal,
		HashKind:   1,
		Width:      &width,
		Height:     &height,
	}
	err = db.Create(image).Error
	return image, err
}

// intPtr returns a pointer to an int
func intPtr(i int) *int {
	return &i
}
