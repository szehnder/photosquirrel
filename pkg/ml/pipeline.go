package ml

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/image-classifier"
	"github.com/szehnder/imagehoarder/pkg/models"
)

// MLPipeline orchestrates multiple ML models for comprehensive image analysis
type MLPipeline struct {
	sceneClassifier    image_classifier.ClassificationProvider
	objectDetector     ObjectDetector
	qualityAssessor    QualityAssessor
	styleClassifier    StyleClassifier
	faceDetector       FaceDetector
	contentAnalyzer    ContentAnalyzer
	config             PipelineConfig
	cache              PipelineCache
	metrics            *PipelineMetrics
	mutex              sync.RWMutex
}

// PipelineConfig configures the ML pipeline
type PipelineConfig struct {
	EnableSceneClassification bool
	EnableObjectDetection     bool
	EnableQualityAssessment   bool
	EnableStyleClassification bool
	EnableFaceDetection       bool
	EnableContentAnalysis     bool

	// Confidence thresholds
	MinSceneConfidence    float64
	MinObjectConfidence   float64
	MinQualityConfidence  float64
	MinStyleConfidence    float64
	MinFaceConfidence     float64

	// Performance settings
	MaxConcurrentModels   int
	RequestTimeout        time.Duration
	CacheResults          bool
	CacheTTL              time.Duration

	// Quality settings
	EnableEnsembleMethods bool
	EnsembleWeights       map[string]float64

	// Privacy settings
	ProcessLocally        bool
	EncryptFaceData       bool
	AnonymizeFaceData     bool
}

// ComprehensiveAnalysis contains results from all ML models
type ComprehensiveAnalysis struct {
	ImageID             string                  `json:"image_id"`
	Timestamp           time.Time               `json:"timestamp"`
	ProcessingTime      time.Duration           `json:"processing_time"`

	// Scene analysis
	SceneClassification *SceneClassification    `json:"scene_classification,omitempty"`

	// Object detection
	ObjectDetection     *ObjectDetectionResult  `json:"object_detection,omitempty"`

	// Quality assessment
	QualityAssessment   *QualityAssessment      `json:"quality_assessment,omitempty"`

	// Style classification
	StyleClassification *StyleClassification    `json:"style_classification,omitempty"`

	// Face detection (privacy-aware)
	FaceDetection       *FaceDetectionResult    `json:"face_detection,omitempty"`

	// Content analysis
	ContentAnalysis     *ContentAnalysis        `json:"content_analysis,omitempty"`

	// Overall insights
	OverallTags         []Tag                   `json:"overall_tags"`
	ConfidenceScore     float64                 `json:"confidence_score"`
	RecommendedActions  []RecommendedAction     `json:"recommended_actions"`
}

// SceneClassification results
type SceneClassification struct {
	PrimaryScene   string            `json:"primary_scene"`
	Confidence     float64           `json:"confidence"`
	SecondaryScenes []SceneScore     `json:"secondary_scenes"`
	Environment    EnvironmentType   `json:"environment"`
	TimeOfDay      TimeOfDay         `json:"time_of_day"`
	Weather        WeatherCondition  `json:"weather"`
	Setting        SettingType       `json:"setting"`
}

type SceneScore struct {
	Scene      string  `json:"scene"`
	Confidence float64 `json:"confidence"`
}

type EnvironmentType string
const (
	EnvIndoor   EnvironmentType = "indoor"
	EnvOutdoor  EnvironmentType = "outdoor"
	EnvUnknown  EnvironmentType = "unknown"
)

type TimeOfDay string
const (
	TimeDay     TimeOfDay = "day"
	TimeNight   TimeOfDay = "night"
	TimeTwilight TimeOfDay = "twilight"
	TimeUnknown TimeOfDay = "unknown"
)

