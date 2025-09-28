package automation

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// workItem represents a work item for batch processing
type workItem struct {
	target Target
	action Action
}

// BatchOperationEngine handles intelligent batch operations with rule-based actions
type BatchOperationEngine struct {
	ruleEngine      *RuleEngine
	undoManager     *UndoManager
	progressTracker *ProgressTracker
	logger          *slog.Logger
	config          BatchConfig
	mutex           sync.RWMutex
}

type BatchConfig struct {
	MaxConcurrentOps    int           `json:"max_concurrent_ops"`
	MaxBatchSize        int           `json:"max_batch_size"`
	OperationTimeout    time.Duration `json:"operation_timeout"`
	EnableUndo          bool          `json:"enable_undo"`
	UndoRetentionPeriod time.Duration `json:"undo_retention_period"`
	DryRunMode          bool          `json:"dry_run_mode"`
	ConfirmationRequired bool          `json:"confirmation_required"`
}

// Core batch operation structures
type BatchOperation struct {
	ID          string                 `json:"id"`
	Type        OperationType          `json:"type"`
	Status      OperationStatus        `json:"status"`
	Description string                 `json:"description"`
	Rules       []Rule                 `json:"rules"`
	Actions     []Action               `json:"actions"`
	Targets     []Target               `json:"targets"`
	Progress    OperationProgress      `json:"progress"`
	Results     OperationResults       `json:"results"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	CreatedBy   string                 `json:"created_by"`
	DryRun      bool                   `json:"dry_run"`
}

type OperationType string

const (
	OpTypeDuplicateCleanup    OperationType = "duplicate_cleanup"
	OpTypeFileOrganization    OperationType = "file_organization"
	OpTypeQualityOptimization OperationType = "quality_optimization"
	OpTypeMetadataUpdate      OperationType = "metadata_update"
	OpTypeBulkClassification  OperationType = "bulk_classification"
	OpTypeStorageOptimization OperationType = "storage_optimization"
	OpTypeCustom              OperationType = "custom"
)

type OperationStatus string

const (
	StatusPending    OperationStatus = "pending"
	StatusRunning    OperationStatus = "running"
	StatusPaused     OperationStatus = "paused"
	StatusCompleted  OperationStatus = "completed"
	StatusFailed     OperationStatus = "failed"
	StatusCancelled  OperationStatus = "cancelled"
)

type Rule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Conditions  []Condition            `json:"conditions"`
	Actions     []Action               `json:"actions"`
	Priority    int                    `json:"priority"`
	Enabled     bool                   `json:"enabled"`
	Metadata    map[string]interface{} `json:"metadata"`
}

type Condition struct {
	Field     string      `json:"field"`
	Operator  string      `json:"operator"`
	Value     interface{} `json:"value"`
	Negated   bool        `json:"negated"`
}

type Action struct {
	Type       ActionType             `json:"type"`
	Parameters map[string]interface{} `json:"parameters"`
	Condition  *Condition             `json:"condition,omitempty"`
}

type ActionType string

const (
	ActionDelete            ActionType = "delete"
	ActionMove              ActionType = "move"
	ActionCopy              ActionType = "copy"
	ActionRename            ActionType = "rename"
	ActionTag               ActionType = "tag"
	ActionClassify          ActionType = "classify"
	ActionOptimize          ActionType = "optimize"
	ActionUpdateMetadata    ActionType = "update_metadata"
	ActionCreateThumbnail   ActionType = "create_thumbnail"
	ActionArchive           ActionType = "archive"
	ActionNotify            ActionType = "notify"
)

type Target struct {
	ID       string                 `json:"id"`
	Type     TargetType             `json:"type"`
	Path     string                 `json:"path,omitempty"`
	ImageID  string                 `json:"image_id,omitempty"`
	Criteria map[string]interface{} `json:"criteria,omitempty"`
}

type TargetType string

const (
	TargetTypeImage     TargetType = "image"
	TargetTypeDirectory TargetType = "directory"
	TargetTypeDuplicate TargetType = "duplicate"
	TargetTypeQuery     TargetType = "query"
)

type OperationProgress struct {
	TotalItems      int64     `json:"total_items"`
	ProcessedItems  int64     `json:"processed_items"`
	SuccessfulItems int64     `json:"successful_items"`
	FailedItems     int64     `json:"failed_items"`
	SkippedItems    int64     `json:"skipped_items"`
	Percentage      float64   `json:"percentage"`
	EstimatedETA    time.Time `json:"estimated_eta,omitempty"`
	CurrentItem     string    `json:"current_item,omitempty"`
	ThroughputRate  float64   `json:"throughput_rate"`
}

type OperationResults struct {
	Success          bool                   `json:"success"`
	Summary          ResultSummary          `json:"summary"`
	ProcessedItems   []ProcessedItem        `json:"processed_items"`
	Errors           []OperationError       `json:"errors"`
	Warnings         []OperationWarning     `json:"warnings"`
	Statistics       OperationStatistics    `json:"statistics"`
	UndoInformation  *UndoInformation       `json:"undo_information,omitempty"`
}

type ResultSummary struct {
	FilesDeleted     int64   `json:"files_deleted"`
	FilesMoved       int64   `json:"files_moved"`
	FilesRenamed     int64   `json:"files_renamed"`
	FilesTagged      int64   `json:"files_tagged"`
	SpaceSaved       int64   `json:"space_saved"`
	DuplicatesRemoved int64  `json:"duplicates_removed"`
	ErrorsEncountered int64  `json:"errors_encountered"`
	ProcessingTime    string `json:"processing_time"`
}

type ProcessedItem struct {
	OriginalPath string                 `json:"original_path"`
	NewPath      string                 `json:"new_path,omitempty"`
	Action       ActionType             `json:"action"`
	Status       string                 `json:"status"`
	Message      string                 `json:"message,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Timestamp    time.Time              `json:"timestamp"`
}

