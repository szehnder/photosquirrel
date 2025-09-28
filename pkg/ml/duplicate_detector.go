package ml

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// IntelligentDuplicateDetector uses advanced ML techniques for duplicate detection
type IntelligentDuplicateDetector struct {
	cbir                *CBIR
	siameseNetwork      SiameseNetwork
	qualityRanker       QualityRanker
	userBehaviorLearner UserBehaviorLearner
	confidenceCalibrator ConfidenceCalibrator
	config              DuplicateDetectorConfig
	metrics             *DuplicateDetectorMetrics
	mutex               sync.RWMutex
}

// DuplicateDetectorConfig configures the duplicate detection system
type DuplicateDetectorConfig struct {
	// Detection thresholds
	PerceptualHashThreshold   float64
	CNNFeatureThreshold       float64
	CombinedSimilarityThreshold float64
	QualityDifferenceThreshold  float64

	// Detection strategies
	EnableSiameseNetwork      bool
	EnableTripletLoss         bool
	EnableContrastiveLearning bool
	EnableMetadataComparison  bool
	EnableQualityRanking      bool
	EnableUserLearning        bool

	// Multi-dimensional comparison weights
	VisualSimilarityWeight    float64
	MetadataSimilarityWeight  float64
	SemanticSimilarityWeight  float64
	QualitySimilarityWeight   float64

	// Performance settings
	BatchSize                 int
	MaxConcurrentComparisons  int
	EnableProgressiveRefinement bool
	CacheComparisons          bool

	// Quality assessment
	QualityFactors            []QualityFactor
	QualityWeights            map[QualityFactor]float64

	// User learning
	LearnFromUserDecisions    bool
	AdaptThresholds           bool
	PersonalizeConfidence     bool
	FeedbackDecayRate         float64

	// Advanced features
	EnableClusterAnalysis     bool
	EnableTemporalAnalysis    bool
	EnableLocationAnalysis    bool
	EnableSourceAnalysis      bool
}

// Enhanced duplicate pair with comprehensive analysis
type EnhancedDuplicatePair struct {
	Image1                *models.ImageFile      `json:"image1"`
	Image2                *models.ImageFile      `json:"image2"`

	// Similarity scores
	OverallSimilarity     float64                `json:"overall_similarity"`
	VisualSimilarity      *VisualSimilarityScore `json:"visual_similarity"`
	MetadataSimilarity    *MetadataSimilarityScore `json:"metadata_similarity"`
	SemanticSimilarity    float64                `json:"semantic_similarity"`

	// Quality analysis
	QualityComparison     *QualityComparison     `json:"quality_comparison"`
	RecommendedAction     DuplicateAction        `json:"recommended_action"`
	ActionConfidence      float64                `json:"action_confidence"`

	// Context information
	DetectionMethod       DetectionMethod        `json:"detection_method"`
	ContextualFactors     []ContextualFactor     `json:"contextual_factors"`
	UserPreferenceFit     float64                `json:"user_preference_fit"`

	// Processing metadata
	DetectedAt            time.Time              `json:"detected_at"`
	ProcessingTime        time.Duration          `json:"processing_time"`
	ConfidenceScore       float64                `json:"confidence_score"`
	RequiresManualReview  bool                   `json:"requires_manual_review"`
}

type VisualSimilarityScore struct {
	PerceptualHash        float64 `json:"perceptual_hash"`
	CNNFeatures          float64 `json:"cnn_features"`
	ColorSimilarity      float64 `json:"color_similarity"`
	TextureSimilarity    float64 `json:"texture_similarity"`
	ShapeSimilarity      float64 `json:"shape_similarity"`
	CompositionSimilarity float64 `json:"composition_similarity"`
}

type MetadataSimilarityScore struct {
	TimestampSimilarity  float64 `json:"timestamp_similarity"`
	LocationSimilarity   float64 `json:"location_similarity"`
	CameraSimilarity     float64 `json:"camera_similarity"`
	SettingsSimilarity   float64 `json:"settings_similarity"`
	FilenamePatternMatch float64 `json:"filename_pattern_match"`
}

