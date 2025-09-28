package cqrs

import (
	"context"
	"fmt"
	"time"

	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
)

// Stub interfaces for CQRS (experimental/unused code)
type FinderService interface {
	StartScan(ctx context.Context, scanPass *models.ScanPass) error
}

type ClassificationService interface {
	ClassifyImage(ctx context.Context, imagePath string, modelID string) (*ClassificationResult, error)
}

type ComparisonService interface {
	CompareImages(ctx context.Context, image1, image2 *models.ImageFile, algorithm string) (float64, error)
}

type EventBus interface {
	Publish(event Event)
}

type Event struct {
	Type      string
	Data      interface{}
	UserID    string
	Timestamp time.Time
}

type ClassificationResult struct {
	Category   string
	Confidence float64
}

// Command Handlers

// StartScanCommandHandler handles start scan commands
type StartScanCommandHandler struct {
	scanDAO    interfaces.ScanPassDAO
	finderSvc  FinderService
	eventBus   EventBus
}

// NewStartScanCommandHandler creates a new start scan command handler
func NewStartScanCommandHandler(scanDAO interfaces.ScanPassDAO, finderSvc FinderService, eventBus EventBus) *StartScanCommandHandler {
	return &StartScanCommandHandler{
		scanDAO:   scanDAO,
		finderSvc: finderSvc,
		eventBus:  eventBus,
	}
}

// Handle processes a start scan command
func (h *StartScanCommandHandler) Handle(ctx context.Context, command Command) error {
	cmd, ok := command.(*StartScanCommand)
	if !ok {
		return NewCommandError(command.GetID(), "invalid command type", nil)
	}

	// Create scan pass
	scanPass := &models.ScanPass{
		Path:          cmd.Path,
		Recursive:     cmd.Recursive,
		IncludeHidden: cmd.IncludeHidden,
		SizeThreshold: cmd.SizeThreshold,
		Status:        models.ScanStatusStarted,
		StartedAt:     time.Now(),
		CreatedBy:     cmd.GetUserID(),
	}

	if err := h.scanDAO.Create(scanPass); err != nil {
		return NewCommandError(cmd.GetID(), "failed to create scan pass", err)
	}

	// Publish scan started event
	h.eventBus.Publish(Event{
		Type:      "scan_started",
		Data:      scanPass,
		UserID:    cmd.GetUserID(),
		Timestamp: time.Now(),
	})

	// Start the actual scan process asynchronously
	go func() {
		if err := h.finderSvc.StartScan(ctx, scanPass); err != nil {
			scanPass.Status = models.ScanStatusFailed
			scanPass.ErrorMessage = err.Error()
			h.scanDAO.Update(scanPass)

			h.eventBus.Publish(Event{
				Type:      "scan_failed",
				Data:      scanPass,
				UserID:    cmd.GetUserID(),
				Timestamp: time.Now(),
			})
		}
	}()

	return nil
}

// CanHandle returns true if this handler can process the command type
func (h *StartScanCommandHandler) CanHandle(commandType string) bool {
	return commandType == "start_scan"
}

// ClassifyImageCommandHandler handles image classification commands
type ClassifyImageCommandHandler struct {
	imageDAO      interfaces.ImageFileDAO
	classifierSvc ClassificationService
	eventBus      EventBus
}

// NewClassifyImageCommandHandler creates a new classify image command handler
func NewClassifyImageCommandHandler(imageDAO interfaces.ImageFileDAO, classifierSvc ClassificationService, eventBus EventBus) *ClassifyImageCommandHandler {
	return &ClassifyImageCommandHandler{
		imageDAO:      imageDAO,
		classifierSvc: classifierSvc,
		eventBus:      eventBus,
	}
}