type OperationError struct {
	ItemPath    string    `json:"item_path"`
	ErrorType   string    `json:"error_type"`
	Message     string    `json:"message"`
	Recoverable bool      `json:"recoverable"`
	Timestamp   time.Time `json:"timestamp"`
}

type OperationWarning struct {
	ItemPath  string    `json:"item_path"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

type OperationStatistics struct {
	StartTime        time.Time     `json:"start_time"`
	EndTime          time.Time     `json:"end_time"`
	Duration         time.Duration `json:"duration"`
	ThroughputMBps   float64       `json:"throughput_mbps"`
	ItemsPerSecond   float64       `json:"items_per_second"`
	PeakMemoryUsage  int64         `json:"peak_memory_usage"`
	AverageItemSize  int64         `json:"average_item_size"`
}

// Rule Engine for intelligent decision making
type RuleEngine struct {
	rules          []Rule
	evaluatorCache map[string]RuleEvaluator
	mutex          sync.RWMutex
	logger         *slog.Logger
}

type RuleEvaluator interface {
	Evaluate(context.Context, *models.ImageFile) (bool, error)
	GetActions() []Action
}

// Undo Management for reversible operations
type UndoManager struct {
	operations map[string]*UndoInformation
	retention  time.Duration
	mutex      sync.RWMutex
	logger     *slog.Logger
}

type UndoInformation struct {
	OperationID   string              `json:"operation_id"`
	UndoActions   []UndoAction        `json:"undo_actions"`
	CreatedAt     time.Time           `json:"created_at"`
	ExpiresAt     time.Time           `json:"expires_at"`
	Description   string              `json:"description"`
	Metadata      map[string]interface{} `json:"metadata"`
}

type UndoAction struct {
	Type         UndoActionType         `json:"type"`
	OriginalPath string                 `json:"original_path"`
	CurrentPath  string                 `json:"current_path"`
	BackupPath   string                 `json:"backup_path,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
}

type UndoActionType string

const (
	UndoRestore   UndoActionType = "restore"
	UndoMove      UndoActionType = "move"
	UndoRecreate  UndoActionType = "recreate"
	UndoUntag     UndoActionType = "untag"
	UndoRevert    UndoActionType = "revert"
)

// Progress Tracking
type ProgressTracker struct {
	operations map[string]*OperationProgress
	callbacks  map[string][]ProgressCallback
	mutex      sync.RWMutex
}

type ProgressCallback func(operationID string, progress OperationProgress)

// Constructor
func NewBatchOperationEngine(config BatchConfig, logger *slog.Logger) *BatchOperationEngine {
	engine := &BatchOperationEngine{
		ruleEngine:      NewRuleEngine(logger),
		undoManager:     NewUndoManager(config.UndoRetentionPeriod, logger),
		progressTracker: NewProgressTracker(),
		logger:          logger,
		config:          config,
	}

	// Start cleanup goroutine for undo manager
	go engine.undoManager.StartCleanup()

	return engine
}

// Core Methods

