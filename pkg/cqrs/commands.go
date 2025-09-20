package cqrs

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Command represents a command in the CQRS pattern
type Command interface {
	GetID() string
	GetType() string
	GetTimestamp() time.Time
	GetUserID() string
	Validate() error
}

// CommandHandler processes commands
type CommandHandler interface {
	Handle(ctx context.Context, command Command) error
	CanHandle(commandType string) bool
}

// CommandBus routes commands to appropriate handlers
type CommandBus interface {
	Send(ctx context.Context, command Command) error
	RegisterHandler(commandType string, handler CommandHandler) error
}

// BaseCommand provides common command fields
type BaseCommand struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// GetID returns the command ID
func (bc *BaseCommand) GetID() string {
	return bc.ID
}

// GetType returns the command type
func (bc *BaseCommand) GetType() string {
	return bc.Type
}

// GetTimestamp returns the command timestamp
func (bc *BaseCommand) GetTimestamp() time.Time {
	return bc.Timestamp
}

// GetUserID returns the user ID
func (bc *BaseCommand) GetUserID() string {
	return bc.UserID
}

// Image Processing Commands

// StartScanCommand initiates a directory scan
type StartScanCommand struct {
	BaseCommand
	Path           string            `json:"path"`
	Recursive      bool              `json:"recursive"`
	IncludeHidden  bool              `json:"include_hidden"`
	SizeThreshold  int64             `json:"size_threshold"`
	Filters        []string          `json:"filters"`
	Options        map[string]string `json:"options"`
}

// Validate validates the start scan command
func (cmd *StartScanCommand) Validate() error {
	if cmd.Path == "" {
		return NewValidationError("path is required")
	}
	if cmd.SizeThreshold < 0 {
		return NewValidationError("size threshold cannot be negative")
	}
	return nil
}

// CancelScanCommand cancels an ongoing scan
type CancelScanCommand struct {
	BaseCommand
	ScanID string `json:"scan_id"`
	Reason string `json:"reason"`
}

// Validate validates the cancel scan command
func (cmd *CancelScanCommand) Validate() error {
	if cmd.ScanID == "" {
		return NewValidationError("scan ID is required")
	}
	return nil
}

// ProcessImageCommand processes a single image
type ProcessImageCommand struct {
	BaseCommand
	ImagePath     string                 `json:"image_path"`
	ScanID        string                 `json:"scan_id"`
	Operations    []ProcessingOperation  `json:"operations"`
	Priority      ProcessingPriority     `json:"priority"`
	Options       map[string]interface{} `json:"options"`
}

// ProcessingOperation defines an image processing operation
type ProcessingOperation struct {
	Type       string                 `json:"type"`
	Parameters map[string]interface{} `json:"parameters"`
}

// ProcessingPriority defines processing priority levels
type ProcessingPriority int

