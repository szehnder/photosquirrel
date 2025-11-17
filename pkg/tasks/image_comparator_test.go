package tasks

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
)

func TestImageComparator_ProcessTask(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image1, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	image2, err := createTestImageWithHash(db, scanPass.ID, "1005", 1024, 800, 600)
	require.NoError(t, err)

	// Create task
	hash := decimal.NewFromInt(1000)
	task, err := NewImageComparisonTask(image1.ID, scanPass.ID, hash, 1)
	require.NoError(t, err)

	// Process task
	err = comparator.ProcessTask(context.Background(), task)
	require.NoError(t, err)

	// Verify potential match was created
	var matches []models.PotentialMatch
	err = db.Find(&matches).Error
	require.NoError(t, err)
	assert.Len(t, matches, 1)

	// Verify match details
	assert.Equal(t, int64(image1.ID), matches[0].Target)
	assert.Equal(t, int64(image2.ID), matches[0].Match)
	assert.Greater(t, matches[0].Confidence, uint(0))
}

func TestImageComparator_ProcessTask_InvalidPayload(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create task with invalid payload
	task := asynq.NewTask(TypeImageCompare, []byte("invalid json"))

	// Process task should fail
	err := comparator.ProcessTask(context.Background(), task)
	assert.Error(t, err)
}

func TestImageComparator_ImageComparisonHandler_SimilarHashes(t *testing.T) {
	tests := []struct {
		name          string
		hash1         string
		hash2         string
		distance      int64
		expectMatch   bool
		distThreshold int
	}{
		{
			name:          "identical hashes",
			hash1:         "1000",
			hash2:         "1000",
			distance:      0,
			expectMatch:   true,
			distThreshold: 10,
		},
		{
			name:          "similar hashes within threshold",
			hash1:         "1000",
			hash2:         "1005",
			distance:      5,
			expectMatch:   true,
			distThreshold: 10,
		},
		{
			name:          "different hashes at threshold boundary",
			hash1:         "1000",
			hash2:         "1010",
			distance:      10,
			expectMatch:   true,
			distThreshold: 10,
		},
		{
			name:          "different hashes beyond threshold",
			hash1:         "1000",
			hash2:         "1050",
			distance:      50,
			expectMatch:   false,
			distThreshold: 10,
		},
		{
			name:          "very different hashes",
			hash1:         "1000",
			hash2:         "9999",
			distance:      8999,
			expectMatch:   false,
			distThreshold: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)
			comparator.Conf.DistanceThreshold = tt.distThreshold

			// Create test data
			scanPass, err := createTestScanPass(db)
			require.NoError(t, err)

			image1, err := createTestImageWithHash(db, scanPass.ID, tt.hash1, 1024, 800, 600)
			require.NoError(t, err)

			image2, err := createTestImageWithHash(db, scanPass.ID, tt.hash2, 1024, 800, 600)
			require.NoError(t, err)

			// Create payload
			hash, _ := decimal.NewFromString(tt.hash1)
			payload := ImageComparePayload{
				ImageFileId: image1.ID,
				ScanPassId:  scanPass.ID,
				ImageHash:   hash,
				HashKind:    1,
			}

			// Execute handler
			err = comparator.ImageComparisonHandler(payload)
			require.NoError(t, err)

			// Verify results
			var matches []models.PotentialMatch
			db.Find(&matches)

			if tt.expectMatch {
				assert.Len(t, matches, 1, "Expected to find a match")
				if len(matches) > 0 {
					assert.Greater(t, matches[0].Confidence, uint(0))
				}
			} else {
				assert.Len(t, matches, 0, "Expected no matches")
			}
		})
	}
}

func TestImageComparator_ImageComparisonHandler_NoOtherImages(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create test data with only one image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	// Create payload
	hash := decimal.NewFromInt(1000)
	payload := ImageComparePayload{
		ImageFileId: image.ID,
		ScanPassId:  scanPass.ID,
		ImageHash:   hash,
		HashKind:    1,
	}

	// Execute handler
	err = comparator.ImageComparisonHandler(payload)
	require.NoError(t, err)

	// Verify no matches created (can't match with itself)
	var matches []models.PotentialMatch
	db.Find(&matches)
	assert.Len(t, matches, 0)
}