type WeatherCondition string
const (
	WeatherSunny   WeatherCondition = "sunny"
	WeatherCloudy  WeatherCondition = "cloudy"
	WeatherRainy   WeatherCondition = "rainy"
	WeatherSnowy   WeatherCondition = "snowy"
	WeatherUnknown WeatherCondition = "unknown"
)

type SettingType string
const (
	SettingNature     SettingType = "nature"
	SettingUrban      SettingType = "urban"
	SettingHome       SettingType = "home"
	SettingOffice     SettingType = "office"
	SettingRestaurant SettingType = "restaurant"
	SettingUnknown    SettingType = "unknown"
)

// ObjectDetectionResult contains detected objects
type ObjectDetectionResult struct {
	Objects       []DetectedObject `json:"objects"`
	PrimaryObject string           `json:"primary_object"`
	ObjectCount   map[string]int   `json:"object_count"`
	HasPeople     bool             `json:"has_people"`
	HasAnimals    bool             `json:"has_animals"`
	HasVehicles   bool             `json:"has_vehicles"`
	HasFood       bool             `json:"has_food"`
	HasText       bool             `json:"has_text"`
}

type DetectedObject struct {
	Label      string     `json:"label"`
	Confidence float64    `json:"confidence"`
	BoundingBox *BoundingBox `json:"bounding_box,omitempty"`
	Category   ObjectCategory `json:"category"`
}

type BoundingBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type ObjectCategory string
const (
	CategoryPerson   ObjectCategory = "person"
	CategoryAnimal   ObjectCategory = "animal"
	CategoryVehicle  ObjectCategory = "vehicle"
	CategoryFood     ObjectCategory = "food"
	CategoryText     ObjectCategory = "text"
	CategoryObject   ObjectCategory = "object"
)

// QualityAssessment evaluates image quality
type QualityAssessment struct {
	OverallScore     float64           `json:"overall_score"`
	TechnicalQuality TechnicalQuality  `json:"technical_quality"`
	AestheticQuality AestheticQuality  `json:"aesthetic_quality"`
	Defects          []QualityDefect   `json:"defects"`
	Recommendations  []string          `json:"recommendations"`
}

type TechnicalQuality struct {
	SharpnessScore   float64 `json:"sharpness_score"`
	NoiseLevel       float64 `json:"noise_level"`
	ExposureScore    float64 `json:"exposure_score"`
	ColorBalance     float64 `json:"color_balance"`
	ContrastScore    float64 `json:"contrast_score"`
	SaturationScore  float64 `json:"saturation_score"`
}

type AestheticQuality struct {
	CompositionScore  float64         `json:"composition_score"`
	ColorHarmony      float64         `json:"color_harmony"`
	SubjectProminence float64         `json:"subject_prominence"`
	RuleOfThirds      bool            `json:"rule_of_thirds"`
	SymmetryScore     float64         `json:"symmetry_score"`
	DepthOfField      DepthOfFieldType `json:"depth_of_field"`
}

type DepthOfFieldType string
const (
	DOFShallow DepthOfFieldType = "shallow"
	DOFDeep    DepthOfFieldType = "deep"
	DOFMedium  DepthOfFieldType = "medium"
)

type QualityDefect struct {
	Type        DefectType `json:"type"`
	Severity    float64    `json:"severity"`
	Description string     `json:"description"`
	Location    *BoundingBox `json:"location,omitempty"`
}

type DefectType string
const (
	DefectBlur        DefectType = "blur"
	DefectNoise       DefectType = "noise"
	DefectOverexposed DefectType = "overexposed"
	DefectUnderexposed DefectType = "underexposed"
	DefectArtifacts   DefectType = "artifacts"
)

// StyleClassification determines image style/type
type StyleClassification struct {
	PrimaryStyle    ImageStyle      `json:"primary_style"`
	Confidence      float64         `json:"confidence"`
	SecondaryStyles []StyleScore    `json:"secondary_styles"`
	IsScreenshot    bool            `json:"is_screenshot"`
	IsGenerated     bool            `json:"is_generated"`
	IsEdited        bool            `json:"is_edited"`
	PhotoType       PhotoType       `json:"photo_type"`
}

