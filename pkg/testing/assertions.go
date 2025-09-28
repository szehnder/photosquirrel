package testing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

// TestAssertions provides domain-specific assertion helpers
type TestAssertions struct {
	t  *testing.T
	db *gorm.DB
}

// NewTestAssertions creates a new test assertions helper
func NewTestAssertions(t *testing.T, db *gorm.DB) *TestAssertions {
	return &TestAssertions{
		t:  t,
		db: db,
	}
}

// AssertDuplicatesFound verifies that the expected number of duplicate matches were found
func (ta *TestAssertions) AssertDuplicatesFound(expected int, scanPassID uint) {
	var matches []models.PotentialMatch
	err := ta.db.Where("scan_pass_id = ?", scanPassID).Find(&matches).Error
	require.NoError(ta.t, err)

	assert.Equal(ta.t, expected, len(matches),
		"Expected %d duplicate matches, but found %d", expected, len(matches))
}

// AssertImagesProcessed verifies that the expected number of images were processed
func (ta *TestAssertions) AssertImagesProcessed(expected int, scanPassID uint) {
	var images []models.ImageFile
	err := ta.db.Where("scan_pass_id = ?", scanPassID).Find(&images).Error
	require.NoError(ta.t, err)

	assert.Equal(ta.t, expected, len(images),
		"Expected %d images processed, but found %d", expected, len(images))

	// Verify all images have hashes
	for _, img := range images {
		assert.NotEmpty(ta.t, img.ImageHash, "Image %s should have a hash", img.FileName)
		assert.NotNil(ta.t, img.HashKind, "Image %s should have a hash kind", img.FileName)
	}
}

// AssertScanCompleted verifies that a scan completed successfully
func (ta *TestAssertions) AssertScanCompleted(scanPassID uint) {
	var scanPass models.ScanPass
	err := ta.db.First(&scanPass, scanPassID).Error
	require.NoError(ta.t, err)

	assert.False(ta.t, scanPass.FinishedTime.IsZero(),
		"Scan should have a finish time")
	assert.Empty(ta.t, scanPass.ErrorMsg,
		"Scan should not have error messages: %s", scanPass.ErrorMsg)
	assert.Greater(ta.t, scanPass.ImagesFound, int64(0),
		"Scan should have found some images")
}

// AssertNoErrors verifies that no errors occurred during processing
func (ta *TestAssertions) AssertNoErrors(scanPassID uint) {
	var scanPass models.ScanPass
	err := ta.db.First(&scanPass, scanPassID).Error
	require.NoError(ta.t, err)

	assert.Empty(ta.t, scanPass.ErrorMsg,
		"Scan should not have error messages: %s", scanPass.ErrorMsg)

	// Check for images with processing errors
	var errorCount int64
	err = ta.db.Model(&models.ImageFile{}).
		Where("scan_pass_id = ? AND (hash_error != '' OR decode_error != '' OR exif_error != '')", scanPassID).
		Count(&errorCount).Error
	require.NoError(ta.t, err)

	assert.Equal(ta.t, int64(0), errorCount,
		"No images should have processing errors")
}

// AssertDatabaseSchema verifies that required database tables and views exist
func (ta *TestAssertions) AssertDatabaseSchema() {
	// Check tables exist
	tables := []string{"scan_passes", "image_files", "potential_matches"}
	for _, table := range tables {
		assert.True(ta.t, ta.db.Migrator().HasTable(table),
			"Table %s should exist", table)
	}

	// Check that hash_distance_view exists by querying it
	var count int64
	err := ta.db.Raw("SELECT COUNT(*) FROM hash_distance_view LIMIT 1").Scan(&count).Error
	assert.NoError(ta.t, err, "hash_distance_view should be queryable")
}

// AssertMatchConfidence verifies that matches have reasonable confidence scores
func (ta *TestAssertions) AssertMatchConfidence(scanPassID uint, minConfidence int) {
	var matches []models.PotentialMatch
	err := ta.db.Where("scan_pass_id = ?", scanPassID).Find(&matches).Error
	require.NoError(ta.t, err)

	for _, match := range matches {
		assert.GreaterOrEqual(ta.t, match.Confidence, minConfidence,
			"Match between images %d and %d should have confidence >= %d, got %d",
			match.Target, match.Match, minConfidence, match.Confidence)
	}
}

// AssertPerformance verifies that operations complete within reasonable time limits
func (ta *TestAssertions) AssertPerformance(operation string, duration time.Duration, maxDuration time.Duration) {
	assert.LessOrEqual(ta.t, duration, maxDuration,
		"Operation '%s' took %v, which exceeds maximum allowed time of %v",
		operation, duration, maxDuration)
}

// AssertHashDistribution verifies that image hashes are distributed (not all the same)
func (ta *TestAssertions) AssertHashDistribution(scanPassID uint) {
	var hashes []string
	err := ta.db.Model(&models.ImageFile{}).
		Where("scan_pass_id = ?", scanPassID).
		Pluck("image_hash", &hashes).Error
	require.NoError(ta.t, err)

	if len(hashes) <= 1 {
		return // Can't check distribution with 0 or 1 hash
	}

	// Count unique hashes
	uniqueHashes := make(map[string]bool)
	for _, hash := range hashes {
		if hash != "" && hash != "0" {
			uniqueHashes[hash] = true
		}
	}

	// Should have more than one unique hash for different images
	assert.Greater(ta.t, len(uniqueHashes), 1,
		"Should have multiple unique hashes, found only %d unique values out of %d total",
		len(uniqueHashes), len(hashes))
}

// AssertExactDuplicates verifies that exact duplicates have distance 0
func (ta *TestAssertions) AssertExactDuplicates(scanPassID uint, expectedExactCount int) {
	var exactMatches []models.PotentialMatch
	err := ta.db.Where("scan_pass_id = ? AND distance = 0", scanPassID).
		Find(&exactMatches).Error
	require.NoError(ta.t, err)

	assert.Equal(ta.t, expectedExactCount, len(exactMatches),
		"Expected %d exact duplicates (distance=0), found %d",
		expectedExactCount, len(exactMatches))
}