type QualityComparison struct {
	Image1Quality        *ImageQuality    `json:"image1_quality"`
	Image2Quality        *ImageQuality    `json:"image2_quality"`
	QualityDifference    float64          `json:"quality_difference"`
	SuperiorsImage       string           `json:"superior_image"`
	QualityFactors       []QualityFactor  `json:"quality_factors"`
	TechnicalAnalysis    *TechnicalAnalysis `json:"technical_analysis"`
}

type ImageQuality struct {
	OverallScore         float64                    `json:"overall_score"`
	TechnicalScore       float64                    `json:"technical_score"`
	AestheticScore       float64                    `json:"aesthetic_score"`
	Factors              map[QualityFactor]float64  `json:"factors"`
	Defects              []QualityDefect            `json:"defects"`
	Enhancements         []string                   `json:"enhancements"`
}

type QualityFactor string
const (
	QualityResolution     QualityFactor = "resolution"
	QualitySharpness      QualityFactor = "sharpness"
	QualityExposure       QualityFactor = "exposure"
	QualityColorBalance   QualityFactor = "color_balance"
	QualityNoise          QualityFactor = "noise"
	QualityCompression    QualityFactor = "compression"
	QualityComposition    QualityFactor = "composition"
	QualityColorVibrance  QualityFactor = "color_vibrance"
)

type TechnicalAnalysis struct {
	ResolutionComparison  *ResolutionComparison  `json:"resolution_comparison"`
	CompressionAnalysis   *CompressionAnalysis   `json:"compression_analysis"`
	ColorSpaceAnalysis    *ColorSpaceAnalysis    `json:"color_space_analysis"`
	ProcessingHistory     *ProcessingHistory     `json:"processing_history"`
}

type ResolutionComparison struct {
	Image1Pixels         int64   `json:"image1_pixels"`
	Image2Pixels         int64   `json:"image2_pixels"`
	PixelDifference      int64   `json:"pixel_difference"`
	AspectRatioMatch     bool    `json:"aspect_ratio_match"`
	IsDownscaled         bool    `json:"is_downscaled"`
	IsUpscaled           bool    `json:"is_upscaled"`
	ScalingFactor        float64 `json:"scaling_factor"`
}

type CompressionAnalysis struct {
	Image1CompressionRatio float64 `json:"image1_compression_ratio"`
	Image2CompressionRatio float64 `json:"image2_compression_ratio"`
	CompressionArtifacts1  int     `json:"compression_artifacts1"`
	CompressionArtifacts2  int     `json:"compression_artifacts2"`
	QualityLoss           float64 `json:"quality_loss"`
}

type ColorSpaceAnalysis struct {
	Image1ColorSpace      string  `json:"image1_color_space"`
	Image2ColorSpace      string  `json:"image2_color_space"`
	ColorSpaceMatch       bool    `json:"color_space_match"`
	ColorGamutDifference  float64 `json:"color_gamut_difference"`
}

type ProcessingHistory struct {
	Image1Processed       bool     `json:"image1_processed"`
	Image2Processed       bool     `json:"image2_processed"`
	ProcessingOperations1 []string `json:"processing_operations1"`
	ProcessingOperations2 []string `json:"processing_operations2"`
	IsFilteredVersion     bool     `json:"is_filtered_version"`
	IsEditedVersion       bool     `json:"is_edited_version"`
}

type DetectionMethod string
const (
	DetectionPerceptualHash DetectionMethod = "perceptual_hash"
	DetectionCNNFeatures    DetectionMethod = "cnn_features"
	DetectionSiamese        DetectionMethod = "siamese_network"
	DetectionTriplet        DetectionMethod = "triplet_loss"
	DetectionContrastive    DetectionMethod = "contrastive_learning"
	DetectionHybrid         DetectionMethod = "hybrid"
)

type ContextualFactor struct {
	Type        ContextualFactorType `json:"type"`
	Impact      float64              `json:"impact"`
	Description string               `json:"description"`
	Evidence    []string             `json:"evidence"`
}

type ContextualFactorType string
const (
	ContextSource         ContextualFactorType = "source"
	ContextLocation       ContextualFactorType = "location"
	ContextTiming         ContextualFactorType = "timing"
	ContextDevice         ContextualFactorType = "device"
	ContextProcessing     ContextualFactorType = "processing"
	ContextOrganization   ContextualFactorType = "organization"
)