type StyleScore struct {
	Style      ImageStyle `json:"style"`
	Confidence float64    `json:"confidence"`
}

type ImageStyle string
const (
	StylePhotography ImageStyle = "photography"
	StyleScreenshot  ImageStyle = "screenshot"
	StyleGraphic     ImageStyle = "graphic"
	StyleDocument    ImageStyle = "document"
	StyleArt         ImageStyle = "art"
	StyleDiagram     ImageStyle = "diagram"
	StyleLogo        ImageStyle = "logo"
	StyleIcon        ImageStyle = "icon"
)

type PhotoType string
const (
	PhotoPortrait   PhotoType = "portrait"
	PhotoLandscape  PhotoType = "landscape"
	PhotoMacro      PhotoType = "macro"
	PhotoStreet     PhotoType = "street"
	PhotoArchitecture PhotoType = "architecture"
	PhotoNature     PhotoType = "nature"
	PhotoSports     PhotoType = "sports"
	PhotoEvent      PhotoType = "event"
)

// FaceDetectionResult contains face analysis (privacy-aware)
type FaceDetectionResult struct {
	FaceCount        int              `json:"face_count"`
	HasFaces         bool             `json:"has_faces"`
	FaceGroups       []FaceGroup      `json:"face_groups,omitempty"`
	Demographics     *Demographics    `json:"demographics,omitempty"`
	IsGroupPhoto     bool             `json:"is_group_photo"`
	IsPortrait       bool             `json:"is_portrait"`
	PrivacyProtected bool             `json:"privacy_protected"`
}

type FaceGroup struct {
	ID           string   `json:"id"`
	FaceCount    int      `json:"face_count"`
	Confidence   float64  `json:"confidence"`
	Anonymous    bool     `json:"anonymous"`
}

type Demographics struct {
	AgeGroups      map[AgeGroup]int    `json:"age_groups"`
	GenderDistribution map[Gender]int   `json:"gender_distribution"`
	EmotionAnalysis map[Emotion]float64 `json:"emotion_analysis"`
}

type AgeGroup string
const (
	AgeChild     AgeGroup = "child"
	AgeTeenager  AgeGroup = "teenager"
	AgeAdult     AgeGroup = "adult"
	AgeSenior    AgeGroup = "senior"
)

type Gender string
const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
	GenderOther  Gender = "other"
)

type Emotion string
const (
	EmotionHappy    Emotion = "happy"
	EmotionSad      Emotion = "sad"
	EmotionSurprised Emotion = "surprised"
	EmotionAngry    Emotion = "angry"
	EmotionNeutral  Emotion = "neutral"
)

// ContentAnalysis provides deeper content understanding
type ContentAnalysis struct {
	TextDetection     *TextDetection      `json:"text_detection,omitempty"`
	LandmarkDetection *LandmarkDetection  `json:"landmark_detection,omitempty"`
	ActivityDetection *ActivityDetection  `json:"activity_detection,omitempty"`
	EventDetection    *EventDetection     `json:"event_detection,omitempty"`
	ContextualTags    []ContextualTag     `json:"contextual_tags"`
}

type TextDetection struct {
	HasText      bool           `json:"has_text"`
	TextRegions  []TextRegion   `json:"text_regions"`
	Language     string         `json:"language"`
	DocumentType DocumentType   `json:"document_type"`
}

type TextRegion struct {
	Text        string      `json:"text"`
	Confidence  float64     `json:"confidence"`
	BoundingBox BoundingBox `json:"bounding_box"`
}

type DocumentType string
const (
	DocNone        DocumentType = "none"
	DocReceipt     DocumentType = "receipt"
	DocMenu        DocumentType = "menu"
	DocSign        DocumentType = "sign"
	DocBusinessCard DocumentType = "business_card"
	DocDocument    DocumentType = "document"
)