const (
	PriorityLow ProcessingPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// Validate validates the process image command
func (cmd *ProcessImageCommand) Validate() error {
	if cmd.ImagePath == "" {
		return NewValidationError("image path is required")
	}
	if cmd.ScanID == "" {
		return NewValidationError("scan ID is required")
	}
	return nil
}

// Classification Commands

// ClassifyImageCommand requests image classification
type ClassifyImageCommand struct {
	BaseCommand
	ImageID         string            `json:"image_id"`
	ImagePath       string            `json:"image_path"`
	ModelID         string            `json:"model_id"`
	ConfidenceThreshold float64       `json:"confidence_threshold"`
	MaxResults      int               `json:"max_results"`
	UseCache        bool              `json:"use_cache"`
	Priority        ClassificationPriority `json:"priority"`
	Options         map[string]interface{} `json:"options"`
}

// ClassificationPriority defines classification priority levels
type ClassificationPriority int

const (
	ClassificationPriorityLow ClassificationPriority = iota
	ClassificationPriorityNormal
	ClassificationPriorityHigh
	ClassificationPriorityUrgent
)

// Validate validates the classify image command
func (cmd *ClassifyImageCommand) Validate() error {
	if cmd.ImageID == "" && cmd.ImagePath == "" {
		return NewValidationError("either image ID or image path is required")
	}
	if cmd.ConfidenceThreshold < 0 || cmd.ConfidenceThreshold > 1 {
		return NewValidationError("confidence threshold must be between 0 and 1")
	}
	if cmd.MaxResults < 0 {
		return NewValidationError("max results cannot be negative")
	}
	return nil
}

// UpdateModelCommand updates a classification model
type UpdateModelCommand struct {
	BaseCommand
	ModelID       string                 `json:"model_id"`
	Configuration map[string]interface{} `json:"configuration"`
	Version       string                 `json:"version"`
}

// Validate validates the update model command
func (cmd *UpdateModelCommand) Validate() error {
	if cmd.ModelID == "" {
		return NewValidationError("model ID is required")
	}
	return nil
}

// Comparison Commands

// CompareImagesCommand compares two images
type CompareImagesCommand struct {
	BaseCommand
	Image1ID   string  `json:"image1_id"`
	Image2ID   string  `json:"image2_id"`
	Algorithm  string  `json:"algorithm"`
	Threshold  float64 `json:"threshold"`
	Priority   ComparisonPriority `json:"priority"`
}

// ComparisonPriority defines comparison priority levels
type ComparisonPriority int

const (
	ComparisonPriorityLow ComparisonPriority = iota
	ComparisonPriorityNormal
	ComparisonPriorityHigh
	ComparisonPriorityUrgent
)

// Validate validates the compare images command
func (cmd *CompareImagesCommand) Validate() error {
	if cmd.Image1ID == "" {
		return NewValidationError("image1 ID is required")
	}
	if cmd.Image2ID == "" {
		return NewValidationError("image2 ID is required")
	}
	if cmd.Threshold < 0 || cmd.Threshold > 1 {
		return NewValidationError("threshold must be between 0 and 1")
	}
	return nil
}

// FindDuplicatesCommand searches for duplicate images
type FindDuplicatesCommand struct {
	BaseCommand
	ScanID    string  `json:"scan_id"`
	Algorithm string  `json:"algorithm"`
	Threshold float64 `json:"threshold"`
	BatchSize int     `json:"batch_size"`
}

// Validate validates the find duplicates command
func (cmd *FindDuplicatesCommand) Validate() error {
	if cmd.ScanID == "" {
		return NewValidationError("scan ID is required")
	}
	if cmd.Threshold < 0 || cmd.Threshold > 1 {
		return NewValidationError("threshold must be between 0 and 1")
	}
	if cmd.BatchSize <= 0 {
		return NewValidationError("batch size must be positive")
	}
	return nil
}

// ResolveDuplicateCommand resolves a duplicate image pair
type ResolveDuplicateCommand struct {
	BaseCommand
	DuplicateID string           `json:"duplicate_id"`
	Action      DuplicateAction  `json:"action"`
	KeepImageID string           `json:"keep_image_id,omitempty"`
	Reason      string           `json:"reason,omitempty"`
}

// DuplicateAction defines actions for duplicate resolution
type DuplicateAction string

const (
	ActionKeepBoth   DuplicateAction = "keep_both"
	ActionKeepFirst  DuplicateAction = "keep_first"
	ActionKeepSecond DuplicateAction = "keep_second"
	ActionDeleteBoth DuplicateAction = "delete_both"
	ActionArchiveBoth DuplicateAction = "archive_both"
	ActionCustom     DuplicateAction = "custom"
)

// Validate validates the resolve duplicate command
func (cmd *ResolveDuplicateCommand) Validate() error {
	if cmd.DuplicateID == "" {
		return NewValidationError("duplicate ID is required")
	}
	if cmd.Action == "" {
		return NewValidationError("action is required")
	}
	return nil
}

// Storage Commands

// StoreFileCommand stores a file
type StoreFileCommand struct {
	BaseCommand
	FilePath    string            `json:"file_path"`
	Metadata    map[string]interface{} `json:"metadata"`
	StorageType StorageType       `json:"storage_type"`
	Compression bool              `json:"compression"`
	Encryption  bool              `json:"encryption"`
}

// StorageType defines storage backend types
type StorageType string

const (
	StorageLocal StorageType = "local"
	StorageS3    StorageType = "s3"
	StorageGCS   StorageType = "gcs"
	StorageAzure StorageType = "azure"
)

// Validate validates the store file command
func (cmd *StoreFileCommand) Validate() error {
	if cmd.FilePath == "" {
		return NewValidationError("file path is required")
	}
	return nil
}

// DeleteFileCommand deletes a file
type DeleteFileCommand struct {
	BaseCommand
	FileID       string `json:"file_id"`
	PermanentDelete bool `json:"permanent_delete"`
	BackupFirst  bool   `json:"backup_first"`
}

// Validate validates the delete file command
func (cmd *DeleteFileCommand) Validate() error {
	if cmd.FileID == "" {
		return NewValidationError("file ID is required")
	}
	return nil
}

// MoveFileCommand moves a file to a new location
type MoveFileCommand struct {
	BaseCommand
	FileID      string `json:"file_id"`
	NewPath     string `json:"new_path"`
	CreateDirs  bool   `json:"create_dirs"`
	Overwrite   bool   `json:"overwrite"`
}

// Validate validates the move file command
func (cmd *MoveFileCommand) Validate() error {
	if cmd.FileID == "" {
		return NewValidationError("file ID is required")
	}
	if cmd.NewPath == "" {
		return NewValidationError("new path is required")
	}
	return nil
}

// User Commands

// UpdateUserPreferencesCommand updates user preferences
type UpdateUserPreferencesCommand struct {
	BaseCommand
	Preferences map[string]interface{} `json:"preferences"`
}

// Validate validates the update user preferences command
func (cmd *UpdateUserPreferencesCommand) Validate() error {
	if len(cmd.Preferences) == 0 {
		return NewValidationError("preferences cannot be empty")
	}
	return nil
}

// System Commands

// ConfigureSystemCommand configures system settings
type ConfigureSystemCommand struct {
	BaseCommand
	Settings map[string]interface{} `json:"settings"`
	Restart  bool                   `json:"restart_required"`
}

// Validate validates the configure system command
func (cmd *ConfigureSystemCommand) Validate() error {
	if len(cmd.Settings) == 0 {
		return NewValidationError("settings cannot be empty")
	}
	return nil
}

// Command Factory

// CommandFactory creates commands
type CommandFactory struct{}

// NewCommandFactory creates a new command factory
func NewCommandFactory() *CommandFactory {
	return &CommandFactory{}
}

// CreateCommand creates a command of the specified type
func (cf *CommandFactory) CreateCommand(commandType string, userID string, data map[string]interface{}) (Command, error) {
	baseCmd := BaseCommand{
		ID:        uuid.New().String(),
		Type:      commandType,
		Timestamp: time.Now(),
		UserID:    userID,
		Metadata:  make(map[string]interface{}),
	}

	switch commandType {
	case "start_scan":
		cmd := &StartScanCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	case "cancel_scan":
		cmd := &CancelScanCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	case "process_image":
		cmd := &ProcessImageCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	case "classify_image":
		cmd := &ClassifyImageCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	case "compare_images":
		cmd := &CompareImagesCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	case "find_duplicates":
		cmd := &FindDuplicatesCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	case "resolve_duplicate":
		cmd := &ResolveDuplicateCommand{BaseCommand: baseCmd}
		if err := cf.populateCommand(cmd, data); err != nil {
			return nil, err
		}
		return cmd, nil

	default:
		return nil, NewValidationError("unknown command type: " + commandType)
	}
}

// populateCommand populates a command with data
func (cf *CommandFactory) populateCommand(cmd interface{}, data map[string]interface{}) error {
	// This would use reflection or a mapping library to populate the command
	// For simplicity, this is a placeholder implementation
	return nil
}

// Error Types

// ValidationError represents a command validation error
type ValidationError struct {
	Message string
	Field   string
}

// Error returns the error message
func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
	}
	return fmt.Sprintf("validation error: %s", e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(message string) *ValidationError {
	return &ValidationError{Message: message}
}

// NewFieldValidationError creates a new field validation error
func NewFieldValidationError(field, message string) *ValidationError {
	return &ValidationError{Field: field, Message: message}
}

// CommandError represents a command processing error
type CommandError struct {
	CommandID string
	Message   string
	Cause     error
}

// Error returns the error message
func (e *CommandError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("command error for %s: %s (caused by: %v)", e.CommandID, e.Message, e.Cause)
	}
	return fmt.Sprintf("command error for %s: %s", e.CommandID, e.Message)
}

// NewCommandError creates a new command error
func NewCommandError(commandID, message string, cause error) *CommandError {
	return &CommandError{
		CommandID: commandID,
		Message:   message,
		Cause:     cause,
	}
}