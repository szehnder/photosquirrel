package ml

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// CBIR (Content-Based Image Retrieval) provides advanced similarity search
type CBIR struct {
	featureExtractor FeatureExtractor
	vectorStore      VectorStore
	indexBuilder     IndexBuilder
	searchEngine     SearchEngine
	config           CBIRConfig
	metrics          *CBIRMetrics
	mutex            sync.RWMutex
}

// CBIRConfig configures the CBIR system
type CBIRConfig struct {
	// Feature extraction
	EnableCNNFeatures      bool
	EnableColorHistogram   bool
	EnableTextureFeatures  bool
	EnableShapeFeatures    bool
	EnablePerceptualHash   bool

	// CNN model configuration
	CNNModel           string
	FeatureLayer       string
	FeatureDimensions  int

	// Color analysis
	ColorBins          int
	ColorSpaces        []ColorSpace

	// Texture analysis
	TextureMethod      TextureMethod
	TextureDirections  int

	// Shape analysis
	EdgeDetectionMethod EdgeDetectionMethod
	ContourComplexity   int

	// Search configuration
	SearchAlgorithm    SearchAlgorithm
	MaxResults         int
	SimilarityMetric   SimilarityMetric
	IndexType          IndexType

	// Performance settings
	BatchSize          int
	MaxConcurrentExtractions int
	CacheFeatures      bool
	UpdateIndexAsync   bool

	// Quality settings
	ImagePreprocessing bool
	NormalizeFeatures  bool
	WeightFeatures     bool
	FeatureWeights     map[FeatureType]float64
}

// Feature types and configurations
type FeatureType string
const (
	FeatureCNN            FeatureType = "cnn"
	FeatureColorHistogram FeatureType = "color_histogram"
	FeatureTexture        FeatureType = "texture"
	FeatureShape          FeatureType = "shape"
	FeaturePerceptualHash FeatureType = "perceptual_hash"
)

type ColorSpace string
const (
	ColorRGB ColorSpace = "rgb"
	ColorHSV ColorSpace = "hsv"
	ColorLAB ColorSpace = "lab"
)

type TextureMethod string
const (
	TextureLBP  TextureMethod = "lbp"  // Local Binary Patterns
	TextureGLCM TextureMethod = "glcm" // Gray-Level Co-occurrence Matrix
	TextureGabor TextureMethod = "gabor" // Gabor filters
)

type EdgeDetectionMethod string
const (
	EdgeCanny    EdgeDetectionMethod = "canny"
	EdgeSobel    EdgeDetectionMethod = "sobel"
	EdgeLaplacian EdgeDetectionMethod = "laplacian"
)

type SearchAlgorithm string
const (
	SearchExact    SearchAlgorithm = "exact"
	SearchLSH      SearchAlgorithm = "lsh"      // Locality-Sensitive Hashing
	SearchFAISS    SearchAlgorithm = "faiss"    // Facebook AI Similarity Search
	SearchAnnoy    SearchAlgorithm = "annoy"    // Approximate Nearest Neighbors
)

type SimilarityMetric string
const (
	MetricCosine     SimilarityMetric = "cosine"
	MetricEuclidean  SimilarityMetric = "euclidean"
	MetricManhattan  SimilarityMetric = "manhattan"
	MetricJaccard    SimilarityMetric = "jaccard"
	MetricHamming    SimilarityMetric = "hamming"
)

type IndexType string
const (
	IndexFlat     IndexType = "flat"
	IndexIVF      IndexType = "ivf"      // Inverted File
	IndexHNSW     IndexType = "hnsw"     // Hierarchical Navigable Small World
	IndexProduct  IndexType = "product"  // Product Quantization
)

// ImageFeature represents extracted features from an image
type ImageFeature struct {
	ImageID           string                    `json:"image_id"`
	ImagePath         string                    `json:"image_path"`
	ExtractionTime    time.Time                 `json:"extraction_time"`
	ProcessingTime    time.Duration             `json:"processing_time"`

	// Different feature types
	CNNFeatures       []float32                 `json:"cnn_features,omitempty"`
	ColorHistogram    *ColorHistogramFeature    `json:"color_histogram,omitempty"`
	TextureFeatures   *TextureFeature           `json:"texture_features,omitempty"`
	ShapeFeatures     *ShapeFeature             `json:"shape_features,omitempty"`
	PerceptualHash    []byte                    `json:"perceptual_hash,omitempty"`

	// Combined feature vector for search
	CombinedVector    []float32                 `json:"combined_vector"`
	VectorNorm        float32                   `json:"vector_norm"`

	// Metadata for search optimization
	ImageMetadata     *ImageMetadata            `json:"image_metadata"`
}

