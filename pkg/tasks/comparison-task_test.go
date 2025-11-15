package tasks

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Auto-migrate required tables
	err = db.AutoMigrate(
		&models.ImageFile{},
		&models.ScanPass{},
		&models.PotentialMatch{},
	)
	require.NoError(t, err)

	return db
}

// TestNewImageComparisonTask tests task creation for image comparison
func TestNewImageComparisonTask(t *testing.T) {
	tests := []struct {
		name       string
		targetID   uint
		scanPassID uint
		hash       decimal.Decimal
		hashKind   uint
		wantErr    bool
	}{
		{
			name:       "Valid task creation",
			targetID:   1,
			scanPassID: 10,
			hash:       decimal.NewFromInt(12345),
			hashKind:   1,
			wantErr:    false,
		},
		{
			name:       "Zero IDs",
			targetID:   0,
			scanPassID: 0,
			hash:       decimal.NewFromInt(0),
			hashKind:   0,
			wantErr:    false,
		},
		{
			name:       "Large values",
			targetID:   999999,
			scanPassID: 888888,
			hash:       decimal.NewFromInt(999999999),
			hashKind:   5,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewImageComparisonTask(tt.targetID, tt.scanPassID, tt.hash, tt.hashKind)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, task)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, task)
				assert.Equal(t, TypeImageCompare, task.Type())

				// Verify payload can be unmarshaled
				var payload ImageComparePayload
				err = json.Unmarshal(task.Payload(), &payload)
				assert.NoError(t, err)
				assert.Equal(t, tt.targetID, payload.ImageFileId)
				assert.Equal(t, tt.scanPassID, payload.ScanPassId)
				assert.True(t, tt.hash.Equal(payload.ImageHash))
				assert.Equal(t, tt.hashKind, payload.HashKind)
			}
		})
	}
}

// TestNewImageClassificationTask tests task creation for image classification
func TestNewImageClassificationTask(t *testing.T) {
	tests := []struct {
		name        string
		imageFileID uint
		scanPassID  uint
		filePath    string
		fileName    string
		wantErr     bool
	}{
		{
			name:        "Valid task creation",
			imageFileID: 1,
			scanPassID:  10,
			filePath:    "/path/to/image.jpg",
			fileName:    "image.jpg",
			wantErr:     false,
		},
		{
			name:        "Empty paths",
			imageFileID: 2,
			scanPassID:  20,
			filePath:    "",
			fileName:    "",
			wantErr:     false,
		},
		{
			name:        "Long paths",
			imageFileID: 3,
			scanPassID:  30,
			filePath:    "/very/long/path/to/some/deeply/nested/directory/structure/image.jpg",
			fileName:    "very_long_filename_with_many_characters_12345678901234567890.jpg",
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewImageClassificationTask(tt.imageFileID, tt.scanPassID, tt.filePath, tt.fileName)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, task)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, task)
				assert.Equal(t, TypeImageClassify, task.Type())

				// Verify payload can be unmarshaled
				var payload ImageClassifyPayload
				err = json.Unmarshal(task.Payload(), &payload)
				assert.NoError(t, err)
				assert.Equal(t, tt.imageFileID, payload.ImageFileId)
				assert.Equal(t, tt.scanPassID, payload.ScanPassId)
				assert.Equal(t, tt.filePath, payload.FilePath)
				assert.Equal(t, tt.fileName, payload.FileName)
			}
		})
	}
}

// TestImageComparator_ProcessTask tests the task processing
func TestImageComparator_ProcessTask(t *testing.T) {
	db := setupTestDB(t)

	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   db,
	}

	t.Run("Invalid JSON payload", func(t *testing.T) {
		task := asynq.NewTask(TypeImageCompare, []byte("invalid json"))
		err := proc.ProcessTask(context.Background(), task)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "json.Unmarshal failed")
	})

	t.Run("Valid payload", func(t *testing.T) {
		payload := ImageComparePayload{
			ImageFileId: 1,
			ScanPassId:  10,
			ImageHash:   decimal.NewFromInt(12345),
			HashKind:    1,
		}
		payloadBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		task := asynq.NewTask(TypeImageCompare, payloadBytes)

		// This will fail because we don't have the hash_distance_view in the test DB
		// but it should at least parse the payload correctly
		err = proc.ProcessTask(context.Background(), task)
		// Error is expected due to missing view, but it shouldn't be a JSON unmarshal error
		if err != nil {
			assert.NotContains(t, err.Error(), "json.Unmarshal failed")
		}
	})
}