// Handle processes a classify image command
func (h *ClassifyImageCommandHandler) Handle(ctx context.Context, command Command) error {
	cmd, ok := command.(*ClassifyImageCommand)
	if !ok {
		return NewCommandError(command.GetID(), "invalid command type", nil)
	}

	// Get image by ID or path
	var image *models.ImageFile
	var err error

	if cmd.ImageID != "" {
		image, err = h.imageDAO.GetByID(cmd.ImageID)
	} else {
		image, err = h.imageDAO.GetByPath(cmd.ImagePath)
	}

	if err != nil {
		return NewCommandError(cmd.GetID(), "failed to get image", err)
	}

	// Classify the image
	classification, err := h.classifierSvc.ClassifyImage(ctx, image.Path, cmd.ModelID)
	if err != nil {
		return NewCommandError(cmd.GetID(), "failed to classify image", err)
	}

	// Update image with classification
	image.Classification = classification.Category
	image.ClassificationConfidence = classification.Confidence
	image.ClassifiedAt = time.Now()

	if err := h.imageDAO.Update(image); err != nil {
		return NewCommandError(cmd.GetID(), "failed to update image classification", err)
	}

	// Publish classification completed event
	h.eventBus.Publish(Event{
		Type: "image_classified",
		Data: map[string]interface{}{
			"image_id":       image.ID,
			"classification": classification,
		},
		UserID:    cmd.GetUserID(),
		Timestamp: time.Now(),
	})

	return nil
}

// CanHandle returns true if this handler can process the command type
func (h *ClassifyImageCommandHandler) CanHandle(commandType string) bool {
	return commandType == "classify_image"
}

// CompareImagesCommandHandler handles image comparison commands
type CompareImagesCommandHandler struct {
	imageDAO    interfaces.ImageFileDAO
	matchDAO    interfaces.PotentialMatchDAO
	compareSvc  ComparisonService
	eventBus    EventBus
}

// NewCompareImagesCommandHandler creates a new compare images command handler
func NewCompareImagesCommandHandler(imageDAO interfaces.ImageFileDAO, matchDAO interfaces.PotentialMatchDAO, compareSvc ComparisonService, eventBus EventBus) *CompareImagesCommandHandler {
	return &CompareImagesCommandHandler{
		imageDAO:   imageDAO,
		matchDAO:   matchDAO,
		compareSvc: compareSvc,
		eventBus:   eventBus,
	}
}

// Handle processes a compare images command
func (h *CompareImagesCommandHandler) Handle(ctx context.Context, command Command) error {
	cmd, ok := command.(*CompareImagesCommand)
	if !ok {
		return NewCommandError(command.GetID(), "invalid command type", nil)
	}

	// Get both images
	image1, err := h.imageDAO.GetByID(cmd.Image1ID)
	if err != nil {
		return NewCommandError(cmd.GetID(), "failed to get first image", err)
	}

	image2, err := h.imageDAO.GetByID(cmd.Image2ID)
	if err != nil {
		return NewCommandError(cmd.GetID(), "failed to get second image", err)
	}

	// Compare images
	similarity, err := h.compareSvc.CompareImages(ctx, image1, image2, cmd.Algorithm)
	if err != nil {
		return NewCommandError(cmd.GetID(), "failed to compare images", err)
	}

	// If similarity is above threshold, create potential match
	if similarity >= cmd.Threshold {
		match := &models.PotentialMatch{
			Image1ID:   image1.ID,
			Image2ID:   image2.ID,
			Similarity: similarity,
			Algorithm:  cmd.Algorithm,
			CreatedAt:  time.Now(),
			Status:     models.MatchStatusPending,
		}

		if err := h.matchDAO.Create(match); err != nil {
			return NewCommandError(cmd.GetID(), "failed to create potential match", err)
		}

		// Publish match found event
		h.eventBus.Publish(Event{
			Type: "potential_match_found",
			Data: match,
			UserID:    cmd.GetUserID(),
			Timestamp: time.Now(),
		})
	}

	// Publish comparison completed event
	h.eventBus.Publish(Event{
		Type: "images_compared",
		Data: map[string]interface{}{
			"image1_id":  image1.ID,
			"image2_id":  image2.ID,
			"similarity": similarity,
			"threshold":  cmd.Threshold,
		},
		UserID:    cmd.GetUserID(),
		Timestamp: time.Now(),
	})

	return nil
}

