package sqlite

import (
	"fmt"
	"gorm.io/gorm"
)

// InitializeSQLiteSchema runs the SQLite schema initialization after DB connection is established
func InitializeSQLiteSchema(db *gorm.DB) error {
	// Run migrations
	if err := RunSQLiteMigrations(db); err != nil {
		return fmt.Errorf("failed to run SQLite migrations: %w", err)
	}

	return nil
}