type LandmarkDetection struct {
	HasLandmarks bool       `json:"has_landmarks"`
	Landmarks    []Landmark `json:"landmarks"`
	Location     *Location  `json:"location,omitempty"`
}

type Landmark struct {
	Name        string    `json:"name"`
	Confidence  float64   `json:"confidence"`
	Category    string    `json:"category"`
	Location    *Location `json:"location,omitempty"`
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
	City      string  `json:"city"`
	Country   string  `json:"country"`
}

type ActivityDetection struct {
	Activities []Activity `json:"activities"`
	Setting    string     `json:"setting"`
	Event      string     `json:"event"`
}

type Activity struct {
	Name       string  `json:"name"`
	Confidence float64 `json:"confidence"`
	Category   string  `json:"category"`
}

type EventDetection struct {
	EventType   EventType `json:"event_type"`
	Confidence  float64   `json:"confidence"`
	Indicators  []string  `json:"indicators"`
	TimeContext string    `json:"time_context"`
}

type EventType string
const (
	EventParty     EventType = "party"
	EventWedding   EventType = "wedding"
	EventVacation  EventType = "vacation"
	EventBirthday  EventType = "birthday"
	EventGraduation EventType = "graduation"
	EventSports    EventType = "sports"
	EventConcert   EventType = "concert"
	EventNone      EventType = "none"
)

type ContextualTag struct {
	Tag        string  `json:"tag"`
	Confidence float64 `json:"confidence"`
	Category   string  `json:"category"`
	Source     string  `json:"source"`
}

// Tag represents a hierarchical tag
type Tag struct {
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
	Hierarchy  []string `json:"hierarchy"`
	Source     string  `json:"source"`
}