type ColorHistogramFeature struct {
	RGB  [][]int `json:"rgb"`  // [r][g][b] histogram
	HSV  [][]int `json:"hsv"`  // [h][s][v] histogram
	LAB  [][]int `json:"lab"`  // [l][a][b] histogram
	DominantColors []DominantColor `json:"dominant_colors"`
}

type DominantColor struct {
	Color      [3]int  `json:"color"`      // RGB values
	Percentage float32 `json:"percentage"` // Percentage of image
	ColorSpace string  `json:"color_space"`
}

type TextureFeature struct {
	LBPHistogram     []float32 `json:"lbp_histogram,omitempty"`
	GLCMFeatures     []float32 `json:"glcm_features,omitempty"`
	GaborResponses   []float32 `json:"gabor_responses,omitempty"`
	EnergyMeasures   []float32 `json:"energy_measures"`
	HomogeneityMeasures []float32 `json:"homogeneity_measures"`
}

type ShapeFeature struct {
	EdgeDensity      float32     `json:"edge_density"`
	EdgeOrientation  []float32   `json:"edge_orientation"`
	Contours         []Contour   `json:"contours"`
	HuMoments        []float32   `json:"hu_moments"`
	ShapeComplexity  float32     `json:"shape_complexity"`
}

type Contour struct {
	Points     [][2]float32 `json:"points"`
	Area       float32      `json:"area"`
	Perimeter  float32      `json:"perimeter"`
	Centroid   [2]float32   `json:"centroid"`
}

type ImageMetadata struct {
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	AspectRatio    float32 `json:"aspect_ratio"`
	FileSize       int64   `json:"file_size"`
	Format         string  `json:"format"`
	ColorDepth     int     `json:"color_depth"`
	CompressionRatio float32 `json:"compression_ratio"`
}

// SimilarityResult represents a similarity search result
type SimilarityResult struct {
	ImageID        string        `json:"image_id"`
	ImagePath      string        `json:"image_path"`
	Similarity     float32       `json:"similarity"`
	Distance       float32       `json:"distance"`
	MatchType      MatchType     `json:"match_type"`
	FeatureMatches []FeatureMatch `json:"feature_matches"`
	Rank           int           `json:"rank"`
}

type MatchType string
const (
	MatchExact     MatchType = "exact"
	MatchVeryHigh  MatchType = "very_high"
	MatchHigh      MatchType = "high"
	MatchMedium    MatchType = "medium"
	MatchLow       MatchType = "low"
)

type FeatureMatch struct {
	FeatureType FeatureType `json:"feature_type"`
	Similarity  float32     `json:"similarity"`
	Weight      float32     `json:"weight"`
}

// SearchQuery represents a search request
type SearchQuery struct {
	QueryImage     string           `json:"query_image,omitempty"`
	QueryVector    []float32        `json:"query_vector,omitempty"`
	MaxResults     int              `json:"max_results"`
	MinSimilarity  float32          `json:"min_similarity"`
	FeatureWeights map[FeatureType]float32 `json:"feature_weights,omitempty"`
	Filters        []SearchFilter   `json:"filters,omitempty"`
	SortBy         SortCriterion    `json:"sort_by"`
}

type SearchFilter struct {
	Field    string      `json:"field"`
	Operator FilterOperator `json:"operator"`
	Value    interface{} `json:"value"`
}

type FilterOperator string
const (
	OpEqual        FilterOperator = "eq"
	OpNotEqual     FilterOperator = "ne"
	OpGreaterThan  FilterOperator = "gt"
	OpLessThan     FilterOperator = "lt"
	OpIn           FilterOperator = "in"
	OpNotIn        FilterOperator = "not_in"
	OpRange        FilterOperator = "range"
)

type SortCriterion string
const (
	SortSimilarity SortCriterion = "similarity"
	SortDistance   SortCriterion = "distance"
	SortRelevance  SortCriterion = "relevance"
)

// Interface definitions
type FeatureExtractor interface {
	ExtractFeatures(ctx context.Context, imagePath string) (*ImageFeature, error)
	ExtractBatch(ctx context.Context, imagePaths []string) ([]*ImageFeature, error)
	GetFeatureDimensions() int
	Configure(config map[string]interface{}) error
}