type DuplicateAction string
const (
	ActionKeepHigherQuality  DuplicateAction = "keep_higher_quality"
	ActionKeepOriginal       DuplicateAction = "keep_original"
	ActionKeepNewer          DuplicateAction = "keep_newer"
	ActionKeepLarger         DuplicateAction = "keep_larger"
	ActionKeepBoth           DuplicateAction = "keep_both"
	ActionManualReview       DuplicateAction = "manual_review"
	ActionDeleteLowerQuality DuplicateAction = "delete_lower_quality"
	ActionArchiveDuplicate   DuplicateAction = "archive_duplicate"
)

// Interface definitions for ML components
type SiameseNetwork interface {
	ComputeSimilarity(ctx context.Context, image1Path, image2Path string) (float64, error)
	Train(ctx context.Context, pairs []ImagePair, labels []bool) error
	SaveModel(path string) error
	LoadModel(path string) error
	GetEmbedding(ctx context.Context, imagePath string) ([]float64, error)
}

type QualityRanker interface {
	RankImages(ctx context.Context, images []*models.ImageFile) ([]*ImageQuality, error)
	CompareQuality(ctx context.Context, image1Path, image2Path string) (*QualityComparison, error)
	AssessQuality(ctx context.Context, imagePath string) (*ImageQuality, error)
	GetQualityFactors() []QualityFactor
}

type UserBehaviorLearner interface {
	LearnFromDecision(decision UserDecision) error
	PredictUserPreference(pair *EnhancedDuplicatePair) (DuplicateAction, float64)
	GetUserPatterns() *UserPatterns
	AdaptThresholds(feedback []DecisionFeedback) error
	GetPersonalizedWeights() map[string]float64
}

type ConfidenceCalibrator interface {
	CalibrateConfidence(rawScore float64, factors []CalibrationFactor) float64
	UpdateCalibration(predictions []float64, actual []bool) error
	GetCalibrationCurve() *CalibrationCurve
}

type ImagePair struct {
	Image1Path string
	Image2Path string
	IsDuplicate bool
	Similarity float64
}

type UserDecision struct {
	PairID          string
	Image1ID        string
	Image2ID        string
	UserAction      DuplicateAction
	DecisionTime    time.Time
	ConfidenceUsed  float64
	UserConfidence  float64
	Context         map[string]interface{}
}

type UserPatterns struct {
	PreferredQualityFactors   []QualityFactor
	QualityThreshold          float64
	SizePreference            SizePreference
	DatePreference            DatePreference
	SourcePreference          map[string]float64
	DecisionSpeed             time.Duration
	ConsistencyScore          float64
}

type SizePreference string
const (
	PreferLarger  SizePreference = "larger"
	PreferSmaller SizePreference = "smaller"
	SizeIndifferent SizePreference = "indifferent"
)

type DatePreference string
const (
	PreferNewer   DatePreference = "newer"
	PreferOlder   DatePreference = "older"
	DateIndifferent DatePreference = "indifferent"
)

type DecisionFeedback struct {
	PredictedAction   DuplicateAction
	ActualAction      DuplicateAction
	ConfidencePredicted float64
	ConfidenceActual    float64
	Factors           []CalibrationFactor
}

type CalibrationFactor struct {
	Name   string
	Value  float64
	Weight float64
}

type CalibrationCurve struct {
	Bins           []CalibrationBin
	ReliabilityDiagram map[float64]float64
	BrierScore     float64
	Calibrated     bool
}

type CalibrationBin struct {
	MinConfidence  float64
	MaxConfidence  float64
	Accuracy       float64
	Count          int
}

// Metrics for duplicate detection performance
type DuplicateDetectorMetrics struct {
	TotalComparisons      int64
	DuplicatesDetected    int64
	FalsePositives        int64
	FalseNegatives        int64
	TruePositives         int64
	TrueNegatives         int64

	Precision             float64
	Recall                float64
	F1Score               float64
	Accuracy              float64

	AverageProcessingTime time.Duration
	UserAgreementRate     float64
	ConfidenceCalibration float64

	MethodPerformance     map[DetectionMethod]*MethodMetrics
	UserLearningProgress  *LearningMetrics

	mutex                 sync.RWMutex
}

type MethodMetrics struct {
	DetectionCount    int64
	SuccessRate       float64
	AverageConfidence float64
	ProcessingTime    time.Duration
	UserAgreement     float64
}

