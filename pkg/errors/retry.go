package errors

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// RetryConfig holds configuration for retry operations
type RetryConfig struct {
	MaxRetries      int
	InitialDelay    time.Duration
	MaxDelay        time.Duration
	BackoffFactor   float64
	Jitter          bool
	RetryableErrors []ErrorType
}

// DefaultRetryConfig returns a sensible default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:    3,
		InitialDelay:  time.Second,
		MaxDelay:      30 * time.Second,
		BackoffFactor: 2.0,
		Jitter:        true,
		RetryableErrors: []ErrorType{
			ErrorTypeNetwork,
			ErrorTypeDatabase,
			ErrorTypeClassification,
		},
	}
}

// RetryFunc represents a function that can be retried
type RetryFunc func(ctx context.Context) error

// Retryer handles retry logic with exponential backoff
type Retryer struct {
	config RetryConfig
}

// NewRetryer creates a new retryer with the given configuration
func NewRetryer(config RetryConfig) *Retryer {
	return &Retryer{config: config}
}

// Do executes the given function with retry logic
func (r *Retryer) Do(ctx context.Context, fn RetryFunc) error {
	var lastErr error

	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		// Execute the function
		err := fn(ctx)
		if err == nil {
			return nil // Success
		}

		lastErr = err

		// Check if we should retry
		if attempt == r.config.MaxRetries {
			break // Last attempt, don't wait
		}

		if !r.shouldRetry(err) {
			break // Error is not retryable
		}

		// Calculate delay for next attempt
		delay := r.calculateDelay(attempt)

		// Wait before retrying
		select {
		case <-ctx.Done():
			return fmt.Errorf("retry cancelled: %w", ctx.Err())
		case <-time.After(delay):
			// Continue to next attempt
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", r.config.MaxRetries+1, lastErr)
}

// shouldRetry determines if an error should be retried
func (r *Retryer) shouldRetry(err error) bool {
	// Check if it's a retryable error interface
	if retryableErr, ok := err.(RetryableError); ok {
		return retryableErr.IsRetryable()
	}

	// Check specific error types
	switch e := err.(type) {
	case *ImageProcessingError:
		return e.Retryable && r.isRetryableErrorType(ErrorTypeImageProcessing)
	case *FileSystemError:
		return e.Retryable && r.isRetryableErrorType(ErrorTypeFileSystem)
	case *DatabaseError:
		return e.Retryable && r.isRetryableErrorType(ErrorTypeDatabase)
	case *ClassificationError:
		return e.Retryable && r.isRetryableErrorType(ErrorTypeClassification)
	case *HashingError:
		return e.Retryable && r.isRetryableErrorType(ErrorTypeHashing)
	default:
		// Default to not retrying unknown error types
		return false
	}
}

// isRetryableErrorType checks if the error type is configured as retryable
func (r *Retryer) isRetryableErrorType(errorType ErrorType) bool {
	for _, retryableType := range r.config.RetryableErrors {
		if retryableType == errorType {
			return true
		}
	}
	return false
}

// calculateDelay calculates the delay for the given attempt using exponential backoff
func (r *Retryer) calculateDelay(attempt int) time.Duration {
	// Calculate exponential backoff delay
	delay := float64(r.config.InitialDelay) * math.Pow(r.config.BackoffFactor, float64(attempt))

	// Cap at maximum delay
	if delay > float64(r.config.MaxDelay) {
		delay = float64(r.config.MaxDelay)
	}

	// Add jitter if enabled
	if r.config.Jitter {
		jitter := rand.Float64() * 0.1 * delay // 10% jitter
		delay = delay + jitter
	}

	return time.Duration(delay)
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	maxFailures     int
	resetTimeout    time.Duration
	failures        int
	lastFailureTime time.Time
	state           CircuitState
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        CircuitClosed,
	}
}

// Call executes the given function through the circuit breaker
func (cb *CircuitBreaker) Call(fn func() error) error {
	if cb.state == CircuitOpen {
		// Check if we should try to reset
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.state = CircuitHalfOpen
		} else {
			return fmt.Errorf("circuit breaker is open")
		}
	}

	err := fn()

	if err != nil {
		cb.onFailure()
		return err
	}

	cb.onSuccess()
	return nil
}

// onFailure handles a failed call
func (cb *CircuitBreaker) onFailure() {
	cb.failures++
	cb.lastFailureTime = time.Now()

	if cb.failures >= cb.maxFailures {
		cb.state = CircuitOpen
	}
}

// onSuccess handles a successful call
func (cb *CircuitBreaker) onSuccess() {
	cb.failures = 0
	cb.state = CircuitClosed
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() CircuitState {
	return cb.state
}

// BulkProcessor handles errors for bulk operations
type BulkProcessor struct {
	retryer         *Retryer
	circuitBreaker  *CircuitBreaker
	errorAggregator *ErrorAggregator
}

// NewBulkProcessor creates a new bulk processor
func NewBulkProcessor(operation string) *BulkProcessor {
	return &BulkProcessor{
		retryer:         NewRetryer(DefaultRetryConfig()),
		circuitBreaker:  NewCircuitBreaker(5, 30*time.Second),
		errorAggregator: NewErrorAggregator(operation),
	}
}

// Process executes a function for each item with error handling
func (bp *BulkProcessor) Process(ctx context.Context, items []interface{}, fn func(item interface{}) error) error {
	for _, item := range items {
		err := bp.circuitBreaker.Call(func() error {
			return bp.retryer.Do(ctx, func(ctx context.Context) error {
				return fn(item)
			})
		})

		if err != nil {
			bp.errorAggregator.Add(err)
		}

		// Check if context is cancelled
		select {
		case <-ctx.Done():
			bp.errorAggregator.Add(ctx.Err())
			break
		default:
			// Continue processing
		}
	}

	if bp.errorAggregator.HasErrors() {
		return bp.errorAggregator
	}

	return nil
}