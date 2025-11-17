package tasks

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageComparator_AdvancedConfidence_IdenticalImages(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetName:       "image.jpg",
		ComparisonName:   "image.jpg",
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.AdvancedConfidence(result)

	assert.Equal(t, uint(100), confidence.Confidence, "Identical images should have 100% confidence")
	assert.Equal(t, "identical", confidence.Recommendation)
	assert.Equal(t, 0, confidence.Breakdown.HashDistance)
	assert.Equal(t, 40, confidence.Breakdown.HashScore)
	assert.Equal(t, 1.0, confidence.Breakdown.SizeRatio)
	assert.Equal(t, 20, confidence.Breakdown.SizeScore)
}

func TestImageComparator_AdvancedConfidence_HashDistanceScoring(t *testing.T) {
	tests := []struct {
		name              string
		hashDistance      int
		expectedHashScore int
	}{
		{name: "distance 0", hashDistance: 0, expectedHashScore: 40},
		{name: "distance 1", hashDistance: 1, expectedHashScore: 35},
		{name: "distance 5", hashDistance: 5, expectedHashScore: 35},
		{name: "distance 6", hashDistance: 6, expectedHashScore: 25},
		{name: "distance 10", hashDistance: 10, expectedHashScore: 25},
		{name: "distance 11", hashDistance: 11, expectedHashScore: 15},
		{name: "distance 15", hashDistance: 15, expectedHashScore: 15},
		{name: "distance 16", hashDistance: 16, expectedHashScore: 5},
		{name: "distance 100", hashDistance: 100, expectedHashScore: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)

			result := DistanceResult{
				AbsDistance:      int64(tt.hashDistance),
				TargetSize:       1024,
				ComparisonSize:   1024,
				TargetWidth:      intPtr(800),
				TargetHeight:     intPtr(600),
				ComparisonWidth:  intPtr(800),
				ComparisonHeight: intPtr(600),
			}

			confidence := comparator.AdvancedConfidence(result)

			assert.Equal(t, tt.expectedHashScore, confidence.Breakdown.HashScore,
				"Hash score mismatch for distance %d", tt.hashDistance)
		})
	}
}

func TestImageComparator_AdvancedConfidence_SizeRatioScoring(t *testing.T) {
	tests := []struct {
		name              string
		targetSize        int64
		comparisonSize    int64
		expectedSizeScore int
		expectedRatio     float64
	}{
		{name: "identical sizes", targetSize: 1024, comparisonSize: 1024, expectedSizeScore: 20, expectedRatio: 1.0},
		{name: "95% ratio", targetSize: 1024, comparisonSize: 973, expectedSizeScore: 20, expectedRatio: 0.95},
		{name: "85% ratio", targetSize: 1024, comparisonSize: 870, expectedSizeScore: 15, expectedRatio: 0.85},
		{name: "70% ratio", targetSize: 1024, comparisonSize: 716, expectedSizeScore: 10, expectedRatio: 0.70},
		{name: "50% ratio", targetSize: 1024, comparisonSize: 512, expectedSizeScore: 5, expectedRatio: 0.50},
		{name: "30% ratio", targetSize: 1024, comparisonSize: 307, expectedSizeScore: 0, expectedRatio: 0.30},
		{name: "target smaller", targetSize: 512, comparisonSize: 1024, expectedSizeScore: 5, expectedRatio: 0.50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)

			result := DistanceResult{
				AbsDistance:      0,
				TargetSize:       tt.targetSize,
				ComparisonSize:   tt.comparisonSize,
				TargetWidth:      intPtr(800),
				TargetHeight:     intPtr(600),
				ComparisonWidth:  intPtr(800),
				ComparisonHeight: intPtr(600),
			}

			confidence := comparator.AdvancedConfidence(result)

			assert.Equal(t, tt.expectedSizeScore, confidence.Breakdown.SizeScore)
			assert.InDelta(t, tt.expectedRatio, confidence.Breakdown.SizeRatio, 0.01)
		})
	}
}

func TestImageComparator_AdvancedConfidence_DimensionRatioScoring(t *testing.T) {
	tests := []struct {
		name                   string
		targetWidth            int
		targetHeight           int
		comparisonWidth        int
		comparisonHeight       int
		expectedDimensionScore int
	}{
		{
			name:                   "identical dimensions",
			targetWidth:            800,
			targetHeight:           600,
			comparisonWidth:        800,
			comparisonHeight:       600,
			expectedDimensionScore: 20,
		},
		{
			name:                   "95% pixel ratio",
			targetWidth:            800,
			targetHeight:           600,
			comparisonWidth:        775,
			comparisonHeight:       582,
			expectedDimensionScore: 20,
		},
		{
			name:                   "different aspect ratio",
			targetWidth:            800,
			targetHeight:           600,
			comparisonWidth:        600,
			comparisonHeight:       800,
			expectedDimensionScore: 20,
		},
		{
			name:                   "half resolution",
			targetWidth:            800,
			targetHeight:           600,
			comparisonWidth:        400,
			comparisonHeight:       300,
			expectedDimensionScore: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)

			result := DistanceResult{
				AbsDistance:      0,
				TargetSize:       1024,
				ComparisonSize:   1024,
				TargetWidth:      &tt.targetWidth,
				TargetHeight:     &tt.targetHeight,
				ComparisonWidth:  &tt.comparisonWidth,
				ComparisonHeight: &tt.comparisonHeight,
			}

			confidence := comparator.AdvancedConfidence(result)

			assert.Equal(t, tt.expectedDimensionScore, confidence.Breakdown.DimensionScore)
		})
	}
}