type LearningMetrics struct {
	DecisionsLearned    int64
	AccuracyImprovement float64
	ThresholdAdjustments int
	PersonalizationScore float64
	ModelUpdates        int64
}

// NewIntelligentDuplicateDetector creates a new intelligent duplicate detector
func NewIntelligentDuplicateDetector(config DuplicateDetectorConfig, cbir *CBIR) *IntelligentDuplicateDetector {
	return &IntelligentDuplicateDetector{
		cbir:    cbir,
		config:  config,
		metrics: &DuplicateDetectorMetrics{
			MethodPerformance: make(map[DetectionMethod]*MethodMetrics),
			UserLearningProgress: &LearningMetrics{},
		},
	}
}

// DetectDuplicatesInBatch performs intelligent duplicate detection on a batch of images
func (d *IntelligentDuplicateDetector) DetectDuplicatesInBatch(ctx context.Context, images []*models.ImageFile) ([]*EnhancedDuplicatePair, error) {
	start := time.Now()

	var allPairs []*EnhancedDuplicatePair
	var mu sync.Mutex

	// Create comparison tasks
	comparisons := d.generateComparisonTasks(images)

	// Process comparisons in batches
	semaphore := make(chan struct{}, d.config.MaxConcurrentComparisons)
	var wg sync.WaitGroup

	for _, comparison := range comparisons {
		wg.Add(1)
		go func(comp ComparisonTask) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			if pair, err := d.analyzeImagePair(ctx, comp.Image1, comp.Image2); err == nil {
				if pair.OverallSimilarity >= d.config.CombinedSimilarityThreshold {
					mu.Lock()
					allPairs = append(allPairs, pair)
					mu.Unlock()
				}
			}
		}(comparison)
	}

	wg.Wait()

	// Sort pairs by confidence and similarity
	sort.Slice(allPairs, func(i, j int) bool {
		if allPairs[i].ConfidenceScore != allPairs[j].ConfidenceScore {
			return allPairs[i].ConfidenceScore > allPairs[j].ConfidenceScore
		}
		return allPairs[i].OverallSimilarity > allPairs[j].OverallSimilarity
	})

	// Apply clustering analysis if enabled
	if d.config.EnableClusterAnalysis {
		allPairs = d.applyClustering(allPairs)
	}

	// Update metrics
	d.updateBatchMetrics(len(comparisons), len(allPairs), time.Since(start))

	return allPairs, nil
}

type ComparisonTask struct {
	Image1 *models.ImageFile
	Image2 *models.ImageFile
}

// analyzeImagePair performs comprehensive analysis of an image pair
func (d *IntelligentDuplicateDetector) analyzeImagePair(ctx context.Context, image1, image2 *models.ImageFile) (*EnhancedDuplicatePair, error) {
	start := time.Now()

	pair := &EnhancedDuplicatePair{
		Image1:     image1,
		Image2:     image2,
		DetectedAt: time.Now(),
	}

	// Visual similarity analysis
	if visualSim, err := d.calculateVisualSimilarity(ctx, image1.FilePath, image2.FilePath); err == nil {
		pair.VisualSimilarity = visualSim
	}

	// Metadata similarity analysis
	if metaSim, err := d.calculateMetadataSimilarity(image1, image2); err == nil {
		pair.MetadataSimilarity = metaSim
	}

	// Semantic similarity using CNN features
	if d.config.EnableSiameseNetwork && d.siameseNetwork != nil {
		if semSim, err := d.siameseNetwork.ComputeSimilarity(ctx, image1.FilePath, image2.FilePath); err == nil {
			pair.SemanticSimilarity = semSim
		}
	}

	// Quality comparison
	if d.config.EnableQualityRanking && d.qualityRanker != nil {
		if qualComp, err := d.qualityRanker.CompareQuality(ctx, image1.FilePath, image2.FilePath); err == nil {
			pair.QualityComparison = qualComp
		}
	}

	// Calculate overall similarity
	pair.OverallSimilarity = d.calculateOverallSimilarity(pair)

	// Determine detection method
	pair.DetectionMethod = d.determineDetectionMethod(pair)

	// Analyze contextual factors
	pair.ContextualFactors = d.analyzeContextualFactors(image1, image2)

	// User preference prediction
	if d.config.EnableUserLearning && d.userBehaviorLearner != nil {
		if action, confidence := d.userBehaviorLearner.PredictUserPreference(pair); confidence > 0.5 {
			pair.RecommendedAction = action
			pair.UserPreferenceFit = confidence
		}
	}

	// Fallback recommendation
	if pair.RecommendedAction == "" {
		pair.RecommendedAction = d.generateRecommendation(pair)
	}

	// Confidence calibration
	pair.ConfidenceScore = d.calibrateConfidence(pair)
	pair.ActionConfidence = d.calculateActionConfidence(pair)

	// Determine if manual review is needed
	pair.RequiresManualReview = d.requiresManualReview(pair)

	pair.ProcessingTime = time.Since(start)

	return pair, nil
}