type VectorStore interface {
	Store(feature *ImageFeature) error
	StoreBatch(features []*ImageFeature) error
	Get(imageID string) (*ImageFeature, error)
	Delete(imageID string) error
	Search(query *SearchQuery) ([]*SimilarityResult, error)
	GetStats() *VectorStoreStats
}

type IndexBuilder interface {
	BuildIndex(features []*ImageFeature) error
	UpdateIndex(feature *ImageFeature) error
	RebuildIndex() error
	GetIndexStats() *IndexStats
}

type SearchEngine interface {
	Search(query *SearchQuery, features []*ImageFeature) ([]*SimilarityResult, error)
	FindSimilar(targetFeature *ImageFeature, candidates []*ImageFeature, maxResults int) ([]*SimilarityResult, error)
	CalculateSimilarity(feature1, feature2 *ImageFeature) float32
}

// Metrics and statistics
type CBIRMetrics struct {
	TotalFeatures     int64
	ExtractionTime    time.Duration
	IndexingTime      time.Duration
	SearchTime        time.Duration
	CacheHitRate      float32
	IndexSize         int64
	FeatureStoreSize  int64
	SearchCount       int64
	AverageSearchTime time.Duration
	mutex             sync.RWMutex
}

type VectorStoreStats struct {
	TotalVectors      int64
	IndexedVectors    int64
	StorageSize       int64
	CompressionRatio  float32
	LastUpdated       time.Time
}

type IndexStats struct {
	IndexType         string
	TotalNodes        int64
	IndexSize         int64
	BuildTime         time.Duration
	LastRebuild       time.Time
	SearchPerformance map[string]float32
}

// NewCBIR creates a new CBIR system
func NewCBIR(config CBIRConfig) *CBIR {
	return &CBIR{
		config: config,
		metrics: &CBIRMetrics{},
	}
}

// ExtractAndIndexImage extracts features from an image and adds it to the index
func (c *CBIR) ExtractAndIndexImage(ctx context.Context, imagePath string, imageFile *models.ImageFile) (*ImageFeature, error) {
	start := time.Now()

	// Extract features
	feature, err := c.featureExtractor.ExtractFeatures(ctx, imagePath)
	if err != nil {
		return nil, fmt.Errorf("feature extraction failed: %w", err)
	}

	feature.ImageID = imageFile.ID
	feature.ImagePath = imagePath

	// Store features
	if err := c.vectorStore.Store(feature); err != nil {
		return nil, fmt.Errorf("storing features failed: %w", err)
	}

	// Update index
	if c.config.UpdateIndexAsync {
		go func() {
			if err := c.indexBuilder.UpdateIndex(feature); err != nil {
				// Log error but don't fail the main operation
				fmt.Printf("Index update failed: %v\n", err)
			}
		}()
	} else {
		if err := c.indexBuilder.UpdateIndex(feature); err != nil {
			return nil, fmt.Errorf("index update failed: %w", err)
		}
	}

	// Update metrics
	c.updateExtractionMetrics(time.Since(start))

	return feature, nil
}

// FindSimilarImages finds images similar to the query image
func (c *CBIR) FindSimilarImages(ctx context.Context, queryImagePath string, maxResults int) ([]*SimilarityResult, error) {
	start := time.Now()

	// Extract features from query image
	queryFeature, err := c.featureExtractor.ExtractFeatures(ctx, queryImagePath)
	if err != nil {
		return nil, fmt.Errorf("query feature extraction failed: %w", err)
	}

	// Search for similar images
	query := &SearchQuery{
		QueryImage:     queryImagePath,
		QueryVector:    queryFeature.CombinedVector,
		MaxResults:     maxResults,
		MinSimilarity:  0.1, // Configurable threshold
		FeatureWeights: c.getDefaultFeatureWeights(),
		SortBy:         SortSimilarity,
	}

	results, err := c.vectorStore.Search(query)
	if err != nil {
		return nil, fmt.Errorf("similarity search failed: %w", err)
	}

	// Post-process results
	c.enhanceSearchResults(results, queryFeature)

	// Update metrics
	c.updateSearchMetrics(time.Since(start), len(results))

	return results, nil
}

