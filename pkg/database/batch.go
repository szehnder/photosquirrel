package database

import (
	"context"
	"fmt"
	"time"

	"github.com/szehnder/imagehoarder/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BatchConfig holds configuration for batch operations
type BatchConfig struct {
	BatchSize     int
	FlushInterval time.Duration
	MaxRetries    int
	OnConflict    string // "ignore", "update", "error"
}

// DefaultBatchConfig returns sensible defaults for batch operations
func DefaultBatchConfig() BatchConfig {
	return BatchConfig{
		BatchSize:     1000,
		FlushInterval: 5 * time.Second,
		MaxRetries:    3,
		OnConflict:    "ignore",
	}
}

// BatchInserter handles efficient batch insertion of records
type BatchInserter struct {
	db     *gorm.DB
	config BatchConfig
	buffer []interface{}
	timer  *time.Timer
	mutex  chan struct{} // Acts as a mutex for single-threaded access
}

// NewBatchInserter creates a new batch inserter
func NewBatchInserter(db *gorm.DB, config BatchConfig) *BatchInserter {
	bi := &BatchInserter{
		db:     db,
		config: config,
		buffer: make([]interface{}, 0, config.BatchSize),
		mutex:  make(chan struct{}, 1),
	}

	bi.mutex <- struct{}{} // Initialize the mutex
	bi.startFlushTimer()

	return bi
}

// Add adds a record to the batch
func (bi *BatchInserter) Add(record interface{}) error {
	// Acquire mutex
	<-bi.mutex
	defer func() { bi.mutex <- struct{}{} }()

	bi.buffer = append(bi.buffer, record)

	// Flush if buffer is full
	if len(bi.buffer) >= bi.config.BatchSize {
		return bi.flush()
	}

	return nil
}

// Flush immediately flushes any pending records
func (bi *BatchInserter) Flush() error {
	// Acquire mutex
	<-bi.mutex
	defer func() { bi.mutex <- struct{}{} }()

	return bi.flush()
}

// flush performs the actual database insertion (internal, assumes mutex is held)
func (bi *BatchInserter) flush() error {
	if len(bi.buffer) == 0 {
		return nil
	}

	records := make([]interface{}, len(bi.buffer))
	copy(records, bi.buffer)
	bi.buffer = bi.buffer[:0] // Clear buffer

	// Create retryer for database operations
	retryer := errors.NewRetryer(errors.RetryConfig{
		MaxRetries:    bi.config.MaxRetries,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      2 * time.Second,
		BackoffFactor: 2.0,
		Jitter:        true,
		RetryableErrors: []errors.ErrorType{
			errors.ErrorTypeDatabase,
		},
	})

	// Perform batch insert with retry logic
	err := retryer.Do(context.Background(), func(ctx context.Context) error {
		return bi.performBatchInsert(records)
	})

	if err != nil {
		return errors.NewDatabaseError("batch_insert", "INSERT", "", err, true)
	}

	return nil
}

// performBatchInsert executes the actual batch insert
func (bi *BatchInserter) performBatchInsert(records []interface{}) error {
	if len(records) == 0 {
		return nil
	}

	// Build the query based on conflict resolution strategy
	query := bi.db.CreateInBatches(records, bi.config.BatchSize)

	switch bi.config.OnConflict {
	case "ignore":
		query = query.Clauses(clause.OnConflict{DoNothing: true})
	case "update":
		query = query.Clauses(clause.OnConflict{UpdateAll: true})
	case "error":
		// Default behavior - return error on conflict
	}

	return query.Error
}

// startFlushTimer starts the periodic flush timer
func (bi *BatchInserter) startFlushTimer() {
	bi.timer = time.AfterFunc(bi.config.FlushInterval, func() {
		bi.Flush()
		bi.startFlushTimer() // Restart timer
	})
}

// Close flushes any remaining records and stops the timer
func (bi *BatchInserter) Close() error {
	if bi.timer != nil {
		bi.timer.Stop()
	}
	return bi.Flush()
}

// BatchUpdater handles efficient batch updates
type BatchUpdater struct {
	db     *gorm.DB
	config BatchConfig
}

// NewBatchUpdater creates a new batch updater
func NewBatchUpdater(db *gorm.DB, config BatchConfig) *BatchUpdater {
	return &BatchUpdater{
		db:     db,
		config: config,
	}
}

// UpdateBatch performs batch updates using a transaction
func (bu *BatchUpdater) UpdateBatch(records []interface{}, updateFunc func(*gorm.DB, interface{}) error) error {
	if len(records) == 0 {
		return nil
	}

	// Create retryer for database operations
	retryer := errors.NewRetryer(errors.RetryConfig{
		MaxRetries:    bu.config.MaxRetries,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      2 * time.Second,
		BackoffFactor: 2.0,
		Jitter:        true,
		RetryableErrors: []errors.ErrorType{
			errors.ErrorTypeDatabase,
		},
	})

	return retryer.Do(context.Background(), func(ctx context.Context) error {
		return bu.db.Transaction(func(tx *gorm.DB) error {
			errorAggregator := errors.NewErrorAggregator("batch_update")

			// Process records in batches
			for i := 0; i < len(records); i += bu.config.BatchSize {
				end := i + bu.config.BatchSize
				if end > len(records) {
					end = len(records)
				}

				batch := records[i:end]
				for _, record := range batch {
					if err := updateFunc(tx, record); err != nil {
						errorAggregator.Add(err)
					}
				}
			}

			if errorAggregator.HasErrors() {
				return errorAggregator
			}

			return nil
		})
	})
}

// BulkProcessor handles various bulk database operations
type BulkProcessor struct {
	db         *gorm.DB
	config     BatchConfig
	inserter   *BatchInserter
	updater    *BatchUpdater
}

// NewBulkProcessor creates a new bulk processor
func NewBulkProcessor(db *gorm.DB, config BatchConfig) *BulkProcessor {
	return &BulkProcessor{
		db:       db,
		config:   config,
		inserter: NewBatchInserter(db, config),
		updater:  NewBatchUpdater(db, config),
	}
}

// BulkInsert efficiently inserts multiple records
func (bp *BulkProcessor) BulkInsert(records []interface{}) error {
	if len(records) == 0 {
		return nil
	}

	// Process in batches
	for i := 0; i < len(records); i += bp.config.BatchSize {
		end := i + bp.config.BatchSize
		if end > len(records) {
			end = len(records)
		}

		batch := records[i:end]
		if err := bp.performBatchInsert(batch); err != nil {
			return err
		}
	}

	return nil
}

// BulkUpsert performs bulk insert or update operations
func (bp *BulkProcessor) BulkUpsert(records []interface{}, conflictColumns []string) error {
	if len(records) == 0 {
		return nil
	}

	// Create retryer for database operations
	retryer := errors.NewRetryer(errors.RetryConfig{
		MaxRetries:    bp.config.MaxRetries,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      2 * time.Second,
		BackoffFactor: 2.0,
		Jitter:        true,
		RetryableErrors: []errors.ErrorType{
			errors.ErrorTypeDatabase,
		},
	})

	return retryer.Do(context.Background(), func(ctx context.Context) error {
		// Process in batches
		for i := 0; i < len(records); i += bp.config.BatchSize {
			end := i + bp.config.BatchSize
			if end > len(records) {
				end = len(records)
			}

			batch := records[i:end]

			// Build upsert clause
			onConflict := clause.OnConflict{
				Columns: make([]clause.Column, len(conflictColumns)),
				DoUpdates: clause.AssignmentColumns(conflictColumns),
			}

			for i, col := range conflictColumns {
				onConflict.Columns[i] = clause.Column{Name: col}
			}

			if err := bp.db.Clauses(onConflict).CreateInBatches(batch, bp.config.BatchSize).Error; err != nil {
				return errors.NewDatabaseError("bulk_upsert", "UPSERT", "", err, true)
			}
		}

		return nil
	})
}

// BulkDelete efficiently deletes multiple records based on conditions
func (bp *BulkProcessor) BulkDelete(model interface{}, conditions []map[string]interface{}) error {
	if len(conditions) == 0 {
		return nil
	}

	// Create retryer for database operations
	retryer := errors.NewRetryer(errors.RetryConfig{
		MaxRetries:    bp.config.MaxRetries,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      2 * time.Second,
		BackoffFactor: 2.0,
		Jitter:        true,
		RetryableErrors: []errors.ErrorType{
			errors.ErrorTypeDatabase,
		},
	})

	return retryer.Do(context.Background(), func(ctx context.Context) error {
		return bp.db.Transaction(func(tx *gorm.DB) error {
			errorAggregator := errors.NewErrorAggregator("bulk_delete")

			// Process conditions in batches
			for i := 0; i < len(conditions); i += bp.config.BatchSize {
				end := i + bp.config.BatchSize
				if end > len(conditions) {
					end = len(conditions)
				}

				batch := conditions[i:end]
				for _, condition := range batch {
					if err := tx.Where(condition).Delete(model).Error; err != nil {
						errorAggregator.Add(err)
					}
				}
			}

			if errorAggregator.HasErrors() {
				return errorAggregator
			}

			return nil
		})
	})
}

// performBatchInsert executes a single batch insert
func (bp *BulkProcessor) performBatchInsert(records []interface{}) error {
	query := bp.db.CreateInBatches(records, bp.config.BatchSize)

	switch bp.config.OnConflict {
	case "ignore":
		query = query.Clauses(clause.OnConflict{DoNothing: true})
	case "update":
		query = query.Clauses(clause.OnConflict{UpdateAll: true})
	}

	if err := query.Error; err != nil {
		return errors.NewDatabaseError("batch_insert", "INSERT", "", err, true)
	}

	return nil
}

// Close cleanly shuts down the bulk processor
func (bp *BulkProcessor) Close() error {
	if bp.inserter != nil {
		return bp.inserter.Close()
	}
	return nil
}

// GetStats returns statistics about the bulk processor
func (bp *BulkProcessor) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"batch_size":     bp.config.BatchSize,
		"flush_interval": bp.config.FlushInterval,
		"max_retries":    bp.config.MaxRetries,
		"on_conflict":    bp.config.OnConflict,
	}
}