// CanHandle returns true if this handler can process the command type
func (h *CompareImagesCommandHandler) CanHandle(commandType string) bool {
	return commandType == "compare_images"
}

// Query Handlers

// GetScanStatusQueryHandler handles scan status queries
type GetScanStatusQueryHandler struct {
	scanDAO interfaces.ScanPassDAO
}

// NewGetScanStatusQueryHandler creates a new get scan status query handler
func NewGetScanStatusQueryHandler(scanDAO interfaces.ScanPassDAO) *GetScanStatusQueryHandler {
	return &GetScanStatusQueryHandler{
		scanDAO: scanDAO,
	}
}

// Handle processes a get scan status query
func (h *GetScanStatusQueryHandler) Handle(ctx context.Context, query Query) (interface{}, error) {
	q, ok := query.(*GetScanStatusQuery)
	if !ok {
		return nil, fmt.Errorf("invalid query type")
	}

	scanPass, err := h.scanDAO.GetByID(q.ScanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get scan pass: %w", err)
	}

	return &ScanStatusResult{
		ScanID:        scanPass.ID,
		Status:        string(scanPass.Status),
		Path:          scanPass.Path,
		FilesFound:    scanPass.FilesFound,
		FilesScanned:  scanPass.FilesScanned,
		StartedAt:     scanPass.StartedAt,
		CompletedAt:   scanPass.CompletedAt,
		ErrorMessage:  scanPass.ErrorMessage,
	}, nil
}

// CanHandle returns true if this handler can process the query type
func (h *GetScanStatusQueryHandler) CanHandle(queryType string) bool {
	return queryType == "get_scan_status"
}

// GetImageQueryHandler handles get image queries
type GetImageQueryHandler struct {
	imageDAO interfaces.ImageFileDAO
}

// NewGetImageQueryHandler creates a new get image query handler
func NewGetImageQueryHandler(imageDAO interfaces.ImageFileDAO) *GetImageQueryHandler {
	return &GetImageQueryHandler{
		imageDAO: imageDAO,
	}
}

// Handle processes a get image query
func (h *GetImageQueryHandler) Handle(ctx context.Context, query Query) (interface{}, error) {
	q, ok := query.(*GetImageQuery)
	if !ok {
		return nil, fmt.Errorf("invalid query type")
	}

	image, err := h.imageDAO.GetByID(q.ImageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}

	return &ImageResult{
		ID:                       image.ID,
		Path:                     image.Path,
		Filename:                 image.Filename,
		Size:                     image.Size,
		ModTime:                  image.ModTime,
		Hash:                     image.Hash,
		Classification:           image.Classification,
		ClassificationConfidence: image.ClassificationConfidence,
		CreatedAt:                image.CreatedAt,
		UpdatedAt:                image.UpdatedAt,
	}, nil
}

// CanHandle returns true if this handler can process the query type
func (h *GetImageQueryHandler) CanHandle(queryType string) bool {
	return queryType == "get_image"
}

// SearchImagesQueryHandler handles image search queries
type SearchImagesQueryHandler struct {
	imageDAO interfaces.ImageFileDAO
}

// NewSearchImagesQueryHandler creates a new search images query handler
func NewSearchImagesQueryHandler(imageDAO interfaces.ImageFileDAO) *SearchImagesQueryHandler {
	return &SearchImagesQueryHandler{
		imageDAO: imageDAO,
	}
}