// SearchWithQuery performs a similarity search with a custom query
func (c *CBIR) SearchWithQuery(ctx context.Context, query *SearchQuery) ([]*SimilarityResult, error) {
	start := time.Now()

	// If query image is provided, extract its features
	if query.QueryImage != "" && len(query.QueryVector) == 0 {
		feature, err := c.featureExtractor.ExtractFeatures(ctx, query.QueryImage)
		if err != nil {
			return nil, fmt.Errorf("query feature extraction failed: %w", err)
		}
		query.QueryVector = feature.CombinedVector
	}

	// Perform search
	results, err := c.vectorStore.Search(query)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Update metrics
	c.updateSearchMetrics(time.Since(start), len(results))

	return results, nil
}

// BatchExtractFeatures extracts features from multiple images
func (c *CBIR) BatchExtractFeatures(ctx context.Context, imagePaths []string) ([]*ImageFeature, error) {
	start := time.Now()

	features, err := c.featureExtractor.ExtractBatch(ctx, imagePaths)
	if err != nil {
		return nil, fmt.Errorf("batch feature extraction failed: %w", err)
	}

	// Store all features
	if err := c.vectorStore.StoreBatch(features); err != nil {
		return nil, fmt.Errorf("batch storing features failed: %w", err)
	}

	// Update index with batch
	if err := c.indexBuilder.BuildIndex(features); err != nil {
		return nil, fmt.Errorf("batch index building failed: %w", err)
	}

	// Update metrics
	c.updateBatchMetrics(time.Since(start), len(features))

	return features, nil
}

// CompareImages compares two images and returns detailed similarity analysis
func (c *CBIR) CompareImages(ctx context.Context, imagePath1, imagePath2 string) (*DetailedComparison, error) {
	// Extract features for both images
	feature1, err := c.featureExtractor.ExtractFeatures(ctx, imagePath1)
	if err != nil {
		return nil, fmt.Errorf("extracting features for image1: %w", err)
	}

	feature2, err := c.featureExtractor.ExtractFeatures(ctx, imagePath2)
	if err != nil {
		return nil, fmt.Errorf("extracting features for image2: %w", err)
	}

	// Perform detailed comparison
	comparison := &DetailedComparison{
		Image1Path: imagePath1,
		Image2Path: imagePath2,
		Timestamp:  time.Now(),
	}

	// Overall similarity
	comparison.OverallSimilarity = c.searchEngine.CalculateSimilarity(feature1, feature2)

	// Feature-specific similarities
	comparison.FeatureSimilarities = c.calculateFeatureSimilarities(feature1, feature2)

	// Visual analysis
	comparison.VisualAnalysis = c.performVisualAnalysis(feature1, feature2)

	// Recommendations
	comparison.Recommendations = c.generateComparisonRecommendations(comparison)

	return comparison, nil
}

// DetailedComparison provides comprehensive comparison between two images
type DetailedComparison struct {
	Image1Path           string                           `json:"image1_path"`
	Image2Path           string                           `json:"image2_path"`
	Timestamp            time.Time                        `json:"timestamp"`
	OverallSimilarity    float32                          `json:"overall_similarity"`
	FeatureSimilarities  map[FeatureType]float32          `json:"feature_similarities"`
	VisualAnalysis       *VisualAnalysis                  `json:"visual_analysis"`
	Recommendations      []ComparisonRecommendation       `json:"recommendations"`
}

type VisualAnalysis struct {
	ColorSimilarity      float32 `json:"color_similarity"`
	CompositionSimilarity float32 `json:"composition_similarity"`
	TextureSimilarity    float32 `json:"texture_similarity"`
	ShapeSimilarity      float32 `json:"shape_similarity"`
	PerceptualSimilarity float32 `json:"perceptual_similarity"`
	SemanticSimilarity   float32 `json:"semantic_similarity"`
}

type ComparisonRecommendation struct {
	Type        RecommendationType `json:"type"`
	Confidence  float32           `json:"confidence"`
	Description string            `json:"description"`
	Action      string            `json:"action"`
}

type RecommendationType string
const (
	RecDuplicate     RecommendationType = "duplicate"
	RecSimilar       RecommendationType = "similar"
	RecVariation     RecommendationType = "variation"
	RecDifferent     RecommendationType = "different"
	RecProcessed     RecommendationType = "processed"
)

// Helper methods