// calculateVisualSimilarity computes visual similarity using multiple methods
func (d *IntelligentDuplicateDetector) calculateVisualSimilarity(ctx context.Context, imagePath1, imagePath2 string) (*VisualSimilarityScore, error) {
	score := &VisualSimilarityScore{}

	// Use CBIR for detailed comparison
	if comparison, err := d.cbir.CompareImages(ctx, imagePath1, imagePath2); err == nil {
		if comparison.VisualAnalysis != nil {
			score.ColorSimilarity = float64(comparison.VisualAnalysis.ColorSimilarity)
			score.TextureSimilarity = float64(comparison.VisualAnalysis.TextureSimilarity)
			score.ShapeSimilarity = float64(comparison.VisualAnalysis.ShapeSimilarity)
			score.CompositionSimilarity = float64(comparison.VisualAnalysis.CompositionSimilarity)
			score.PerceptualHash = float64(comparison.VisualAnalysis.PerceptualSimilarity)
			score.CNNFeatures = float64(comparison.VisualAnalysis.SemanticSimilarity)
		}
	}

	return score, nil
}

// calculateMetadataSimilarity analyzes EXIF and file metadata
func (d *IntelligentDuplicateDetector) calculateMetadataSimilarity(image1, image2 *models.ImageFile) (*MetadataSimilarityScore, error) {
	score := &MetadataSimilarityScore{}

	// Timestamp similarity
	if !image1.ModifiedAt.IsZero() && !image2.ModifiedAt.IsZero() {
		timeDiff := math.Abs(image1.ModifiedAt.Sub(image2.ModifiedAt).Seconds())
		score.TimestampSimilarity = math.Max(0, 1.0 - timeDiff/86400) // Normalize to 24 hours
	}

	// Filename pattern matching
	score.FilenamePatternMatch = d.calculateFilenamePatternSimilarity(image1.FileName, image2.FileName)

	// Size similarity (for compression analysis)
	if image1.FileSize > 0 && image2.FileSize > 0 {
		sizeRatio := float64(min(image1.FileSize, image2.FileSize)) / float64(max(image1.FileSize, image2.FileSize))
		// If sizes are very similar, might be exact duplicates
		// If one is much smaller, might be compressed version
		score.SettingsSimilarity = sizeRatio
	}

	return score, nil
}

func (d *IntelligentDuplicateDetector) calculateFilenamePatternSimilarity(filename1, filename2 string) float64 {
	// Simple pattern matching - could be enhanced with regex patterns
	if filename1 == filename2 {
		return 1.0
	}

	// Check for common patterns like "image_001.jpg" vs "image_002.jpg"
	// This is a simplified implementation
	return 0.0
}

// calculateOverallSimilarity combines different similarity scores
func (d *IntelligentDuplicateDetector) calculateOverallSimilarity(pair *EnhancedDuplicatePair) float64 {
	var weightedSum, totalWeight float64

	// Visual similarity
	if pair.VisualSimilarity != nil {
		visualScore := (pair.VisualSimilarity.PerceptualHash +
					   pair.VisualSimilarity.CNNFeatures +
					   pair.VisualSimilarity.ColorSimilarity) / 3.0
		weightedSum += visualScore * d.config.VisualSimilarityWeight
		totalWeight += d.config.VisualSimilarityWeight
	}

	// Metadata similarity
	if pair.MetadataSimilarity != nil {
		metaScore := (pair.MetadataSimilarity.TimestampSimilarity +
					 pair.MetadataSimilarity.FilenamePatternMatch) / 2.0
		weightedSum += metaScore * d.config.MetadataSimilarityWeight
		totalWeight += d.config.MetadataSimilarityWeight
	}

	// Semantic similarity
	if pair.SemanticSimilarity > 0 {
		weightedSum += pair.SemanticSimilarity * d.config.SemanticSimilarityWeight
		totalWeight += d.config.SemanticSimilarityWeight
	}

	// Quality similarity
	if pair.QualityComparison != nil && pair.QualityComparison.QualityDifference >= 0 {
		qualityScore := 1.0 - pair.QualityComparison.QualityDifference
		weightedSum += qualityScore * d.config.QualitySimilarityWeight
		totalWeight += d.config.QualitySimilarityWeight
	}

	if totalWeight == 0 {
		return 0
	}

	return weightedSum / totalWeight
}