func (boe *BatchOperationEngine) CreateOperation(ctx context.Context, opType OperationType, description string, rules []Rule, targets []Target) (*BatchOperation, error) {
	operation := &BatchOperation{
		ID:          generateOperationID(),
		Type:        opType,
		Status:      StatusPending,
		Description: description,
		Rules:       rules,
		Targets:     targets,
		Progress:    OperationProgress{},
		Results:     OperationResults{},
		Metadata:    make(map[string]interface{}),
		CreatedAt:   time.Now(),
		DryRun:      boe.config.DryRunMode,
	}

	// Validate operation
	if err := boe.validateOperation(operation); err != nil {
		return nil, fmt.Errorf("operation validation failed: %w", err)
	}

	// Generate actions based on rules
	actions, err := boe.generateActionsFromRules(ctx, rules, targets)
	if err != nil {
		return nil, fmt.Errorf("failed to generate actions: %w", err)
	}
	operation.Actions = actions

	// Calculate initial progress
	totalItems, err := boe.calculateTotalItems(ctx, targets)
	if err != nil {
		boe.logger.Warn("Failed to calculate total items", "error", err)
		totalItems = 0
	}
	operation.Progress.TotalItems = totalItems

	boe.logger.Info("Batch operation created",
		"operation_id", operation.ID,
		"type", operation.Type,
		"total_items", totalItems,
		"dry_run", operation.DryRun)

	return operation, nil
}

func (boe *BatchOperationEngine) ExecuteOperation(ctx context.Context, operation *BatchOperation) error {
	if operation.Status != StatusPending {
		return fmt.Errorf("operation %s is not in pending status", operation.ID)
	}

	// Start progress tracking
	boe.progressTracker.StartTracking(operation.ID, operation.Progress)

	operation.Status = StatusRunning
	now := time.Now()
	operation.StartedAt = &now

	boe.logger.Info("Starting batch operation execution",
		"operation_id", operation.ID,
		"type", operation.Type,
		"dry_run", operation.DryRun)

	defer func() {
		completed := time.Now()
		operation.CompletedAt = &completed
		operation.Results.Statistics.EndTime = completed
		operation.Results.Statistics.Duration = completed.Sub(*operation.StartedAt)

		if operation.Status == StatusRunning {
			operation.Status = StatusCompleted
		}

		boe.progressTracker.StopTracking(operation.ID)
		boe.logger.Info("Batch operation completed",
			"operation_id", operation.ID,
			"status", operation.Status,
			"duration", operation.Results.Statistics.Duration)
	}()

	operation.Results.Statistics.StartTime = *operation.StartedAt

	// Execute actions
	results, err := boe.executeActions(ctx, operation)
	if err != nil {
		operation.Status = StatusFailed
		return fmt.Errorf("operation execution failed: %w", err)
	}

	operation.Results = results

	// Create undo information if enabled
	if boe.config.EnableUndo && !operation.DryRun {
		undoInfo := boe.createUndoInformation(operation, results)
		boe.undoManager.StoreUndoInformation(operation.ID, undoInfo)
		operation.Results.UndoInformation = undoInfo
	}

	return nil
}

func (boe *BatchOperationEngine) executeActions(ctx context.Context, operation *BatchOperation) (OperationResults, error) {
	results := OperationResults{
		Success:        true,
		ProcessedItems: make([]ProcessedItem, 0),
		Errors:         make([]OperationError, 0),
		Warnings:       make([]OperationWarning, 0),
	}

	// Create worker pool for concurrent execution
	workerCount := boe.config.MaxConcurrentOps
	if workerCount <= 0 {
		workerCount = 4
	}

	// workItem is now defined at package level (see top of file)

	workChan := make(chan workItem, 100)
	resultChan := make(chan ProcessedItem, 100)
	errorChan := make(chan OperationError, 100)
	warningChan := make(chan OperationWarning, 100)

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			boe.worker(ctx, operation, workChan, resultChan, errorChan, warningChan)
		}()
	}

	// Start result collectors
	go func() {
		for item := range resultChan {
			results.ProcessedItems = append(results.ProcessedItems, item)
			boe.updateProgress(operation.ID, 1, 0, 0)
		}
	}()

	go func() {
		for err := range errorChan {
			results.Errors = append(results.Errors, err)
			boe.updateProgress(operation.ID, 0, 1, 0)
		}
	}()

	go func() {
		for warning := range warningChan {
			results.Warnings = append(results.Warnings, warning)
		}
	}()

	// Queue work items
	for _, target := range operation.Targets {
		for _, action := range operation.Actions {
			select {
			case workChan <- workItem{target: target, action: action}:
			case <-ctx.Done():
				close(workChan)
				return results, ctx.Err()
			}
		}
	}

	close(workChan)
	wg.Wait()

	close(resultChan)
	close(errorChan)
	close(warningChan)

	// Calculate summary
	results.Summary = boe.calculateSummary(results.ProcessedItems, results.Errors)

	if len(results.Errors) > 0 {
		results.Success = false
	}

	return results, nil
}