func (c *CBIR) getDefaultFeatureWeights() map[FeatureType]float32 {
	if c.config.FeatureWeights != nil {
		weights := make(map[FeatureType]float32)
		for ft, weight := range c.config.FeatureWeights {
			weights[ft] = float32(weight)
		}
		return weights
	}

	return map[FeatureType]float32{
		FeatureCNN:            1.0,
		FeatureColorHistogram: 0.8,
		FeatureTexture:        0.6,
		FeatureShape:          0.7,
		FeaturePerceptualHash: 0.9,
	}
}

func (c *CBIR) enhanceSearchResults(results []*SimilarityResult, queryFeature *ImageFeature) {
	for i, result := range results {
		result.Rank = i + 1

		// Determine match type based on similarity
		if result.Similarity >= 0.95 {
			result.MatchType = MatchExact
		} else if result.Similarity >= 0.85 {
			result.MatchType = MatchVeryHigh
		} else if result.Similarity >= 0.70 {
			result.MatchType = MatchHigh
		} else if result.Similarity >= 0.50 {
			result.MatchType = MatchMedium
		} else {
			result.MatchType = MatchLow
		}

		// Calculate feature-specific matches
		if candidateFeature, err := c.vectorStore.Get(result.ImageID); err == nil {
			result.FeatureMatches = c.calculateFeatureMatches(queryFeature, candidateFeature)
		}
	}
}

func (c *CBIR) calculateFeatureSimilarities(feature1, feature2 *ImageFeature) map[FeatureType]float32 {
	similarities := make(map[FeatureType]float32)

	// CNN feature similarity
	if len(feature1.CNNFeatures) > 0 && len(feature2.CNNFeatures) > 0 {
		similarities[FeatureCNN] = c.cosineSimilarity(feature1.CNNFeatures, feature2.CNNFeatures)
	}

	// Color histogram similarity
	if feature1.ColorHistogram != nil && feature2.ColorHistogram != nil {
		similarities[FeatureColorHistogram] = c.calculateColorHistogramSimilarity(feature1.ColorHistogram, feature2.ColorHistogram)
	}

	// Texture similarity
	if feature1.TextureFeatures != nil && feature2.TextureFeatures != nil {
		similarities[FeatureTexture] = c.calculateTextureSimilarity(feature1.TextureFeatures, feature2.TextureFeatures)
	}

	// Shape similarity
	if feature1.ShapeFeatures != nil && feature2.ShapeFeatures != nil {
		similarities[FeatureShape] = c.calculateShapeSimilarity(feature1.ShapeFeatures, feature2.ShapeFeatures)
	}

	// Perceptual hash similarity
	if len(feature1.PerceptualHash) > 0 && len(feature2.PerceptualHash) > 0 {
		similarities[FeaturePerceptualHash] = c.calculateHashSimilarity(feature1.PerceptualHash, feature2.PerceptualHash)
	}

	return similarities
}

func (c *CBIR) calculateFeatureMatches(queryFeature, candidateFeature *ImageFeature) []FeatureMatch {
	var matches []FeatureMatch
	weights := c.getDefaultFeatureWeights()

	similarities := c.calculateFeatureSimilarities(queryFeature, candidateFeature)

	for featureType, similarity := range similarities {
		if weight, exists := weights[featureType]; exists {
			matches = append(matches, FeatureMatch{
				FeatureType: featureType,
				Similarity:  similarity,
				Weight:      weight,
			})
		}
	}

	return matches
}

func (c *CBIR) performVisualAnalysis(feature1, feature2 *ImageFeature) *VisualAnalysis {
	analysis := &VisualAnalysis{}

	// Calculate color similarity
	if feature1.ColorHistogram != nil && feature2.ColorHistogram != nil {
		analysis.ColorSimilarity = c.calculateColorHistogramSimilarity(feature1.ColorHistogram, feature2.ColorHistogram)
	}

	// Calculate texture similarity
	if feature1.TextureFeatures != nil && feature2.TextureFeatures != nil {
		analysis.TextureSimilarity = c.calculateTextureSimilarity(feature1.TextureFeatures, feature2.TextureFeatures)
	}

	// Calculate shape similarity
	if feature1.ShapeFeatures != nil && feature2.ShapeFeatures != nil {
		analysis.ShapeSimilarity = c.calculateShapeSimilarity(feature1.ShapeFeatures, feature2.ShapeFeatures)
	}

	// Calculate perceptual similarity
	if len(feature1.PerceptualHash) > 0 && len(feature2.PerceptualHash) > 0 {
		analysis.PerceptualSimilarity = c.calculateHashSimilarity(feature1.PerceptualHash, feature2.PerceptualHash)
	}

	// Calculate semantic similarity (from CNN features)
	if len(feature1.CNNFeatures) > 0 && len(feature2.CNNFeatures) > 0 {
		analysis.SemanticSimilarity = c.cosineSimilarity(feature1.CNNFeatures, feature2.CNNFeatures)
	}

	// Calculate composition similarity (aspect ratio, dominant regions)
	if feature1.ImageMetadata != nil && feature2.ImageMetadata != nil {
		aspectRatioDiff := math.Abs(float64(feature1.ImageMetadata.AspectRatio - feature2.ImageMetadata.AspectRatio))
		analysis.CompositionSimilarity = float32(math.Max(0, 1.0 - aspectRatioDiff))
	}

	return analysis
}