func TestImageComparator_AdvancedConfidence_NameSimilarity(t *testing.T) {
	tests := []struct {
		name              string
		targetName        string
		comparisonName    string
		expectedNameScore int
		expectedSimilarity float64
	}{
		{
			name:               "identical names",
			targetName:         "image.jpg",
			comparisonName:     "image.jpg",
			expectedNameScore:  5,
			expectedSimilarity: 1.0,
		},
		{
			name:               "substring match",
			targetName:         "vacation_photo.jpg",
			comparisonName:     "vacation.jpg",
			expectedNameScore:  4,
			expectedSimilarity: 0.8,
		},
		{
			name:               "different names",
			targetName:         "photo1.jpg",
			comparisonName:     "photo2.jpg",
			expectedNameScore:  0,
			expectedSimilarity: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, cleanup := setupTestDB(t)
			defer cleanup()

			comparator := createTestImageComparator(db)

			result := DistanceResult{
				AbsDistance:      0,
				TargetSize:       1024,
				ComparisonSize:   1024,
				TargetName:       tt.targetName,
				ComparisonName:   tt.comparisonName,
				TargetWidth:      intPtr(800),
				TargetHeight:     intPtr(600),
				ComparisonWidth:  intPtr(800),
				ComparisonHeight: intPtr(600),
			}

			confidence := comparator.AdvancedConfidence(result)

			assert.Equal(t, tt.expectedNameScore, confidence.Breakdown.NameScore)
			assert.Equal(t, tt.expectedSimilarity, confidence.Breakdown.NameSimilarity)
		})
	}
}

func TestImageComparator_AdvancedConfidence_Recommendation_KeepTarget(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Target is larger
	result := DistanceResult{
		AbsDistance:      5,
		TargetSize:       2048,
		ComparisonSize:   1024,
		TargetWidth:      intPtr(1600),
		TargetHeight:     intPtr(1200),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.AdvancedConfidence(result)

	assert.Equal(t, "keep_target", confidence.Recommendation)
}

func TestImageComparator_AdvancedConfidence_Recommendation_KeepMatch(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Comparison is larger
	result := DistanceResult{
		AbsDistance:      5,
		TargetSize:       1024,
		ComparisonSize:   2048,
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(1600),
		ComparisonHeight: intPtr(1200),
	}

	confidence := comparator.AdvancedConfidence(result)

	assert.Equal(t, "keep_match", confidence.Recommendation)
}

func TestImageComparator_AdvancedConfidence_Recommendation_ManualReview(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Images are different enough to require manual review
	result := DistanceResult{
		AbsDistance:      15,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.AdvancedConfidence(result)

	assert.Equal(t, "manual_review", confidence.Recommendation)
}

func TestImageComparator_AdvancedConfidence_NullDimensions(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	// Test with nil dimensions
	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetWidth:      nil,
		TargetHeight:     nil,
		ComparisonWidth:  nil,
		ComparisonHeight: nil,
	}

	confidence := comparator.AdvancedConfidence(result)

	// Should handle nil dimensions gracefully
	assert.Equal(t, 0, confidence.Breakdown.DimensionScore)
	assert.Equal(t, 0.0, confidence.Breakdown.DimensionRatio)
	assert.Greater(t, confidence.Confidence, uint(0), "Should still have confidence from hash and size")
}

func TestImageComparator_AdvancedConfidence_TotalScore(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetName:       "image.jpg",
		ComparisonName:   "image.jpg",
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.AdvancedConfidence(result)

	// Total score should be sum of all components
	totalScore := confidence.Breakdown.HashScore +
		confidence.Breakdown.SizeScore +
		confidence.Breakdown.DimensionScore +
		confidence.Breakdown.PixelScore +
		confidence.Breakdown.NameScore

	assert.Equal(t, uint(totalScore), confidence.Confidence)
	assert.Equal(t, 100, totalScore, "Perfect match should score 100")
}

func TestImageComparator_AdvancedConfidence_ScoreWeights(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	comparator := createTestImageComparator(db)

	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1024,
		ComparisonSize:   1024,
		TargetName:       "image.jpg",
		ComparisonName:   "image.jpg",
		TargetWidth:      intPtr(800),
		TargetHeight:     intPtr(600),
		ComparisonWidth:  intPtr(800),
		ComparisonHeight: intPtr(600),
	}

	confidence := comparator.AdvancedConfidence(result)

	// Verify score weights (as per documentation)
	assert.LessOrEqual(t, confidence.Breakdown.HashScore, 40, "Hash score max 40%")
	assert.LessOrEqual(t, confidence.Breakdown.SizeScore, 20, "Size score max 20%")
	assert.LessOrEqual(t, confidence.Breakdown.DimensionScore, 20, "Dimension score max 20%")
	assert.LessOrEqual(t, confidence.Breakdown.PixelScore, 15, "Pixel score max 15%")
	assert.LessOrEqual(t, confidence.Breakdown.NameScore, 5, "Name score max 5%")
}