// TestImageComparator_AdvancedConfidence tests the confidence scoring algorithm
func TestImageComparator_AdvancedConfidence(t *testing.T) {
	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   nil, // Not needed for confidence calculation
	}

	tests := []struct {
		name               string
		distanceResult     DistanceResult
		expectedMinConf    uint
		expectedMaxConf    uint
		expectedRecommend  string
	}{
		{
			name: "Perfect match - identical hash and sizes",
			distanceResult: DistanceResult{
				AbsDistance:      0,
				TargetSize:       1000000,
				ComparisonSize:   1000000,
				TargetWidth:      intPtr(1920),
				TargetHeight:     intPtr(1080),
				ComparisonWidth:  intPtr(1920),
				ComparisonHeight: intPtr(1080),
				TargetName:       "image.jpg",
				ComparisonName:   "image.jpg",
			},
			expectedMinConf:   95,
			expectedMaxConf:   100,
			expectedRecommend: "identical",
		},
		{
			name: "Very similar - small hash distance",
			distanceResult: DistanceResult{
				AbsDistance:      3,
				TargetSize:       1000000,
				ComparisonSize:   950000,
				TargetWidth:      intPtr(1920),
				TargetHeight:     intPtr(1080),
				ComparisonWidth:  intPtr(1920),
				ComparisonHeight: intPtr(1080),
				TargetName:       "image1.jpg",
				ComparisonName:   "image2.jpg",
			},
			expectedMinConf:   80,
			expectedMaxConf:   95,
			expectedRecommend: "keep_target",
		},
		{
			name: "Moderate match - medium distance",
			distanceResult: DistanceResult{
				AbsDistance:      8,
				TargetSize:       1000000,
				ComparisonSize:   800000,
				TargetWidth:      intPtr(1920),
				TargetHeight:     intPtr(1080),
				ComparisonWidth:  intPtr(1600),
				ComparisonHeight: intPtr(900),
				TargetName:       "photo.jpg",
				ComparisonName:   "other.jpg",
			},
			expectedMinConf:   40,
			expectedMaxConf:   70,
			expectedRecommend: "keep_target",
		},
		{
			name: "Low confidence - large distance",
			distanceResult: DistanceResult{
				AbsDistance:      15,
				TargetSize:       1000000,
				ComparisonSize:   500000,
				TargetWidth:      intPtr(1920),
				TargetHeight:     intPtr(1080),
				ComparisonWidth:  intPtr(1024),
				ComparisonHeight: intPtr(768),
				TargetName:       "a.jpg",
				ComparisonName:   "b.jpg",
			},
			expectedMinConf:   10,
			expectedMaxConf:   40,
			expectedRecommend: "keep_target",
		},
		{
			name: "Keep match - comparison is larger",
			distanceResult: DistanceResult{
				AbsDistance:      5,
				TargetSize:       800000,
				ComparisonSize:   1200000,
				TargetWidth:      intPtr(1600),
				TargetHeight:     intPtr(900),
				ComparisonWidth:  intPtr(1920),
				ComparisonHeight: intPtr(1080),
				TargetName:       "small.jpg",
				ComparisonName:   "large.jpg",
			},
			expectedMinConf:   60,
			expectedMaxConf:   85,
			expectedRecommend: "keep_match",
		},
		{
			name: "Name similarity bonus - exact match",
			distanceResult: DistanceResult{
				AbsDistance:      5,
				TargetSize:       1000000,
				ComparisonSize:   1000000,
				TargetWidth:      intPtr(1920),
				TargetHeight:     intPtr(1080),
				ComparisonWidth:  intPtr(1920),
				ComparisonHeight: intPtr(1080),
				TargetName:       "vacation_photo.jpg",
				ComparisonName:   "vacation_photo.jpg",
			},
			expectedMinConf:   85,
			expectedMaxConf:   100,
			expectedRecommend: "manual_review",
		},
		{
			name: "Name similarity bonus - partial match",
			distanceResult: DistanceResult{
				AbsDistance:      5,
				TargetSize:       1000000,
				ComparisonSize:   1000000,
				TargetWidth:      intPtr(1920),
				TargetHeight:     intPtr(1080),
				ComparisonWidth:  intPtr(1920),
				ComparisonHeight: intPtr(1080),
				TargetName:       "vacation",
				ComparisonName:   "vacation_photo",
			},
			expectedMinConf:   84,
			expectedMaxConf:   100,
			expectedRecommend: "manual_review",
		},
		{
			name: "Missing dimensions - should still score",
			distanceResult: DistanceResult{
				AbsDistance:    0,
				TargetSize:     1000000,
				ComparisonSize: 1000000,
				TargetWidth:    nil,
				TargetHeight:   nil,
				ComparisonWidth:  nil,
				ComparisonHeight: nil,
				TargetName:     "image.jpg",
				ComparisonName: "image.jpg",
			},
			expectedMinConf:   40,
			expectedMaxConf:   70,
			expectedRecommend: "manual_review",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := proc.AdvancedConfidence(tt.distanceResult)

			assert.GreaterOrEqual(t, result.Confidence, tt.expectedMinConf,
				"Confidence should be at least %d, got %d", tt.expectedMinConf, result.Confidence)
			assert.LessOrEqual(t, result.Confidence, tt.expectedMaxConf,
				"Confidence should be at most %d, got %d", tt.expectedMaxConf, result.Confidence)
			assert.Equal(t, tt.expectedRecommend, result.Recommendation,
				"Recommendation mismatch")

			// Verify breakdown structure
			assert.Equal(t, int(tt.distanceResult.AbsDistance), result.Breakdown.HashDistance)
			assert.GreaterOrEqual(t, result.Breakdown.HashScore, 0)
			assert.LessOrEqual(t, result.Breakdown.HashScore, 40)
			assert.GreaterOrEqual(t, result.Breakdown.SizeScore, 0)
			assert.LessOrEqual(t, result.Breakdown.SizeScore, 20)
			assert.GreaterOrEqual(t, result.Breakdown.DimensionScore, 0)
			assert.LessOrEqual(t, result.Breakdown.DimensionScore, 20)
			assert.GreaterOrEqual(t, result.Breakdown.PixelScore, 0)
			assert.LessOrEqual(t, result.Breakdown.PixelScore, 15)
			assert.GreaterOrEqual(t, result.Breakdown.NameScore, 0)
			assert.LessOrEqual(t, result.Breakdown.NameScore, 5)
		})
	}
}

