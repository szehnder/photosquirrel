package tasks

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hibiken/asynq"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	image_classifier "github.com/szehnder/imagehoarder/pkg/image-classifier"
	"github.com/szehnder/imagehoarder/pkg/models"
	"golang.org/x/net/context"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// A list of task types.
const (
	TypeImageCompare  = "image:compare"
	TypeImageClassify = "image:classify"
)

type ImageComparePayload struct {
	ImageFileId uint
	ScanPassId  uint            // also passing this on the payload for convenience
	ImageHash   decimal.Decimal // also passing this on the payload for convenience
	HashKind    uint            // also passing this on the payload for convenience
}

type ImageClassifyPayload struct {
	ImageFileId uint
	ScanPassId  uint
	FilePath    string
	FileName    string
}

//----------------------------------------------
// Write a function NewXXXTask to create a task.
// A task consists of a type and a payload.
//----------------------------------------------

func NewImageComparisonTask(targetID uint, scanPassID uint, hash decimal.Decimal, hashKind uint) (*asynq.Task, error) {
	payload, err := json.Marshal(ImageComparePayload{
		ImageFileId: targetID,
		ScanPassId:  scanPassID,
		ImageHash:   hash,
		HashKind:    hashKind,
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeImageCompare, payload), nil
}

func NewImageClassificationTask(imageFileID uint, scanPassID uint, filePath string, fileName string) (*asynq.Task, error) {
	payload, err := json.Marshal(ImageClassifyPayload{
		ImageFileId: imageFileID,
		ScanPassId:  scanPassID,
		FilePath:    filePath,
		FileName:    fileName,
	})
	if err != nil {
		return nil, err
	}
	// Use dedicated classification queue
	return asynq.NewTask(TypeImageClassify, payload, asynq.Queue("classification")), nil
}

//---------------------------------------------------------------
// Write a function HandleXXXTask to handle the input task.
// Note that it satisfies the asynq.HandlerFunc interface.
//
// Handler doesn't need to be a function. You can define a type
// that satisfies asynq.Handler interface. See examples below.
//---------------------------------------------------------------

// ImageProcessor implements asynq.Handler interface.
type ImageComparator struct {
	Conf            config.AppConfig
	DB              *gorm.DB
	processedCount  int // Track number of tasks processed
}

func (proc *ImageComparator) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p ImageComparePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}

	// Update scan progress every 50 comparisons to avoid excessive DB writes
	proc.processedCount++
	if proc.processedCount % 50 == 0 {
		proc.updateScanProgress(p.ScanPassId, p.ImageFileId)
	}

	return proc.ImageComparisonHandler(p)
}

// updateScanProgress updates the scan pass's current step with comparison progress
func (proc *ImageComparator) updateScanProgress(scanPassID uint, currentImageID uint) {
	// Get the total number of images with hashes
	var totalImages int64
	proc.DB.Model(&models.ImageFile{}).
		Where("scan_pass_id = ? AND image_hash IS NOT NULL AND image_hash != ''", scanPassID).
		Count(&totalImages)

	// Use current image ID to estimate progress (images are processed sequentially)
	if totalImages > 0 {
		progressMsg := fmt.Sprintf("Comparing images for duplicates... (%d/%d images processed)",
			proc.processedCount, totalImages)
		proc.DB.Model(&models.ScanPass{}).
			Where("id = ?", scanPassID).
			Update("current_step", progressMsg)
	}
}

func (proc *ImageComparator) ImageComparisonHandler(p ImageComparePayload) error {
	//log.Printf("Finding Similar images to: src=%d", p.ImageFileId)
	var result []DistanceResult
	query := proc.DB.Raw("SELECT hash_distance_view.*,"+
		" Case When hash_distance_view.target <= hash_distance_view.comparison Then hash_distance_view.target Else hash_distance_view.comparison End as first,"+
		" Case When hash_distance_view.target <= hash_distance_view.comparison Then hash_distance_view.comparison Else hash_distance_view.target End as second"+
		" FROM hash_distance_view"+
		" WHERE target=? and abs_distance<=?",
		p.ImageFileId, proc.Conf.DistanceThreshold).Scan(&result)
	if query.Error != nil {
		return query.Error
	}
	if len(result) == 0 {
		//fmt.Println("No new (likely) duplicates found")
	} else {
		//fmt.Println("Potential Duplicates found")
		for _, r := range result {
			// Calculate advanced confidence
			advancedConfidence := proc.AdvancedConfidence(r)

			// Create detailed match information
			matchDetails := map[string]interface{}{
				"confidence":      advancedConfidence.Confidence,
				"recommendation":  advancedConfidence.Recommendation,
				"breakdown":       advancedConfidence.Breakdown,
				"hash_distance":   r.AbsDistance,
				"size_ratio":      advancedConfidence.Breakdown.SizeRatio,
				"dimension_ratio": advancedConfidence.Breakdown.DimensionRatio,
			}

			details, err := json.Marshal(matchDetails)
			if err != nil {
				return err
			}

			match := models.PotentialMatch{
				Target:       int64(r.First), // it will always insert the smaller id as target to remove duplicates
				Match:        int64(r.Second),
				MatchDetails: datatypes.JSON(details),
				Confidence:   advancedConfidence.Confidence,
			}
			if proc.DB.Clauses(clause.OnConflict{DoNothing: true}).Save(&match).Error != nil {
				return err
			}
		}
	}
	return nil
}