// RecommendedAction suggests actions based on analysis
type RecommendedAction struct {
	Action      ActionType `json:"action"`
	Reason      string     `json:"reason"`
	Confidence  float64    `json:"confidence"`
	Priority    int        `json:"priority"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

type ActionType string
const (
	ActionArchive      ActionType = "archive"
	ActionEnhance      ActionType = "enhance"
	ActionCrop         ActionType = "crop"
	ActionRotate       ActionType = "rotate"
	ActionTag          ActionType = "tag"
	ActionOrganize     ActionType = "organize"
	ActionDelete       ActionType = "delete"
	ActionFavorite     ActionType = "favorite"
)

// Interface definitions for ML components
type ObjectDetector interface {
	DetectObjects(ctx context.Context, imagePath string) (*ObjectDetectionResult, error)
	GetSupportedObjects() []string
	Configure(config map[string]interface{}) error
}

type QualityAssessor interface {
	AssessQuality(ctx context.Context, imagePath string) (*QualityAssessment, error)
	GetQualityMetrics() []string
	Configure(config map[string]interface{}) error
}

type StyleClassifier interface {
	ClassifyStyle(ctx context.Context, imagePath string) (*StyleClassification, error)
	GetSupportedStyles() []ImageStyle
	Configure(config map[string]interface{}) error
}

type FaceDetector interface {
	DetectFaces(ctx context.Context, imagePath string) (*FaceDetectionResult, error)
	SetPrivacyMode(enabled bool)
	Configure(config map[string]interface{}) error
}

type ContentAnalyzer interface {
	AnalyzeContent(ctx context.Context, imagePath string) (*ContentAnalysis, error)
	GetAnalysisCapabilities() []string
	Configure(config map[string]interface{}) error
}

type PipelineCache interface {
	Get(key string) (*ComprehensiveAnalysis, bool)
	Set(key string, analysis *ComprehensiveAnalysis, ttl time.Duration)
	Delete(key string)
	Clear()
}

// PipelineMetrics tracks pipeline performance
type PipelineMetrics struct {
	TotalAnalyses     int64
	SuccessfulAnalyses int64
	FailedAnalyses    int64
	AverageProcessingTime time.Duration
	ModelPerformance  map[string]*ModelMetrics
	CacheHitRate      float64
	mutex             sync.RWMutex
}

type ModelMetrics struct {
	RequestCount    int64
	SuccessCount    int64
	FailureCount    int64
	AverageLatency  time.Duration
	AccuracyScore   float64
	LastUpdated     time.Time
}

// NewMLPipeline creates a new ML pipeline
func NewMLPipeline(config PipelineConfig) *MLPipeline {
	return &MLPipeline{
		config:  config,
		metrics: &PipelineMetrics{
			ModelPerformance: make(map[string]*ModelMetrics),
		},
	}
}

// AnalyzeImage performs comprehensive analysis on an image
func (p *MLPipeline) AnalyzeImage(ctx context.Context, imagePath string, imageFile *models.ImageFile) (*ComprehensiveAnalysis, error) {
	start := time.Now()

	// Check cache first
	if p.config.CacheResults {
		if cached, found := p.cache.Get(imagePath); found {
			return cached, nil
		}
	}

	analysis := &ComprehensiveAnalysis{
		ImageID:   fmt.Sprintf("%d", imageFile.ID),
		Timestamp: time.Now(),
	}

	// Use semaphore to limit concurrent model execution
	sem := make(chan struct{}, p.config.MaxConcurrentModels)
	var wg sync.WaitGroup
	var analysisErrors []error
	var mu sync.Mutex

	// Scene Classification
	if p.config.EnableSceneClassification && p.sceneClassifier != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if result, err := p.classifyScene(ctx, imagePath); err != nil {
				mu.Lock()
				analysisErrors = append(analysisErrors, fmt.Errorf("scene classification: %w", err))
				mu.Unlock()
			} else {
				mu.Lock()
				analysis.SceneClassification = result
				mu.Unlock()
			}
		}()
	}

	// Object Detection
	if p.config.EnableObjectDetection && p.objectDetector != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if result, err := p.objectDetector.DetectObjects(ctx, imagePath); err != nil {
				mu.Lock()
				analysisErrors = append(analysisErrors, fmt.Errorf("object detection: %w", err))
				mu.Unlock()
			} else {
				mu.Lock()
				analysis.ObjectDetection = result
				mu.Unlock()
			}
		}()
	}

	// Quality Assessment
	if p.config.EnableQualityAssessment && p.qualityAssessor != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if result, err := p.qualityAssessor.AssessQuality(ctx, imagePath); err != nil {
				mu.Lock()
				analysisErrors = append(analysisErrors, fmt.Errorf("quality assessment: %w", err))
				mu.Unlock()
			} else {
				mu.Lock()
				analysis.QualityAssessment = result
				mu.Unlock()
			}
		}()
	}

	// Style Classification
	if p.config.EnableStyleClassification && p.styleClassifier != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if result, err := p.styleClassifier.ClassifyStyle(ctx, imagePath); err != nil {
				mu.Lock()
				analysisErrors = append(analysisErrors, fmt.Errorf("style classification: %w", err))
				mu.Unlock()
			} else {
				mu.Lock()
				analysis.StyleClassification = result
				mu.Unlock()
			}
		}()
	}

	// Face Detection (privacy-aware)
	if p.config.EnableFaceDetection && p.faceDetector != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if result, err := p.faceDetector.DetectFaces(ctx, imagePath); err != nil {
				mu.Lock()
				analysisErrors = append(analysisErrors, fmt.Errorf("face detection: %w", err))
				mu.Unlock()
			} else {
				mu.Lock()
				analysis.FaceDetection = result
				mu.Unlock()
			}
		}()
	}

	// Content Analysis
	if p.config.EnableContentAnalysis && p.contentAnalyzer != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			if result, err := p.contentAnalyzer.AnalyzeContent(ctx, imagePath); err != nil {
				mu.Lock()
				analysisErrors = append(analysisErrors, fmt.Errorf("content analysis: %w", err))
				mu.Unlock()
			} else {
				mu.Lock()
				analysis.ContentAnalysis = result
				mu.Unlock()
			}
		}()
	}

	// Wait for all analyses to complete
	wg.Wait()

	// Generate overall insights
	p.generateOverallInsights(analysis)

	analysis.ProcessingTime = time.Since(start)

	// Cache results if enabled
	if p.config.CacheResults {
		p.cache.Set(imagePath, analysis, p.config.CacheTTL)
	}

	// Update metrics
	p.updateMetrics(analysis, analysisErrors)

	// Return partial results even if some analyses failed
	if len(analysisErrors) > 0 && len(analysisErrors) == p.countEnabledAnalyses() {
		return nil, fmt.Errorf("all analyses failed: %v", analysisErrors)
	}

	return analysis, nil
}

// Helper methods

func (p *MLPipeline) classifyScene(ctx context.Context, imagePath string) (*SceneClassification, error) {
	// This would integrate with the existing classification provider
	// For now, we'll create a placeholder that adapts the existing interface
	result, err := p.sceneClassifier.ClassifyImage(ctx, imagePath)
	if err != nil {
		return nil, err
	}

	// Convert to our enhanced format
	sceneClass := &SceneClassification{
		PrimaryScene: result,
		Confidence:   0.8, // Default confidence since we only get string result
		Environment:  p.inferEnvironment(result),
		TimeOfDay:    p.inferTimeOfDay(imagePath),
		Setting:      p.inferSetting(result),
	}

	return sceneClass, nil
}

func (p *MLPipeline) inferEnvironment(scene string) EnvironmentType {
	indoorScenes := map[string]bool{
		"interior": true, "office": true, "kitchen": true, "bedroom": true,
		"bathroom": true, "living_room": true, "restaurant": true,
	}

	if indoorScenes[scene] {
		return EnvIndoor
	}

	outdoorScenes := map[string]bool{
		"landscape": true, "nature": true, "beach": true, "mountain": true,
		"street": true, "park": true, "garden": true,
	}

	if outdoorScenes[scene] {
		return EnvOutdoor
	}

	return EnvUnknown
}

func (p *MLPipeline) inferTimeOfDay(imagePath string) TimeOfDay {
	// This would analyze image brightness, shadows, color temperature
	// For now, return unknown
	return TimeUnknown
}

func (p *MLPipeline) inferSetting(scene string) SettingType {
	settingMap := map[string]SettingType{
		"nature":     SettingNature,
		"landscape":  SettingNature,
		"street":     SettingUrban,
		"office":     SettingOffice,
		"restaurant": SettingRestaurant,
		"home":       SettingHome,
	}

	if setting, exists := settingMap[scene]; exists {
		return setting
	}

	return SettingUnknown
}

func (p *MLPipeline) generateOverallInsights(analysis *ComprehensiveAnalysis) {
	var allTags []Tag
	var actions []RecommendedAction

	// Aggregate tags from all analyses
	if analysis.SceneClassification != nil {
		allTags = append(allTags, Tag{
			Name:       analysis.SceneClassification.PrimaryScene,
			Category:   "scene",
			Confidence: analysis.SceneClassification.Confidence,
			Source:     "scene_classification",
		})
	}

	if analysis.ObjectDetection != nil {
		for _, obj := range analysis.ObjectDetection.Objects {
			allTags = append(allTags, Tag{
				Name:       obj.Label,
				Category:   string(obj.Category),
				Confidence: obj.Confidence,
				Source:     "object_detection",
			})
		}
	}

	if analysis.StyleClassification != nil {
		allTags = append(allTags, Tag{
			Name:       string(analysis.StyleClassification.PrimaryStyle),
			Category:   "style",
			Confidence: analysis.StyleClassification.Confidence,
			Source:     "style_classification",
		})
	}

	// Generate recommendations based on analysis
	if analysis.QualityAssessment != nil {
		if analysis.QualityAssessment.OverallScore < 0.5 {
			actions = append(actions, RecommendedAction{
				Action:     ActionArchive,
				Reason:     "Low quality image detected",
				Confidence: 0.8,
				Priority:   2,
			})
		}

		if analysis.QualityAssessment.OverallScore > 0.8 {
			actions = append(actions, RecommendedAction{
				Action:     ActionFavorite,
				Reason:     "High quality image detected",
				Confidence: 0.9,
				Priority:   1,
			})
		}
	}

	if analysis.StyleClassification != nil && analysis.StyleClassification.IsScreenshot {
		actions = append(actions, RecommendedAction{
			Action:     ActionOrganize,
			Reason:     "Screenshot detected - consider organizing separately",
			Confidence: 0.9,
			Priority:   3,
			Parameters: map[string]interface{}{
				"suggested_folder": "Screenshots",
			},
		})
	}

	analysis.OverallTags = allTags
	analysis.RecommendedActions = actions

	// Calculate overall confidence
	var totalConfidence float64
	var count int

	for _, tag := range allTags {
		totalConfidence += tag.Confidence
		count++
	}

	if count > 0 {
		analysis.ConfidenceScore = totalConfidence / float64(count)
	}
}

func (p *MLPipeline) countEnabledAnalyses() int {
	count := 0
	if p.config.EnableSceneClassification {
		count++
	}
	if p.config.EnableObjectDetection {
		count++
	}
	if p.config.EnableQualityAssessment {
		count++
	}
	if p.config.EnableStyleClassification {
		count++
	}
	if p.config.EnableFaceDetection {
		count++
	}
	if p.config.EnableContentAnalysis {
		count++
	}
	return count
}

func (p *MLPipeline) updateMetrics(analysis *ComprehensiveAnalysis, errors []error) {
	p.metrics.mutex.Lock()
	defer p.metrics.mutex.Unlock()

	p.metrics.TotalAnalyses++
	if len(errors) == 0 {
		p.metrics.SuccessfulAnalyses++
	} else {
		p.metrics.FailedAnalyses++
	}

	// Update average processing time
	if p.metrics.AverageProcessingTime == 0 {
		p.metrics.AverageProcessingTime = analysis.ProcessingTime
	} else {
		p.metrics.AverageProcessingTime = (p.metrics.AverageProcessingTime + analysis.ProcessingTime) / 2
	}
}

// GetMetrics returns current pipeline metrics
func (p *MLPipeline) GetMetrics() *PipelineMetrics {
	p.metrics.mutex.RLock()
	defer p.metrics.mutex.RUnlock()

	// Create a copy to avoid race conditions
	metrics := *p.metrics
	return &metrics
}

// Configure updates pipeline configuration
func (p *MLPipeline) Configure(config PipelineConfig) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.config = config
	return nil
}

// DefaultPipelineConfig returns a sensible default configuration
func DefaultPipelineConfig() PipelineConfig {
	return PipelineConfig{
		EnableSceneClassification: true,
		EnableObjectDetection:     true,
		EnableQualityAssessment:   true,
		EnableStyleClassification: true,
		EnableFaceDetection:       false, // Disabled by default for privacy
		EnableContentAnalysis:     true,

		MinSceneConfidence:  0.3,
		MinObjectConfidence: 0.5,
		MinQualityConfidence: 0.4,
		MinStyleConfidence:  0.4,
		MinFaceConfidence:   0.6,

		MaxConcurrentModels: 3,
		RequestTimeout:      30 * time.Second,
		CacheResults:        true,
		CacheTTL:            24 * time.Hour,

		EnableEnsembleMethods: false,
		EnsembleWeights: map[string]float64{
			"scene":   1.0,
			"object":  1.0,
			"quality": 0.8,
			"style":   1.0,
		},

		ProcessLocally:    true,
		EncryptFaceData:   true,
		AnonymizeFaceData: true,
	}
}