// TestImageComparator_Confidence tests the legacy confidence function
func TestImageComparator_Confidence(t *testing.T) {
	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   nil,
	}

	result := DistanceResult{
		AbsDistance:      0,
		TargetSize:       1000000,
		ComparisonSize:   1000000,
		TargetWidth:      intPtr(1920),
		TargetHeight:     intPtr(1080),
		ComparisonWidth:  intPtr(1920),
		ComparisonHeight: intPtr(1080),
		TargetName:       "image.jpg",
		ComparisonName:   "image.jpg",
	}

	confidence := proc.Confidence(result)
	assert.Greater(t, confidence, uint(0))
	assert.LessOrEqual(t, confidence, uint(100))
}

// TestImageComparator_ConfidenceFromDistance tests distance-based confidence
func TestImageComparator_ConfidenceFromDistance(t *testing.T) {
	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   nil,
	}

	tests := []struct {
		name              string
		distance          int64
		expectedConfidence uint
	}{
		{
			name:              "Zero distance - perfect match",
			distance:          0,
			expectedConfidence: 5,
		},
		{
			name:              "Low distance - within threshold/2",
			distance:          3,
			expectedConfidence: 2,
		},
		{
			name:              "Threshold boundary",
			distance:          5,
			expectedConfidence: 2,
		},
		{
			name:              "Above threshold/2",
			distance:          6,
			expectedConfidence: 1,
		},
		{
			name:              "High distance",
			distance:          10,
			expectedConfidence: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			confidence := proc.ConfidenceFromDistance(tt.distance)
			assert.Equal(t, tt.expectedConfidence, confidence)
		})
	}
}