// Helper functions

func (d *IntelligentDuplicateDetector) generateComparisonTasks(images []*models.ImageFile) []ComparisonTask {
	var tasks []ComparisonTask

	// Generate all pairwise combinations
	for i := 0; i < len(images); i++ {
		for j := i + 1; j < len(images); j++ {
			tasks = append(tasks, ComparisonTask{
				Image1: images[i],
				Image2: images[j],
			})
		}
	}

	return tasks
}

func (d *IntelligentDuplicateDetector) determineDetectionMethod(pair *EnhancedDuplicatePair) DetectionMethod {
	// Determine primary detection method based on strongest signal
	if pair.VisualSimilarity != nil {
		if pair.VisualSimilarity.PerceptualHash > 0.9 {
			return DetectionPerceptualHash
		}
		if pair.VisualSimilarity.CNNFeatures > 0.8 {
			return DetectionCNNFeatures
		}
	}

	if pair.SemanticSimilarity > 0.8 {
		return DetectionSiamese
	}

	return DetectionHybrid
}

func (d *IntelligentDuplicateDetector) analyzeContextualFactors(image1, image2 *models.ImageFile) []ContextualFactor {
	var factors []ContextualFactor

	// Source analysis
	if d.config.EnableSourceAnalysis {
		source1 := d.inferImageSource(image1.FilePath)
		source2 := d.inferImageSource(image2.FilePath)

		if source1 != source2 {
			factors = append(factors, ContextualFactor{
				Type:        ContextSource,
				Impact:      0.3,
				Description: fmt.Sprintf("Different sources: %s vs %s", source1, source2),
				Evidence:    []string{"path_analysis"},
			})
		}
	}

	// Timing analysis
	if d.config.EnableTemporalAnalysis {
		if !image1.ModifiedAt.IsZero() && !image2.ModifiedAt.IsZero() {
			timeDiff := math.Abs(image1.ModifiedAt.Sub(image2.ModifiedAt).Hours())
			if timeDiff < 1 {
				factors = append(factors, ContextualFactor{
					Type:        ContextTiming,
					Impact:      0.4,
					Description: "Images created within same hour",
					Evidence:    []string{"timestamp_proximity"},
				})
			}
		}
	}

	return factors
}

func (d *IntelligentDuplicateDetector) inferImageSource(imagePath string) string {
	// Simple source inference based on path patterns
	// This could be enhanced with more sophisticated analysis
	if contains(imagePath, "downloads") || contains(imagePath, "Downloads") {
		return "download"
	}
	if contains(imagePath, "camera") || contains(imagePath, "DCIM") {
		return "camera"
	}
	if contains(imagePath, "screenshot") || contains(imagePath, "Screenshots") {
		return "screenshot"
	}
	return "unknown"
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
		 indexOf(s, substr) != -1)))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func (d *IntelligentDuplicateDetector) generateRecommendation(pair *EnhancedDuplicatePair) DuplicateAction {
	// High similarity suggests duplicates
	if pair.OverallSimilarity >= 0.95 {
		// If quality comparison is available, prefer higher quality
		if pair.QualityComparison != nil && pair.QualityComparison.QualityDifference > d.config.QualityDifferenceThreshold {
			return ActionKeepHigherQuality
		}
		// If no clear quality winner, prefer original or newer
		return ActionKeepOriginal
	}

	// Medium similarity might need manual review
	if pair.OverallSimilarity >= 0.70 {
		return ActionManualReview
	}

	// Low similarity - probably keep both
	return ActionKeepBoth
}