// Handle processes a search images query
func (h *SearchImagesQueryHandler) Handle(ctx context.Context, query Query) (interface{}, error) {
	q, ok := query.(*SearchImagesQuery)
	if !ok {
		return nil, fmt.Errorf("invalid query type")
	}

	images, total, err := h.imageDAO.Search(q.Criteria, q.Limit, q.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search images: %w", err)
	}

	var results []ImageResult
	for _, image := range images {
		results = append(results, ImageResult{
			ID:                       image.ID,
			Path:                     image.Path,
			Filename:                 image.Filename,
			Size:                     image.Size,
			ModTime:                  image.ModTime,
			Hash:                     image.Hash,
			Classification:           image.Classification,
			ClassificationConfidence: image.ClassificationConfidence,
			CreatedAt:                image.CreatedAt,
			UpdatedAt:                image.UpdatedAt,
		})
	}

	return &SearchImagesResult{
		Images: results,
		Total:  total,
		Limit:  q.Limit,
		Offset: q.Offset,
	}, nil
}

// CanHandle returns true if this handler can process the query type
func (h *SearchImagesQueryHandler) CanHandle(queryType string) bool {
	return queryType == "search_images"
}

// GetDuplicatesQueryHandler handles get duplicates queries
type GetDuplicatesQueryHandler struct {
	matchDAO interfaces.PotentialMatchDAO
}

// NewGetDuplicatesQueryHandler creates a new get duplicates query handler
func NewGetDuplicatesQueryHandler(matchDAO interfaces.PotentialMatchDAO) *GetDuplicatesQueryHandler {
	return &GetDuplicatesQueryHandler{
		matchDAO: matchDAO,
	}
}

// Handle processes a get duplicates query
func (h *GetDuplicatesQueryHandler) Handle(ctx context.Context, query Query) (interface{}, error) {
	q, ok := query.(*GetDuplicatesQuery)
	if !ok {
		return nil, fmt.Errorf("invalid query type")
	}

	matches, total, err := h.matchDAO.GetMatches(q.ScanID, q.Status, q.Limit, q.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get duplicates: %w", err)
	}

	var results []DuplicateResult
	for _, match := range matches {
		results = append(results, DuplicateResult{
			ID:         match.ID,
			Image1ID:   match.Image1ID,
			Image2ID:   match.Image2ID,
			Similarity: match.Similarity,
			Algorithm:  match.Algorithm,
			Status:     string(match.Status),
			CreatedAt:  match.CreatedAt,
			ReviewedAt: match.ReviewedAt,
		})
	}

	return &GetDuplicatesResult{
		Duplicates: results,
		Total:      total,
		Limit:      q.Limit,
		Offset:     q.Offset,
	}, nil
}

// CanHandle returns true if this handler can process the query type
func (h *GetDuplicatesQueryHandler) CanHandle(queryType string) bool {
	return queryType == "get_duplicates"
}

// Result Types

// ScanStatusResult represents scan status query result
type ScanStatusResult struct {
	ScanID        string     `json:"scan_id"`
	Status        string     `json:"status"`
	Path          string     `json:"path"`
	FilesFound    int        `json:"files_found"`
	FilesScanned  int        `json:"files_scanned"`
	StartedAt     time.Time  `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	ErrorMessage  string     `json:"error_message,omitempty"`
}

// ImageResult represents image query result
type ImageResult struct {
	ID                       string    `json:"id"`
	Path                     string    `json:"path"`
	Filename                 string    `json:"filename"`
	Size                     int64     `json:"size"`
	ModTime                  time.Time `json:"mod_time"`
	Hash                     string    `json:"hash"`
	Classification           string    `json:"classification"`
	ClassificationConfidence float64   `json:"classification_confidence"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// SearchImagesResult represents search images query result
type SearchImagesResult struct {
	Images []ImageResult `json:"images"`
	Total  int64         `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}

// DuplicateResult represents duplicate query result
type DuplicateResult struct {
	ID         string     `json:"id"`
	Image1ID   string     `json:"image1_id"`
	Image2ID   string     `json:"image2_id"`
	Similarity float64    `json:"similarity"`
	Algorithm  string     `json:"algorithm"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
}

// GetDuplicatesResult represents get duplicates query result
type GetDuplicatesResult struct {
	Duplicates []DuplicateResult `json:"duplicates"`
	Total      int64             `json:"total"`
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
}