func (boe *BatchOperationEngine) worker(ctx context.Context, operation *BatchOperation, workChan <-chan workItem, resultChan chan<- ProcessedItem, errorChan chan<- OperationError, warningChan chan<- OperationWarning) {
	for {
		select {
		case item, ok := <-workChan:
			if !ok {
				return
			}

			result, err := boe.executeAction(ctx, operation, item.target, item.action)
			if err != nil {
				errorChan <- OperationError{
					ItemPath:    item.target.Path,
					ErrorType:   "execution_error",
					Message:     err.Error(),
					Recoverable: true,
					Timestamp:   time.Now(),
				}
			} else {
				resultChan <- result
			}

		case <-ctx.Done():
			return
		}
	}
}

func (boe *BatchOperationEngine) executeAction(ctx context.Context, operation *BatchOperation, target Target, action Action) (ProcessedItem, error) {
	item := ProcessedItem{
		OriginalPath: target.Path,
		Action:       action.Type,
		Status:       "pending",
		Timestamp:    time.Now(),
		Metadata:     make(map[string]interface{}),
	}

	if operation.DryRun {
		item.Status = "simulated"
		item.Message = fmt.Sprintf("Would execute %s action", action.Type)
		return item, nil
	}

	// Execute the actual action based on type
	switch action.Type {
	case ActionDelete:
		err := boe.executeDeleteAction(ctx, target, action)
		if err != nil {
			item.Status = "failed"
			item.Message = err.Error()
			return item, err
		}
		item.Status = "completed"
		item.Message = "File deleted successfully"

	case ActionMove:
		newPath, err := boe.executeMoveAction(ctx, target, action)
		if err != nil {
			item.Status = "failed"
			item.Message = err.Error()
			return item, err
		}
		item.Status = "completed"
		item.NewPath = newPath
		item.Message = "File moved successfully"

	case ActionTag:
		err := boe.executeTagAction(ctx, target, action)
		if err != nil {
			item.Status = "failed"
			item.Message = err.Error()
			return item, err
		}
		item.Status = "completed"
		item.Message = "Tags applied successfully"

	default:
		return item, fmt.Errorf("unsupported action type: %s", action.Type)
	}

	return item, nil
}

// Action implementations (simplified for demonstration)
func (boe *BatchOperationEngine) executeDeleteAction(ctx context.Context, target Target, action Action) error {
	// Implementation would delete the file/directory
	boe.logger.Info("Executing delete action", "path", target.Path)
	return nil
}

func (boe *BatchOperationEngine) executeMoveAction(ctx context.Context, target Target, action Action) (string, error) {
	// Implementation would move the file
	destinationParam, ok := action.Parameters["destination"].(string)
	if !ok {
		return "", fmt.Errorf("destination parameter required for move action")
	}

	boe.logger.Info("Executing move action", "from", target.Path, "to", destinationParam)
	return destinationParam, nil
}

func (boe *BatchOperationEngine) executeTagAction(ctx context.Context, target Target, action Action) error {
	// Implementation would apply tags
	tags, ok := action.Parameters["tags"].([]string)
	if !ok {
		return fmt.Errorf("tags parameter required for tag action")
	}

	boe.logger.Info("Executing tag action", "path", target.Path, "tags", tags)
	return nil
}

// Progress tracking methods
func (boe *BatchOperationEngine) updateProgress(operationID string, success, failed, skipped int64) {
	boe.progressTracker.UpdateProgress(operationID, success, failed, skipped)
}

// Helper methods
func (boe *BatchOperationEngine) validateOperation(operation *BatchOperation) error {
	if operation.Type == "" {
		return fmt.Errorf("operation type is required")
	}
	if len(operation.Targets) == 0 {
		return fmt.Errorf("at least one target is required")
	}
	return nil
}

func (boe *BatchOperationEngine) generateActionsFromRules(ctx context.Context, rules []Rule, targets []Target) ([]Action, error) {
	var actions []Action
	for _, rule := range rules {
		if rule.Enabled {
			actions = append(actions, rule.Actions...)
		}
	}
	return actions, nil
}