// AdvancedConfidenceResult contains the detailed confidence analysis
type AdvancedConfidenceResult struct {
	Confidence     uint   `json:"confidence"`
	Recommendation string `json:"recommendation"`
	Breakdown      struct {
		HashDistance   int     `json:"hash_distance"`
		HashScore      int     `json:"hash_score"`
		SizeRatio      float64 `json:"size_ratio"`
		SizeScore      int     `json:"size_score"`
		DimensionRatio float64 `json:"dimension_ratio"`
		DimensionScore int     `json:"dimension_score"`
		PixelRatio     float64 `json:"pixel_ratio"`
		PixelScore     int     `json:"pixel_score"`
		NameSimilarity float64 `json:"name_similarity"`
		NameScore      int     `json:"name_score"`
	} `json:"breakdown"`
}

func (proc *ImageComparator) AdvancedConfidence(comp DistanceResult) AdvancedConfidenceResult {
	result := AdvancedConfidenceResult{}

	// Calculate hash distance score (40% weight)
	hashDistance := int(comp.AbsDistance)
	result.Breakdown.HashDistance = hashDistance
	switch {
	case hashDistance == 0:
		result.Breakdown.HashScore = 40
	case hashDistance <= 5:
		result.Breakdown.HashScore = 35
	case hashDistance <= 10:
		result.Breakdown.HashScore = 25
	case hashDistance <= 15:
		result.Breakdown.HashScore = 15
	default:
		result.Breakdown.HashScore = 5
	}

	// Calculate size ratio score (20% weight)
	var sizeRatio float64
	if comp.TargetSize > 0 && comp.ComparisonSize > 0 {
		if comp.TargetSize > comp.ComparisonSize {
			sizeRatio = float64(comp.ComparisonSize) / float64(comp.TargetSize)
		} else {
			sizeRatio = float64(comp.TargetSize) / float64(comp.ComparisonSize)
		}
	}
	result.Breakdown.SizeRatio = sizeRatio
	switch {
	case sizeRatio >= 0.95:
		result.Breakdown.SizeScore = 20
	case sizeRatio >= 0.8:
		result.Breakdown.SizeScore = 15
	case sizeRatio >= 0.6:
		result.Breakdown.SizeScore = 10
	case sizeRatio >= 0.4:
		result.Breakdown.SizeScore = 5
	default:
		result.Breakdown.SizeScore = 0
	}

	// Calculate dimension ratio score (20% weight)
	var dimensionRatio float64
	if comp.TargetWidth != nil && comp.TargetHeight != nil &&
		comp.ComparisonWidth != nil && comp.ComparisonHeight != nil {
		targetPixels := *comp.TargetWidth * *comp.TargetHeight
		comparisonPixels := *comp.ComparisonWidth * *comp.ComparisonHeight
		if targetPixels > comparisonPixels {
			dimensionRatio = float64(comparisonPixels) / float64(targetPixels)
		} else {
			dimensionRatio = float64(targetPixels) / float64(comparisonPixels)
		}
	}
	result.Breakdown.DimensionRatio = dimensionRatio
	switch {
	case dimensionRatio >= 0.95:
		result.Breakdown.DimensionScore = 20
	case dimensionRatio >= 0.8:
		result.Breakdown.DimensionScore = 15
	case dimensionRatio >= 0.6:
		result.Breakdown.DimensionScore = 10
	case dimensionRatio >= 0.4:
		result.Breakdown.DimensionScore = 5
	default:
		result.Breakdown.DimensionScore = 0
	}

	// Calculate pixel ratio score (15% weight)
	result.Breakdown.PixelRatio = dimensionRatio // Same as dimension ratio for pixel count
	switch {
	case dimensionRatio >= 0.95:
		result.Breakdown.PixelScore = 15
	case dimensionRatio >= 0.8:
		result.Breakdown.PixelScore = 12
	case dimensionRatio >= 0.6:
		result.Breakdown.PixelScore = 8
	case dimensionRatio >= 0.4:
		result.Breakdown.PixelScore = 4
	default:
		result.Breakdown.PixelScore = 0
	}

	// Calculate name similarity score (5% weight)
	var nameSimilarity float64
	if comp.TargetName == comp.ComparisonName {
		nameSimilarity = 1.0
	} else if strings.Contains(strings.ToLower(comp.TargetName), strings.ToLower(comp.ComparisonName)) ||
		strings.Contains(strings.ToLower(comp.ComparisonName), strings.ToLower(comp.TargetName)) {
		nameSimilarity = 0.8
	}
	result.Breakdown.NameSimilarity = nameSimilarity
	result.Breakdown.NameScore = int(nameSimilarity * 5)

	// Calculate total confidence
	totalScore := result.Breakdown.HashScore + result.Breakdown.SizeScore +
		result.Breakdown.DimensionScore + result.Breakdown.PixelScore +
		result.Breakdown.NameScore
	result.Confidence = uint(totalScore)

	// Determine recommendation
	if hashDistance == 0 && sizeRatio >= 0.95 && dimensionRatio >= 0.95 {
		result.Recommendation = "identical"
	} else if comp.TargetSize > comp.ComparisonSize &&
		comp.TargetWidth != nil && comp.TargetHeight != nil &&
		comp.ComparisonWidth != nil && comp.ComparisonHeight != nil &&
		*comp.TargetWidth**comp.TargetHeight > *comp.ComparisonWidth**comp.ComparisonHeight {
		result.Recommendation = "keep_target"
	} else if comp.ComparisonSize > comp.TargetSize &&
		comp.TargetWidth != nil && comp.TargetHeight != nil &&
		comp.ComparisonWidth != nil && comp.ComparisonHeight != nil &&
		*comp.ComparisonWidth**comp.ComparisonHeight > *comp.TargetWidth**comp.TargetHeight {
		result.Recommendation = "keep_match"
	} else if comp.TargetSize > comp.ComparisonSize {
		result.Recommendation = "keep_target"
	} else if comp.ComparisonSize > comp.TargetSize {
		result.Recommendation = "keep_match"
	} else {
		result.Recommendation = "manual_review"
	}

	return result
}