func (c *CBIR) generateComparisonRecommendations(comparison *DetailedComparison) []ComparisonRecommendation {
	var recommendations []ComparisonRecommendation

	// Duplicate detection
	if comparison.OverallSimilarity >= 0.95 {
		recommendations = append(recommendations, ComparisonRecommendation{
			Type:        RecDuplicate,
			Confidence:  comparison.OverallSimilarity,
			Description: "Images are very likely duplicates",
			Action:      "Consider keeping only one copy",
		})
	} else if comparison.OverallSimilarity >= 0.85 {
		recommendations = append(recommendations, ComparisonRecommendation{
			Type:        RecSimilar,
			Confidence:  comparison.OverallSimilarity,
			Description: "Images are very similar",
			Action:      "Review for potential duplicates",
		})
	} else if comparison.OverallSimilarity >= 0.70 {
		recommendations = append(recommendations, ComparisonRecommendation{
			Type:        RecVariation,
			Confidence:  comparison.OverallSimilarity,
			Description: "Images appear to be variations of the same subject",
			Action:      "Consider grouping together",
		})
	}

	// Processed image detection
	if comparison.VisualAnalysis != nil {
		if comparison.VisualAnalysis.SemanticSimilarity > 0.8 && comparison.VisualAnalysis.ColorSimilarity < 0.6 {
			recommendations = append(recommendations, ComparisonRecommendation{
				Type:        RecProcessed,
				Confidence:  0.8,
				Description: "One image may be a processed version of the other",
				Action:      "Check for filters, edits, or format changes",
			})
		}
	}

	return recommendations
}

// Mathematical helper functions

func (c *CBIR) cosineSimilarity(vec1, vec2 []float32) float32 {
	if len(vec1) != len(vec2) {
		return 0
	}

	var dotProduct, norm1, norm2 float32

	for i := 0; i < len(vec1); i++ {
		dotProduct += vec1[i] * vec2[i]
		norm1 += vec1[i] * vec1[i]
		norm2 += vec2[i] * vec2[i]
	}

	if norm1 == 0 || norm2 == 0 {
		return 0
	}

	return dotProduct / (float32(math.Sqrt(float64(norm1))) * float32(math.Sqrt(float64(norm2))))
}

func (c *CBIR) calculateColorHistogramSimilarity(hist1, hist2 *ColorHistogramFeature) float32 {
	// Simplified histogram intersection
	var intersection, union float32

	// Compare RGB histograms
	for r := 0; r < len(hist1.RGB) && r < len(hist2.RGB); r++ {
		for g := 0; g < len(hist1.RGB[r]) && g < len(hist2.RGB[r]); g++ {
			for b := 0; b < len(hist1.RGB[r][g]) && b < len(hist2.RGB[r][g]); b++ {
				val1 := float32(hist1.RGB[r][g][b])
				val2 := float32(hist2.RGB[r][g][b])
				intersection += float32(math.Min(float64(val1), float64(val2)))
				union += float32(math.Max(float64(val1), float64(val2)))
			}
		}
	}

	if union == 0 {
		return 1.0
	}

	return intersection / union
}

func (c *CBIR) calculateTextureSimilarity(tex1, tex2 *TextureFeature) float32 {
	var similarities []float32

	// LBP similarity
	if len(tex1.LBPHistogram) > 0 && len(tex2.LBPHistogram) > 0 {
		similarities = append(similarities, c.cosineSimilarity(tex1.LBPHistogram, tex2.LBPHistogram))
	}

	// GLCM similarity
	if len(tex1.GLCMFeatures) > 0 && len(tex2.GLCMFeatures) > 0 {
		similarities = append(similarities, c.cosineSimilarity(tex1.GLCMFeatures, tex2.GLCMFeatures))
	}

	// Gabor similarity
	if len(tex1.GaborResponses) > 0 && len(tex2.GaborResponses) > 0 {
		similarities = append(similarities, c.cosineSimilarity(tex1.GaborResponses, tex2.GaborResponses))
	}

	if len(similarities) == 0 {
		return 0
	}

	// Average the similarities
	var sum float32
	for _, sim := range similarities {
		sum += sim
	}

	return sum / float32(len(similarities))
}