func (d *IntelligentDuplicateDetector) calibrateConfidence(pair *EnhancedDuplicatePair) float64 {
	if d.confidenceCalibrator != nil {
		factors := []CalibrationFactor{
			{Name: "similarity", Value: pair.OverallSimilarity, Weight: 1.0},
		}

		if pair.QualityComparison != nil {
			factors = append(factors, CalibrationFactor{
				Name: "quality_difference",
				Value: pair.QualityComparison.QualityDifference,
				Weight: 0.5,
			})
		}

		return d.confidenceCalibrator.CalibrateConfidence(pair.OverallSimilarity, factors)
	}

	// Fallback to raw similarity
	return pair.OverallSimilarity
}

func (d *IntelligentDuplicateDetector) calculateActionConfidence(pair *EnhancedDuplicatePair) float64 {
	confidence := pair.ConfidenceScore

	// Adjust based on contextual factors
	for _, factor := range pair.ContextualFactors {
		confidence *= (1.0 + factor.Impact)
	}

	// Cap at 1.0
	return math.Min(confidence, 1.0)
}

func (d *IntelligentDuplicateDetector) requiresManualReview(pair *EnhancedDuplicatePair) bool {
	// Low confidence scores need manual review
	if pair.ConfidenceScore < 0.7 {
		return true
	}

	// Ambiguous quality differences
	if pair.QualityComparison != nil &&
	   pair.QualityComparison.QualityDifference < d.config.QualityDifferenceThreshold {
		return true
	}

	// Conflicting contextual factors
	if len(pair.ContextualFactors) > 2 {
		return true
	}

	return false
}

func (d *IntelligentDuplicateDetector) applyClustering(pairs []*EnhancedDuplicatePair) []*EnhancedDuplicatePair {
	// Group related duplicates and resolve conflicts
	// This is a simplified implementation
	return pairs
}

func (d *IntelligentDuplicateDetector) updateBatchMetrics(comparisons, duplicates int, duration time.Duration) {
	d.metrics.mutex.Lock()
	defer d.metrics.mutex.Unlock()

	d.metrics.TotalComparisons += int64(comparisons)
	d.metrics.DuplicatesDetected += int64(duplicates)

	if d.metrics.AverageProcessingTime == 0 {
		d.metrics.AverageProcessingTime = duration
	} else {
		d.metrics.AverageProcessingTime = (d.metrics.AverageProcessingTime + duration) / 2
	}
}

// GetMetrics returns current detector metrics
func (d *IntelligentDuplicateDetector) GetMetrics() *DuplicateDetectorMetrics {
	d.metrics.mutex.RLock()
	defer d.metrics.mutex.RUnlock()

	metrics := *d.metrics
	return &metrics
}

// Utility functions
func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// DefaultDuplicateDetectorConfig returns sensible defaults
func DefaultDuplicateDetectorConfig() DuplicateDetectorConfig {
	return DuplicateDetectorConfig{
		PerceptualHashThreshold:     0.90,
		CNNFeatureThreshold:         0.85,
		CombinedSimilarityThreshold: 0.80,
		QualityDifferenceThreshold:  0.15,

		EnableSiameseNetwork:      true,
		EnableTripletLoss:         false,
		EnableContrastiveLearning: false,
		EnableMetadataComparison:  true,
		EnableQualityRanking:      true,
		EnableUserLearning:        true,

		VisualSimilarityWeight:   1.0,
		MetadataSimilarityWeight: 0.3,
		SemanticSimilarityWeight: 0.8,
		QualitySimilarityWeight:  0.5,

		BatchSize:                32,
		MaxConcurrentComparisons: 8,
		EnableProgressiveRefinement: true,
		CacheComparisons:         true,

		QualityFactors: []QualityFactor{
			QualityResolution, QualitySharpness, QualityExposure,
			QualityColorBalance, QualityNoise, QualityCompression,
		},

		LearnFromUserDecisions: true,
		AdaptThresholds:        true,
		PersonalizeConfidence:  true,
		FeedbackDecayRate:      0.95,

		EnableClusterAnalysis:  true,
		EnableTemporalAnalysis: true,
		EnableLocationAnalysis: false,
		EnableSourceAnalysis:   true,
	}
}