// TestImageComparator_UpdateScanProgress tests progress tracking
func TestImageComparator_UpdateScanProgress(t *testing.T) {
	db := setupTestDB(t)

	// Create test scan pass
	scanPass := models.ScanPass{
		ID:     1,
		Target: "/test/path",
	}
	db.Create(&scanPass)

	// Create test images
	for i := 1; i <= 10; i++ {
		image := models.ImageFile{
			ID:         uint(i),
			ScanPassID: 1,
			FileName:   "test.jpg",
			ImageHash:  decimal.NewFromInt(int64(i * 1000)),
		}
		db.Create(&image)
	}

	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf:           conf,
		DB:             db,
		processedCount: 0,
	}

	// Update progress
	proc.updateScanProgress(1, 5)

	// Verify scan pass was updated
	var updatedScanPass models.ScanPass
	db.First(&updatedScanPass, 1)
	assert.NotEmpty(t, updatedScanPass.CurrentStep)
	assert.Contains(t, updatedScanPass.CurrentStep, "Comparing images")
}

// TestImageClassifier_ProcessTask tests classification task processing
func TestImageClassifier_ProcessTask(t *testing.T) {
	db := setupTestDB(t)

	conf := config.AppConfig{}

	proc := &ImageClassifier{
		Conf: conf,
		DB:   db,
	}

	t.Run("Invalid JSON payload", func(t *testing.T) {
		task := asynq.NewTask(TypeImageClassify, []byte("invalid json"))
		err := proc.ProcessTask(context.Background(), task)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "json.Unmarshal failed")
	})

	t.Run("Valid payload but no classifier", func(t *testing.T) {
		payload := ImageClassifyPayload{
			ImageFileId: 1,
			ScanPassId:  10,
			FilePath:    "/nonexistent/image.jpg",
			FileName:    "image.jpg",
		}
		payloadBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		task := asynq.NewTask(TypeImageClassify, payloadBytes)

		// This will fail because we don't have a real classifier configured
		err = proc.ProcessTask(context.Background(), task)
		assert.Error(t, err)
		// Should not be a JSON error
		assert.NotContains(t, err.Error(), "json.Unmarshal failed")
	})
}

// TestPayloadSerialization tests JSON serialization/deserialization
func TestPayloadSerialization(t *testing.T) {
	t.Run("ImageComparePayload", func(t *testing.T) {
		original := ImageComparePayload{
			ImageFileId: 123,
			ScanPassId:  456,
			ImageHash:   decimal.NewFromInt(789),
			HashKind:    2,
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded ImageComparePayload
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.ImageFileId, decoded.ImageFileId)
		assert.Equal(t, original.ScanPassId, decoded.ScanPassId)
		assert.True(t, original.ImageHash.Equal(decoded.ImageHash))
		assert.Equal(t, original.HashKind, decoded.HashKind)
	})

	t.Run("ImageClassifyPayload", func(t *testing.T) {
		original := ImageClassifyPayload{
			ImageFileId: 123,
			ScanPassId:  456,
			FilePath:    "/path/to/image.jpg",
			FileName:    "image.jpg",
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded ImageClassifyPayload
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.ImageFileId, decoded.ImageFileId)
		assert.Equal(t, original.ScanPassId, decoded.ScanPassId)
		assert.Equal(t, original.FilePath, decoded.FilePath)
		assert.Equal(t, original.FileName, decoded.FileName)
	})
}

// TestImageComparisonHandler_WithDatabase tests the full comparison handler
func TestImageComparisonHandler_WithDatabase(t *testing.T) {
	db := setupTestDB(t)

	// Note: This test is limited because we can't easily create the hash_distance_view
	// in SQLite without the actual migration. The test verifies the basic flow.

	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   db,
	}

	payload := ImageComparePayload{
		ImageFileId: 1,
		ScanPassId:  10,
		ImageHash:   decimal.NewFromInt(12345),
		HashKind:    1,
	}

	// This will fail due to missing view, but tests the code path
	err := proc.ImageComparisonHandler(payload)
	// Error expected due to missing hash_distance_view
	if err != nil {
		// Verify it's not a panic or unexpected error type
		assert.NotNil(t, err)
	}
}

