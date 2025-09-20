package errors

import (
	"fmt"
	"time"
)

// ErrorType represents different categories of errors
type ErrorType string

const (
	ErrorTypeImageProcessing   ErrorType = "image_processing"
	ErrorTypeFileSystem       ErrorType = "file_system"
	ErrorTypeDatabase         ErrorType = "database"
	ErrorTypeNetwork          ErrorType = "network"
	ErrorTypeConfiguration    ErrorType = "configuration"
	ErrorTypeClassification   ErrorType = "classification"
	ErrorTypeHashing          ErrorType = "hashing"
	ErrorTypeComparison       ErrorType = "comparison"
)

// ImageProcessingError represents errors that occur during image processing
type ImageProcessingError struct {
	Path      string
	Operation string
	Cause     error
	Retryable bool
	Timestamp time.Time
}

func (e *ImageProcessingError) Error() string {
	return fmt.Sprintf("image processing failed [%s] on '%s': %v", e.Operation, e.Path, e.Cause)
}

func (e *ImageProcessingError) Unwrap() error {
	return e.Cause
}

func (e *ImageProcessingError) IsRetryable() bool {
	return e.Retryable
}

// NewImageProcessingError creates a new image processing error
func NewImageProcessingError(path, operation string, cause error, retryable bool) *ImageProcessingError {
	return &ImageProcessingError{
		Path:      path,
		Operation: operation,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
	}
}

// FileSystemError represents errors related to file system operations
type FileSystemError struct {
	Path      string
	Operation string
	Cause     error
	Retryable bool
	Timestamp time.Time
}

func (e *FileSystemError) Error() string {
	return fmt.Sprintf("filesystem operation failed [%s] on '%s': %v", e.Operation, e.Path, e.Cause)
}

func (e *FileSystemError) Unwrap() error {
	return e.Cause
}

func (e *FileSystemError) IsRetryable() bool {
	return e.Retryable
}

// NewFileSystemError creates a new file system error
func NewFileSystemError(path, operation string, cause error, retryable bool) *FileSystemError {
	return &FileSystemError{
		Path:      path,
		Operation: operation,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
	}
}

// DatabaseError represents errors related to database operations
type DatabaseError struct {
	Table     string
	Operation string
	Query     string
	Cause     error
	Retryable bool
	Timestamp time.Time
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("database operation failed [%s] on table '%s': %v", e.Operation, e.Table, e.Cause)
}

func (e *DatabaseError) Unwrap() error {
	return e.Cause
}

func (e *DatabaseError) IsRetryable() bool {
	return e.Retryable
}

// NewDatabaseError creates a new database error
func NewDatabaseError(table, operation, query string, cause error, retryable bool) *DatabaseError {
	return &DatabaseError{
		Table:     table,
		Operation: operation,
		Query:     query,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
	}
}

// ClassificationError represents errors during image classification
type ClassificationError struct {
	ImagePath string
	Provider  string
	Model     string
	Cause     error
	Retryable bool
	Timestamp time.Time
}

func (e *ClassificationError) Error() string {
	return fmt.Sprintf("classification failed [%s/%s] for '%s': %v", e.Provider, e.Model, e.ImagePath, e.Cause)
}

func (e *ClassificationError) Unwrap() error {
	return e.Cause
}

func (e *ClassificationError) IsRetryable() bool {
	return e.Retryable
}

// NewClassificationError creates a new classification error
func NewClassificationError(imagePath, provider, model string, cause error, retryable bool) *ClassificationError {
	return &ClassificationError{
		ImagePath: imagePath,
		Provider:  provider,
		Model:     model,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
	}
}

// HashingError represents errors during hash computation
type HashingError struct {
	ImagePath string
	Algorithm string
	Cause     error
	Retryable bool
	Timestamp time.Time
}

func (e *HashingError) Error() string {
	return fmt.Sprintf("hashing failed [%s] for '%s': %v", e.Algorithm, e.ImagePath, e.Cause)
}

func (e *HashingError) Unwrap() error {
	return e.Cause
}

func (e *HashingError) IsRetryable() bool {
	return e.Retryable
}

// NewHashingError creates a new hashing error
func NewHashingError(imagePath, algorithm string, cause error, retryable bool) *HashingError {
	return &HashingError{
		ImagePath: imagePath,
		Algorithm: algorithm,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
	}
}

// RetryableError interface for errors that can be retried
type RetryableError interface {
	error
	IsRetryable() bool
}

// ErrorAggregator collects multiple errors for batch operations
type ErrorAggregator struct {
	Errors    []error
	Operation string
}

func (e *ErrorAggregator) Error() string {
	if len(e.Errors) == 0 {
		return "no errors"
	}
	if len(e.Errors) == 1 {
		return fmt.Sprintf("%s failed: %v", e.Operation, e.Errors[0])
	}
	return fmt.Sprintf("%s failed with %d errors: %v (and %d more)",
		e.Operation, len(e.Errors), e.Errors[0], len(e.Errors)-1)
}

func (e *ErrorAggregator) Add(err error) {
	if err != nil {
		e.Errors = append(e.Errors, err)
	}
}

func (e *ErrorAggregator) HasErrors() bool {
	return len(e.Errors) > 0
}

func (e *ErrorAggregator) GetErrors() []error {
	return e.Errors
}

// NewErrorAggregator creates a new error aggregator
func NewErrorAggregator(operation string) *ErrorAggregator {
	return &ErrorAggregator{
		Operation: operation,
		Errors:    make([]error, 0),
	}
}