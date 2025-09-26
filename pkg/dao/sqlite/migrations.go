package sqlite

import (
	"database/sql"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// SQLite migration content embedded as string
const initialSQLiteSchema = `
-- Initial SQLite schema for imagehoarder
-- SQLite version of PostgreSQL schema with adaptations

-- Enable foreign keys
PRAGMA foreign_keys = ON;

-- Scan Passes table
CREATE TABLE IF NOT EXISTS scan_passes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    target TEXT NOT NULL,
    files_found INTEGER DEFAULT 0,
    images_found INTEGER DEFAULT 0,
    start_time DATETIME,
    finished_time DATETIME,
    duration INTEGER DEFAULT 0,
    error_msg TEXT DEFAULT '',
    archived_at DATETIME,
    size_threshold INTEGER DEFAULT 0,
    distance_threshold INTEGER DEFAULT 0,
    concurrent_workers INTEGER DEFAULT 0,
    potential_matches INTEGER DEFAULT 0,
    previous_scan_id INTEGER,
    scan_type TEXT DEFAULT 'full',
    baseline_created BOOLEAN DEFAULT FALSE,
    images_processed INTEGER DEFAULT 0,
    status TEXT DEFAULT 'pending',
    current_step TEXT DEFAULT '',
    FOREIGN KEY (previous_scan_id) REFERENCES scan_passes(id)
);

-- Image Files table
CREATE TABLE IF NOT EXISTS image_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    file_name TEXT NOT NULL,
    file_path TEXT NOT NULL,
    thumbnail BLOB,
    file_size INTEGER NOT NULL,
    image_hash TEXT CHECK(image_hash GLOB '[0-9]*'),
    hash_kind INTEGER,
    hash_error TEXT,
    modified_at DATETIME,
    extension TEXT,
    scan_pass_id INTEGER NOT NULL,
    decode_error TEXT,
    exif_error TEXT,
    exif_data JSON,
    uuid TEXT DEFAULT (lower(hex(randomblob(4))) || '-' || lower(hex(randomblob(2))) || '-4' || substr(lower(hex(randomblob(2))),2) || '-' || substr('ab89',abs(random()) % 4 + 1, 1) || substr(lower(hex(randomblob(2))),2) || '-' || lower(hex(randomblob(6)))),
    width INTEGER,
    height INTEGER,
    aspect_ratio TEXT,
    status TEXT DEFAULT 'active',
    classification TEXT,
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id)
);

-- Potential Matches table
CREATE TABLE IF NOT EXISTS potential_matches (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    target INTEGER NOT NULL,
    match INTEGER NOT NULL,
    confidence INTEGER,
    match_details JSON,
    ignored_at INTEGER,
    archived_at DATETIME,
    selected_image_id INTEGER,
    moved_image_id INTEGER,
    decision_type TEXT,
    decision_made_at DATETIME,
    UNIQUE(target, match)
);

-- Folder Scan History table
CREATE TABLE IF NOT EXISTS folder_scan_histories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    folder_path TEXT UNIQUE NOT NULL,
    last_scanned_at DATETIME,
    file_count INTEGER DEFAULT 0,
    total_size INTEGER DEFAULT 0,
    scan_pass_id INTEGER,
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_image_files_scan_pass ON image_files(scan_pass_id);
CREATE INDEX IF NOT EXISTS idx_image_files_hash ON image_files(image_hash, hash_kind);
CREATE INDEX IF NOT EXISTS idx_image_files_size ON image_files(file_size);
CREATE INDEX IF NOT EXISTS idx_potential_matches_target ON potential_matches(target);
CREATE INDEX IF NOT EXISTS idx_potential_matches_match ON potential_matches(match);
CREATE INDEX IF NOT EXISTS idx_potential_matches_confidence ON potential_matches(confidence);
CREATE INDEX IF NOT EXISTS idx_scan_passes_previous ON scan_passes(previous_scan_id);

-- Hash distance view (SQLite version)
CREATE VIEW IF NOT EXISTS hash_distance_view AS
SELECT
    if1.scan_pass_id,
    if1.id as target,
    if2.id as comparison,
    CAST(if1.image_hash AS INTEGER) - CAST(if2.image_hash AS INTEGER) as distance,
    ABS(CAST(if1.image_hash AS INTEGER) - CAST(if2.image_hash AS INTEGER)) as abs_distance,
    if1.file_size as target_size,
    if2.file_size as comparison_size,
    if1.file_name as target_name,
    if2.file_name as comparison_name,
    if1.width as target_width,
    if2.width as comparison_width,
    if1.height as target_height,
    if2.height as comparison_height
FROM image_files if1
INNER JOIN image_files if2 ON if1.id != if2.id
    AND if1.scan_pass_id = if2.scan_pass_id
WHERE if1.image_hash != '0' AND if2.image_hash != '0'
    AND if1.image_hash IS NOT NULL AND if2.image_hash IS NOT NULL
ORDER BY abs_distance;

-- Potential match details view
CREATE VIEW IF NOT EXISTS potential_match_details_view AS
SELECT
    pm.id,
    pm.target,
    pm.match,
    pm.confidence,
    pm.match_details,
    pm.ignored_at,
    pm.archived_at,
    pm.selected_image_id,
    pm.moved_image_id,
    pm.decision_type,
    pm.decision_made_at,
    t.file_path as target_filepath,
    t.file_name as target_filename,
    t.file_size as target_filesize,
    t.scan_pass_id as target_scan_pass_id,
    t.thumbnail as target_thumbnail,
    m.file_path as match_filepath,
    m.file_name as match_filename,
    m.file_size as match_filesize,
    m.scan_pass_id as match_scan_pass_id,
    m.thumbnail as match_thumbnail
FROM potential_matches pm
INNER JOIN image_files t ON pm.target = t.id
INNER JOIN image_files m ON pm.match = m.id;
`

// RunSQLiteMigrations executes SQLite schema initialization
func RunSQLiteMigrations(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Create migrations table to track applied migrations
	if err := createMigrationsTable(sqlDB); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Check if initial schema has been applied
	if applied, err := isMigrationApplied(sqlDB, "001_initial_schema"); err != nil {
		return fmt.Errorf("failed to check if initial schema is applied: %w", err)
	} else if applied {
		return nil // Schema already applied
	}

	fmt.Println("Applying initial SQLite schema...")
	if err := applySchemaFromString(sqlDB, initialSQLiteSchema); err != nil {
		return fmt.Errorf("failed to apply initial schema: %w", err)
	}

	if err := markMigrationApplied(sqlDB, "001_initial_schema"); err != nil {
		return fmt.Errorf("failed to mark initial schema as applied: %w", err)
	}

	return nil
}

func createMigrationsTable(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			filename TEXT UNIQUE NOT NULL,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`
	_, err := db.Exec(query)
	return err
}

func isMigrationApplied(db *sql.DB, filename string) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE filename = ?", filename).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func applySchemaFromString(db *sql.DB, schema string) error {
	// Split content by semicolon and newline to properly handle multi-line statements
	lines := strings.Split(schema, "\n")
	var currentStatement strings.Builder

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}

		// Add line to current statement
		if currentStatement.Len() > 0 {
			currentStatement.WriteString(" ")
		}
		currentStatement.WriteString(line)

		// If line ends with semicolon, execute the statement
		if strings.HasSuffix(line, ";") {
			stmt := strings.TrimSpace(currentStatement.String())
			stmt = strings.TrimSuffix(stmt, ";") // Remove trailing semicolon

			if stmt != "" {
				if _, err := db.Exec(stmt); err != nil {
					return fmt.Errorf("failed to execute statement: %s\nError: %w", stmt, err)
				}
			}

			// Reset for next statement
			currentStatement.Reset()
		}
	}

	// Execute any remaining statement that doesn't end with semicolon
	if currentStatement.Len() > 0 {
		stmt := strings.TrimSpace(currentStatement.String())
		if stmt != "" {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("failed to execute statement: %s\nError: %w", stmt, err)
			}
		}
	}

	return nil
}

func markMigrationApplied(db *sql.DB, filename string) error {
	_, err := db.Exec("INSERT INTO schema_migrations (filename) VALUES (?)", filename)
	return err
}