func (c *CBIR) calculateShapeSimilarity(shape1, shape2 *ShapeFeature) float32 {
	// Compare Hu moments for shape similarity
	if len(shape1.HuMoments) > 0 && len(shape2.HuMoments) > 0 {
		return c.cosineSimilarity(shape1.HuMoments, shape2.HuMoments)
	}

	return 0
}

func (c *CBIR) calculateHashSimilarity(hash1, hash2 []byte) float32 {
	if len(hash1) != len(hash2) {
		return 0
	}

	hammingDistance := 0
	for i := 0; i < len(hash1); i++ {
		// XOR and count set bits
		xor := hash1[i] ^ hash2[i]
		hammingDistance += c.popCount(xor)
	}

	// Convert to similarity (0-1 range)
	maxDistance := len(hash1) * 8
	return 1.0 - float32(hammingDistance)/float32(maxDistance)
}

func (c *CBIR) popCount(x byte) int {
	count := 0
	for x > 0 {
		count += int(x & 1)
		x >>= 1
	}
	return count
}

// Metrics methods

func (c *CBIR) updateExtractionMetrics(duration time.Duration) {
	c.metrics.mutex.Lock()
	defer c.metrics.mutex.Unlock()

	c.metrics.TotalFeatures++
	if c.metrics.ExtractionTime == 0 {
		c.metrics.ExtractionTime = duration
	} else {
		c.metrics.ExtractionTime = (c.metrics.ExtractionTime + duration) / 2
	}
}

func (c *CBIR) updateSearchMetrics(duration time.Duration, resultCount int) {
	c.metrics.mutex.Lock()
	defer c.metrics.mutex.Unlock()

	c.metrics.SearchCount++
	if c.metrics.AverageSearchTime == 0 {
		c.metrics.AverageSearchTime = duration
	} else {
		c.metrics.AverageSearchTime = (c.metrics.AverageSearchTime + duration) / 2
	}
}

func (c *CBIR) updateBatchMetrics(duration time.Duration, featureCount int) {
	c.metrics.mutex.Lock()
	defer c.metrics.mutex.Unlock()

	c.metrics.TotalFeatures += int64(featureCount)
	c.metrics.IndexingTime = duration
}

// GetMetrics returns current CBIR metrics
func (c *CBIR) GetMetrics() *CBIRMetrics {
	c.metrics.mutex.RLock()
	defer c.metrics.mutex.RUnlock()

	metrics := *c.metrics
	return &metrics
}

// DefaultCBIRConfig returns a sensible default configuration
func DefaultCBIRConfig() CBIRConfig {
	return CBIRConfig{
		EnableCNNFeatures:      true,
		EnableColorHistogram:   true,
		EnableTextureFeatures:  true,
		EnableShapeFeatures:    false, // Computationally expensive
		EnablePerceptualHash:   true,

		CNNModel:           "resnet50",
		FeatureLayer:       "avg_pool",
		FeatureDimensions:  2048,

		ColorBins:          64,
		ColorSpaces:        []ColorSpace{ColorRGB, ColorHSV},

		TextureMethod:      TextureLBP,
		TextureDirections:  8,

		EdgeDetectionMethod: EdgeCanny,
		ContourComplexity:   10,

		SearchAlgorithm:    SearchFAISS,
		MaxResults:         100,
		SimilarityMetric:   MetricCosine,
		IndexType:          IndexIVF,

		BatchSize:          32,
		MaxConcurrentExtractions: 4,
		CacheFeatures:      true,
		UpdateIndexAsync:   true,

		ImagePreprocessing: true,
		NormalizeFeatures:  true,
		WeightFeatures:     true,
		FeatureWeights: map[FeatureType]float64{
			FeatureCNN:            1.0,
			FeatureColorHistogram: 0.8,
			FeatureTexture:        0.6,
			FeatureShape:          0.4,
			FeaturePerceptualHash: 0.9,
		},
	}
}