// Legacy confidence function for backward compatibility
func (proc *ImageComparator) Confidence(comp DistanceResult) uint {
	advanced := proc.AdvancedConfidence(comp)
	return advanced.Confidence
}

func (proc *ImageComparator) ConfidenceFromDistance(distance int64) uint {
	switch {
	case distance == 0:
		return 5
	case distance <= int64(proc.Conf.DistanceThreshold)/2:
		return 2
	default:
		return 1
	}
}

type DistanceResult struct {
	ScanPassId       int
	Target           int64
	Comparison       int64
	Distance         int64
	AbsDistance      int64
	First            int64 // this is the sorted first of the two
	Second           int64 // this is the sorted pair of the target and comparison
	TargetSize       int64
	ComparisonSize   int64
	TargetName       string
	ComparisonName   string
	TargetWidth      *int
	ComparisonWidth  *int
	TargetHeight     *int
	ComparisonHeight *int
}

// ImageClassifier implements asynq.Handler interface for image classification tasks
type ImageClassifier struct {
	Conf config.AppConfig
	DB   *gorm.DB
}

func (proc *ImageClassifier) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p ImageClassifyPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	return proc.ImageClassificationHandler(p)
}

func (proc *ImageClassifier) ImageClassificationHandler(p ImageClassifyPayload) error {
	// Create a classification manager instance
	manager, err := image_classifier.NewClassificationManagerSimple()
	if err != nil {
		return fmt.Errorf("failed to create classification manager: %w", err)
	}
	defer manager.Close()

	// Classify the image
	classification, err := manager.ClassifyImage(p.FilePath)
	if err != nil {
		return fmt.Errorf("failed to classify image %s: %w", p.FileName, err)
	}

	// Update the image with classification
	var image models.ImageFile
	if err := proc.DB.First(&image, p.ImageFileId).Error; err != nil {
		return fmt.Errorf("failed to find image %d: %w", p.ImageFileId, err)
	}

	image.Classification = &classification
	if err := proc.DB.Save(&image).Error; err != nil {
		return fmt.Errorf("failed to save classification for image %s: %w", p.FileName, err)
	}

	return nil
}