func TestImageComparator_ImageComparisonHandler_MultipleMatches(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)
	comparator.Conf.DistanceThreshold = 20

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Create target image
	target, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	// Create multiple similar images
	_, err = createTestImageWithHash(db, scanPass.ID, "1005", 1024, 800, 600)
	require.NoError(t, err)

	_, err = createTestImageWithHash(db, scanPass.ID, "1010", 1024, 800, 600)
	require.NoError(t, err)

	_, err = createTestImageWithHash(db, scanPass.ID, "1015", 1024, 800, 600)
	require.NoError(t, err)

	// Create payload
	hash := decimal.NewFromInt(1000)
	payload := ImageComparePayload{
		ImageFileId: target.ID,
		ScanPassId:  scanPass.ID,
		ImageHash:   hash,
		HashKind:    1,
	}

	// Execute handler
	err = comparator.ImageComparisonHandler(payload)
	require.NoError(t, err)

	// Verify multiple matches were created
	var matches []models.PotentialMatch
	db.Find(&matches)
	assert.Len(t, matches, 3, "Should find 3 matches")
}

func TestImageComparator_updateScanProgress(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	// Set processed count to trigger progress update
	comparator.processedCount = 50

	// Update progress
	comparator.updateScanProgress(scanPass.ID, image.ID)

	// Verify scan pass was updated
	var updatedScan models.ScanPass
	err = db.First(&updatedScan, scanPass.ID).Error
	require.NoError(t, err)
	assert.Contains(t, updatedScan.CurrentStep, "Comparing images")
	assert.Contains(t, updatedScan.CurrentStep, "50")
}

func TestImageComparator_Confidence_Legacy(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.Confidence(result)
	assert.Equal(t, uint(100), confidence)
}

func TestImageComparator_ConfidenceFromDistance(t *testing.T) {
	tests := []struct {
		name               string
		distance           int64
		threshold          int
		expectedConfidence uint
	}{
		{
			name:               "exact match",
			distance:           0,
			threshold:          10,
			expectedConfidence: 5,
		},
		{
			name:               "within half threshold",
			distance:           4,
			threshold:          10,
			expectedConfidence: 2,
		},
		{
			name:               "at half threshold",
			distance:           5,
			threshold:          10,
			expectedConfidence: 2,
		},
		{
			name:               "beyond half threshold",
			distance:           10,
			threshold:          10,
			expectedConfidence: 1,
		},
		{
			name:               "far beyond threshold",
			distance:           100,
			threshold:          10,
			expectedConfidence: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)
			comparator.Conf.DistanceThreshold = tt.threshold

			confidence := comparator.ConfidenceFromDistance(tt.distance)
			assert.Equal(t, tt.expectedConfidence, confidence)
		})
	}
}

func TestImageComparator_MatchDetailsJSON(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Create test data
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image1, err := createTestImageWithHash(db, scanPass.ID, "1000", 1024, 800, 600)
	require.NoError(t, err)

	image2, err := createTestImageWithHash(db, scanPass.ID, "1005", 1024, 800, 600)
	require.NoError(t, err)

	// Execute handler
	hash := decimal.NewFromInt(1000)
	payload := ImageComparePayload{
		ImageFileId: image1.ID,
		ScanPassId:  scanPass.ID,
		ImageHash:   hash,
		HashKind:    1,
	}

	err = comparator.ImageComparisonHandler(payload)
	require.NoError(t, err)

	// Verify match details JSON
	var matches []models.PotentialMatch
	db.Find(&matches)
	require.Len(t, matches, 1)

	var matchDetails map[string]interface{}
	err = json.Unmarshal(matches[0].MatchDetails, &matchDetails)
	require.NoError(t, err)

	// Verify required fields in match details
	assert.Contains(t, matchDetails, "confidence")
	assert.Contains(t, matchDetails, "recommendation")
	assert.Contains(t, matchDetails, "breakdown")
	assert.Contains(t, matchDetails, "hash_distance")
}