func (boe *BatchOperationEngine) calculateTotalItems(ctx context.Context, targets []Target) (int64, error) {
	// Implementation would count items based on targets
	return int64(len(targets)), nil
}

func (boe *BatchOperationEngine) calculateSummary(items []ProcessedItem, errors []OperationError) ResultSummary {
	summary := ResultSummary{}

	for _, item := range items {
		switch item.Action {
		case ActionDelete:
			summary.FilesDeleted++
		case ActionMove:
			summary.FilesMoved++
		case ActionRename:
			summary.FilesRenamed++
		case ActionTag:
			summary.FilesTagged++
		}
	}

	summary.ErrorsEncountered = int64(len(errors))
	return summary
}

func (boe *BatchOperationEngine) createUndoInformation(operation *BatchOperation, results OperationResults) *UndoInformation {
	undoActions := make([]UndoAction, 0)

	for _, item := range results.ProcessedItems {
		if item.Status == "completed" {
			var undoAction UndoAction

			switch item.Action {
			case ActionDelete:
				undoAction = UndoAction{
					Type:         UndoRecreate,
					OriginalPath: item.OriginalPath,
					BackupPath:   item.OriginalPath + ".backup",
				}
			case ActionMove:
				undoAction = UndoAction{
					Type:         UndoMove,
					OriginalPath: item.OriginalPath,
					CurrentPath:  item.NewPath,
				}
			}

			if undoAction.Type != "" {
				undoActions = append(undoActions, undoAction)
			}
		}
	}

	return &UndoInformation{
		OperationID: operation.ID,
		UndoActions: undoActions,
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(boe.config.UndoRetentionPeriod),
		Description: fmt.Sprintf("Undo for %s operation", operation.Type),
	}
}

// Utility functions
func generateOperationID() string {
	return fmt.Sprintf("op_%d", time.Now().UnixNano())
}

// Constructor functions
func NewRuleEngine(logger *slog.Logger) *RuleEngine {
	return &RuleEngine{
		rules:          make([]Rule, 0),
		evaluatorCache: make(map[string]RuleEvaluator),
		logger:         logger,
	}
}

func NewUndoManager(retention time.Duration, logger *slog.Logger) *UndoManager {
	return &UndoManager{
		operations: make(map[string]*UndoInformation),
		retention:  retention,
		logger:     logger,
	}
}

func (um *UndoManager) StoreUndoInformation(operationID string, info *UndoInformation) {
	um.mutex.Lock()
	defer um.mutex.Unlock()
	um.operations[operationID] = info
}

func (um *UndoManager) StartCleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		um.cleanupExpiredOperations()
	}
}

func (um *UndoManager) cleanupExpiredOperations() {
	um.mutex.Lock()
	defer um.mutex.Unlock()

	now := time.Now()
	for id, info := range um.operations {
		if now.After(info.ExpiresAt) {
			delete(um.operations, id)
			um.logger.Info("Cleaned up expired undo information", "operation_id", id)
		}
	}
}

func NewProgressTracker() *ProgressTracker {
	return &ProgressTracker{
		operations: make(map[string]*OperationProgress),
		callbacks:  make(map[string][]ProgressCallback),
	}
}

func (pt *ProgressTracker) StartTracking(operationID string, initial OperationProgress) {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()
	pt.operations[operationID] = &initial
}

func (pt *ProgressTracker) UpdateProgress(operationID string, success, failed, skipped int64) {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()

	progress, exists := pt.operations[operationID]
	if !exists {
		return
	}

	progress.ProcessedItems += success + failed + skipped
	progress.SuccessfulItems += success
	progress.FailedItems += failed
	progress.SkippedItems += skipped

	if progress.TotalItems > 0 {
		progress.Percentage = float64(progress.ProcessedItems) / float64(progress.TotalItems) * 100
	}

	// Notify callbacks
	if callbacks, exists := pt.callbacks[operationID]; exists {
		for _, callback := range callbacks {
			go callback(operationID, *progress)
		}
	}
}

func (pt *ProgressTracker) StopTracking(operationID string) {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()
	delete(pt.operations, operationID)
	delete(pt.callbacks, operationID)
}

// DefaultBatchConfig returns sensible defaults
func DefaultBatchConfig() BatchConfig {
	return BatchConfig{
		MaxConcurrentOps:     4,
		MaxBatchSize:         1000,
		OperationTimeout:     30 * time.Minute,
		EnableUndo:           true,
		UndoRetentionPeriod:  7 * 24 * time.Hour, // 7 days
		DryRunMode:           false,
		ConfirmationRequired: true,
	}
}