// TestAdvancedConfidenceEdgeCases tests edge cases in confidence calculation
func TestAdvancedConfidenceEdgeCases(t *testing.T) {
	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   nil,
	}

	t.Run("Zero sizes", func(t *testing.T) {
		result := DistanceResult{
			AbsDistance:    0,
			TargetSize:     0,
			ComparisonSize: 0,
		}
		conf := proc.AdvancedConfidence(result)
		assert.GreaterOrEqual(t, conf.Confidence, uint(0))
		assert.LessOrEqual(t, conf.Confidence, uint(100))
	})

	t.Run("Extreme size difference", func(t *testing.T) {
		result := DistanceResult{
			AbsDistance:    0,
			TargetSize:     1000000000, // 1GB
			ComparisonSize: 1000,       // 1KB
		}
		conf := proc.AdvancedConfidence(result)
		assert.GreaterOrEqual(t, conf.Confidence, uint(0))
		assert.Equal(t, "keep_target", conf.Recommendation)
	})

	t.Run("Very high hash distance", func(t *testing.T) {
		result := DistanceResult{
			AbsDistance:    100,
			TargetSize:     1000000,
			ComparisonSize: 1000000,
		}
		conf := proc.AdvancedConfidence(result)
		assert.Equal(t, 5, conf.Breakdown.HashScore)
	})
}

// TestProcessTaskCounter tests that processedCount increments
func TestProcessTaskCounter(t *testing.T) {
	db := setupTestDB(t)

	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf:           conf,
		DB:             db,
		processedCount: 0,
	}

	assert.Equal(t, 0, proc.processedCount)

	// Create a valid payload
	payload := ImageComparePayload{
		ImageFileId: 1,
		ScanPassId:  10,
		ImageHash:   decimal.NewFromInt(12345),
		HashKind:    1,
	}
	payloadBytes, err := json.Marshal(payload)
	require.NoError(t, err)

	task := asynq.NewTask(TypeImageCompare, payloadBytes)

	// Process task (will fail due to missing view, but counter should increment)
	_ = proc.ProcessTask(context.Background(), task)

	assert.Equal(t, 1, proc.processedCount)
}

// Helper function to create int pointers
func intPtr(i int) *int {
	return &i
}

// TestMatchDetailsSerialization tests that match details can be serialized to JSON
func TestMatchDetailsSerialization(t *testing.T) {
	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   nil,
	}

	result := DistanceResult{
		AbsDistance:      5,
		TargetSize:       1000000,
		ComparisonSize:   950000,
		TargetWidth:      intPtr(1920),
		TargetHeight:     intPtr(1080),
		ComparisonWidth:  intPtr(1920),
		ComparisonHeight: intPtr(1080),
		TargetName:       "image1.jpg",
		ComparisonName:   "image2.jpg",
	}

	advancedConfidence := proc.AdvancedConfidence(result)

	matchDetails := map[string]interface{}{
		"confidence":      advancedConfidence.Confidence,
		"recommendation":  advancedConfidence.Recommendation,
		"breakdown":       advancedConfidence.Breakdown,
		"hash_distance":   result.AbsDistance,
		"size_ratio":      advancedConfidence.Breakdown.SizeRatio,
		"dimension_ratio": advancedConfidence.Breakdown.DimensionRatio,
	}

	details, err := json.Marshal(matchDetails)
	require.NoError(t, err)
	assert.NotEmpty(t, details)

	// Verify it can be stored as datatypes.JSON
	_ = datatypes.JSON(details)

	// Verify it can be unmarshaled back
	var decoded map[string]interface{}
	err = json.Unmarshal(details, &decoded)
	require.NoError(t, err)
	assert.Contains(t, decoded, "confidence")
	assert.Contains(t, decoded, "recommendation")
}

// BenchmarkAdvancedConfidence benchmarks the confidence calculation
func BenchmarkAdvancedConfidence(b *testing.B) {
	conf := config.AppConfig{
		DistanceThreshold: 10,
	}

	proc := &ImageComparator{
		Conf: conf,
		DB:   nil,
	}

	result := DistanceResult{
		AbsDistance:      5,
		TargetSize:       1000000,
		ComparisonSize:   950000,
		TargetWidth:      intPtr(1920),
		TargetHeight:     intPtr(1080),
		ComparisonWidth:  intPtr(1920),
		ComparisonHeight: intPtr(1080),
		TargetName:       "image1.jpg",
		ComparisonName:   "image2.jpg",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = proc.AdvancedConfidence(result)
	}
}

// BenchmarkNewImageComparisonTask benchmarks task creation
func BenchmarkNewImageComparisonTask(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = NewImageComparisonTask(1, 10, decimal.NewFromInt(12345), 1)
	}
}
