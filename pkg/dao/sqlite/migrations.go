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
CREATE VIEW IF NOT EXISTS potential_match_details AS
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

// Baseline and import migration for smart import/export
const baselineAndImportMigrationSchema = `
-- Baseline and Import tables for duplicate prevention

-- Baseline Scans table
CREATE TABLE IF NOT EXISTS baseline_scans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    scan_pass_id INTEGER NOT NULL,
    folder_path TEXT NOT NULL,
    enabled BOOLEAN DEFAULT 1,
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_baseline_scans_enabled ON baseline_scans(enabled);
CREATE INDEX IF NOT EXISTS idx_baseline_scans_scan_pass ON baseline_scans(scan_pass_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_baseline_scans_folder ON baseline_scans(folder_path) WHERE enabled = 1;

-- Import Sessions table
CREATE TABLE IF NOT EXISTS import_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    source_path TEXT NOT NULL,
    scan_pass_id INTEGER,
    baseline_scan_id INTEGER,
    status TEXT DEFAULT 'scanning',
    total_images INTEGER DEFAULT 0,
    duplicate_count INTEGER DEFAULT 0,
    unique_count INTEGER DEFAULT 0,
    imported_count INTEGER DEFAULT 0,
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id) ON DELETE CASCADE,
    FOREIGN KEY (baseline_scan_id) REFERENCES baseline_scans(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_import_sessions_scan_pass ON import_sessions(scan_pass_id);
CREATE INDEX IF NOT EXISTS idx_import_sessions_baseline ON import_sessions(baseline_scan_id);
CREATE INDEX IF NOT EXISTS idx_import_sessions_status ON import_sessions(status);

-- Import Decisions table
CREATE TABLE IF NOT EXISTS import_decisions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    import_session_id INTEGER NOT NULL,
    image_file_id INTEGER NOT NULL,
    decision TEXT DEFAULT 'pending',
    matched_baseline_image_id INTEGER,
    confidence REAL DEFAULT 0,
    notes TEXT,
    FOREIGN KEY (import_session_id) REFERENCES import_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE,
    FOREIGN KEY (matched_baseline_image_id) REFERENCES image_files(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_import_decisions_session ON import_decisions(import_session_id);
CREATE INDEX IF NOT EXISTS idx_import_decisions_image ON import_decisions(image_file_id);
CREATE INDEX IF NOT EXISTS idx_import_decisions_decision ON import_decisions(decision);
CREATE INDEX IF NOT EXISTS idx_import_decisions_matched ON import_decisions(matched_baseline_image_id);

-- Add is_baseline column to image_files table
ALTER TABLE image_files ADD COLUMN is_baseline BOOLEAN DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_image_files_baseline ON image_files(is_baseline) WHERE is_baseline = 1;
`

// App settings migration for application configuration
const appSettingsMigrationSchema = `
-- App Settings table for application configuration
CREATE TABLE IF NOT EXISTS app_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    concurrent_workers INTEGER DEFAULT 4,
    distance_threshold INTEGER DEFAULT 5,
    size_threshold INTEGER DEFAULT 100000,
    hash_algorithm TEXT DEFAULT 'average',
    log_level TEXT DEFAULT 'info',
    log_path TEXT DEFAULT 'logs',
    default_flagged_export_path TEXT DEFAULT './flagged_exports'
);

-- Insert default settings if none exist
INSERT OR IGNORE INTO app_settings (id) VALUES (1);
`

// Migration to add missing columns to app_settings table
const addAppSettingsColumnsMigration = `
-- Add log_level column if it doesn't exist
ALTER TABLE app_settings ADD COLUMN log_level TEXT DEFAULT 'info';

-- Add log_path column if it doesn't exist
ALTER TABLE app_settings ADD COLUMN log_path TEXT DEFAULT 'logs';

-- Add setup_completed column if it doesn't exist
ALTER TABLE app_settings ADD COLUMN setup_completed BOOLEAN DEFAULT 0;

-- Add baseline_folder column for smart import feature
ALTER TABLE app_settings ADD COLUMN baseline_folder TEXT DEFAULT '';
`

// Export history migration for tracking exports and preventing duplicates
const exportHistoryMigrationSchema = `
-- Export tracking tables for duplicate prevention

-- Export Sessions table
CREATE TABLE IF NOT EXISTS export_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME,
    target_folder TEXT NOT NULL,
    total_images INTEGER DEFAULT 0,
    exported_count INTEGER DEFAULT 0,
    skipped_count INTEGER DEFAULT 0,
    updated_count INTEGER DEFAULT 0,
    status TEXT DEFAULT 'pending'
);

CREATE INDEX IF NOT EXISTS idx_export_sessions_status ON export_sessions(status);
CREATE INDEX IF NOT EXISTS idx_export_sessions_created ON export_sessions(created_at);

-- Export History table
CREATE TABLE IF NOT EXISTS export_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    image_file_id INTEGER NOT NULL,
    export_path TEXT NOT NULL,
    image_hash TEXT,
    file_size INTEGER,
    export_session_id INTEGER,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE,
    FOREIGN KEY (export_session_id) REFERENCES export_sessions(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_export_history_image ON export_history(image_file_id);
CREATE INDEX IF NOT EXISTS idx_export_history_path ON export_history(export_path);
CREATE INDEX IF NOT EXISTS idx_export_history_hash ON export_history(image_hash);
CREATE INDEX IF NOT EXISTS idx_export_history_session ON export_history(export_session_id);
`

// Clustering migration for efficient duplicate detection
const clusteringMigrationSchema = `
-- Clustering tables for efficient duplicate detection

-- Duplicate Clusters table
CREATE TABLE IF NOT EXISTS duplicate_clusters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    representative_image_id INTEGER NOT NULL,
    size_count INTEGER DEFAULT 1,
    confidence_score REAL DEFAULT 1.0,
    scan_pass_id INTEGER,
    FOREIGN KEY (representative_image_id) REFERENCES image_files(id),
    FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id)
);

-- Cluster Members table for many-to-many relationship
CREATE TABLE IF NOT EXISTS cluster_members (
    cluster_id INTEGER NOT NULL,
    image_id INTEGER NOT NULL,
    confidence REAL DEFAULT 1.0,
    is_representative BOOLEAN DEFAULT FALSE,
    added_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (cluster_id, image_id),
    FOREIGN KEY (cluster_id) REFERENCES duplicate_clusters(id) ON DELETE CASCADE,
    FOREIGN KEY (image_id) REFERENCES image_files(id) ON DELETE CASCADE
);

-- LSH Buckets table for fast similarity lookups
CREATE TABLE IF NOT EXISTS lsh_buckets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    bucket_hash TEXT NOT NULL,
    image_id INTEGER NOT NULL,
    hash_function_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (image_id) REFERENCES image_files(id) ON DELETE CASCADE
);

-- Clustering configuration table
CREATE TABLE IF NOT EXISTS clustering_config (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    similarity_threshold REAL DEFAULT 0.85,
    hash_prefix_bits INTEGER DEFAULT 16,
    num_hash_functions INTEGER DEFAULT 5,
    min_cluster_size INTEGER DEFAULT 2,
    max_cluster_size INTEGER DEFAULT 50,
    is_active BOOLEAN DEFAULT TRUE
);

-- Indexes for clustering performance
CREATE INDEX IF NOT EXISTS idx_duplicate_clusters_representative ON duplicate_clusters(representative_image_id);
CREATE INDEX IF NOT EXISTS idx_duplicate_clusters_scan_pass ON duplicate_clusters(scan_pass_id);
CREATE INDEX IF NOT EXISTS idx_cluster_members_cluster ON cluster_members(cluster_id);
CREATE INDEX IF NOT EXISTS idx_cluster_members_image ON cluster_members(image_id);
CREATE INDEX IF NOT EXISTS idx_cluster_members_representative ON cluster_members(is_representative);
CREATE INDEX IF NOT EXISTS idx_lsh_buckets_hash ON lsh_buckets(bucket_hash);
CREATE INDEX IF NOT EXISTS idx_lsh_buckets_image ON lsh_buckets(image_id);
CREATE INDEX IF NOT EXISTS idx_lsh_buckets_function ON lsh_buckets(hash_function_id);

-- Optimized cluster comparison view
CREATE VIEW IF NOT EXISTS cluster_comparisons AS
SELECT
    c1.id as cluster1_id,
    c2.id as cluster2_id,
    c1.representative_image_id as target,
    c2.representative_image_id as comparison,
    ABS(CAST(i1.image_hash AS INTEGER) - CAST(i2.image_hash AS INTEGER)) as distance,
    c1.confidence_score as cluster1_confidence,
    c2.confidence_score as cluster2_confidence,
    c1.size_count as cluster1_size,
    c2.size_count as cluster2_size
FROM duplicate_clusters c1
CROSS JOIN duplicate_clusters c2
INNER JOIN image_files i1 ON c1.representative_image_id = i1.id
INNER JOIN image_files i2 ON c2.representative_image_id = i2.id
WHERE c1.id < c2.id
    AND i1.image_hash IS NOT NULL
    AND i2.image_hash IS NOT NULL
    AND i1.image_hash != '0'
    AND i2.image_hash != '0'
ORDER BY distance;

-- Insert default clustering configuration
INSERT OR IGNORE INTO clustering_config (id) VALUES (1);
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

	// Apply initial schema
	if applied, err := isMigrationApplied(sqlDB, "001_initial_schema"); err != nil {
		return fmt.Errorf("failed to check if initial schema is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying initial SQLite schema...")
		if err := applySchemaFromString(sqlDB, initialSQLiteSchema); err != nil {
			return fmt.Errorf("failed to apply initial schema: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "001_initial_schema"); err != nil {
			return fmt.Errorf("failed to mark initial schema as applied: %w", err)
		}
	}

	// Apply clustering migration
	if applied, err := isMigrationApplied(sqlDB, "002_clustering_schema"); err != nil {
		return fmt.Errorf("failed to check if clustering schema is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying clustering schema...")
		if err := applySchemaFromString(sqlDB, clusteringMigrationSchema); err != nil {
			return fmt.Errorf("failed to apply clustering schema: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "002_clustering_schema"); err != nil {
			return fmt.Errorf("failed to mark clustering schema as applied: %w", err)
		}
	}

	// Apply baseline and import migration
	if applied, err := isMigrationApplied(sqlDB, "003_baseline_and_import"); err != nil {
		return fmt.Errorf("failed to check if baseline and import schema is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying baseline and import schema...")
		if err := applySchemaFromString(sqlDB, baselineAndImportMigrationSchema); err != nil {
			return fmt.Errorf("failed to apply baseline and import schema: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "003_baseline_and_import"); err != nil {
			return fmt.Errorf("failed to mark baseline and import schema as applied: %w", err)
		}
	}

	// Apply export history migration
	if applied, err := isMigrationApplied(sqlDB, "004_export_history"); err != nil {
		return fmt.Errorf("failed to check if export history schema is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying export history schema...")
		if err := applySchemaFromString(sqlDB, exportHistoryMigrationSchema); err != nil {
			return fmt.Errorf("failed to apply export history schema: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "004_export_history"); err != nil {
			return fmt.Errorf("failed to mark export history schema as applied: %w", err)
		}
	}

	// Apply app settings migration
	if applied, err := isMigrationApplied(sqlDB, "005_app_settings"); err != nil {
		return fmt.Errorf("failed to check if app settings schema is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying app settings schema...")
		if err := applySchemaFromString(sqlDB, appSettingsMigrationSchema); err != nil {
			return fmt.Errorf("failed to apply app settings schema: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "005_app_settings"); err != nil {
			return fmt.Errorf("failed to mark app settings schema as applied: %w", err)
		}
	}

	// Apply app settings columns migration (handles adding missing columns)
	if applied, err := isMigrationApplied(sqlDB, "006_add_app_settings_columns"); err != nil {
		return fmt.Errorf("failed to check if app settings columns migration is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying app settings columns migration...")
		if err := addMissingAppSettingsColumns(sqlDB); err != nil {
			return fmt.Errorf("failed to add missing app settings columns: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "006_add_app_settings_columns"); err != nil {
			return fmt.Errorf("failed to mark app settings columns migration as applied: %w", err)
		}
	}

	// Apply photo_captured_at column migration for EXIF-based date organization
	if applied, err := isMigrationApplied(sqlDB, "007_add_photo_captured_at"); err != nil {
		return fmt.Errorf("failed to check if photo_captured_at column migration is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying photo_captured_at column migration...")
		if err := applySchemaFromString(sqlDB, addPhotoCapturedAtColumnMigration); err != nil {
			return fmt.Errorf("failed to add photo_captured_at column: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "007_add_photo_captured_at"); err != nil {
			return fmt.Errorf("failed to mark photo_captured_at column migration as applied: %w", err)
		}
	}

	// Apply flagged images migration for baseline import workflow
	if applied, err := isMigrationApplied(sqlDB, "008_flagged_images"); err != nil {
		return fmt.Errorf("failed to check if flagged images schema is applied: %w", err)
	} else if !applied {
		fmt.Println("Applying flagged images schema...")
		if err := applySchemaFromString(sqlDB, flaggedImagesMigrationSchema); err != nil {
			return fmt.Errorf("failed to apply flagged images schema: %w", err)
		}

		// Rename old columns if they exist
		if err := renameFlaggedImagesColumns(sqlDB); err != nil {
			return fmt.Errorf("failed to rename flagged images columns: %w", err)
		}

		if err := markMigrationApplied(sqlDB, "008_flagged_images"); err != nil {
			return fmt.Errorf("failed to mark flagged images schema as applied: %w", err)
		}
	}

	return nil
}

func createMigrationsTable(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS dao_schema_migrations (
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
	err := db.QueryRow("SELECT COUNT(*) FROM dao_schema_migrations WHERE filename = ?", filename).Scan(&count)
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
	_, err := db.Exec("INSERT INTO dao_schema_migrations (filename) VALUES (?)", filename)
	return err
}

// Migration to add photo_captured_at column for EXIF date organization
const addPhotoCapturedAtColumnMigration = `
-- Add photo_captured_at column to image_files for EXIF-based date organization
ALTER TABLE image_files ADD COLUMN photo_captured_at DATETIME;
`

// Flagged images migration to transform from export to baseline import workflow
const flaggedImagesMigrationSchema = `
-- Flagged Images table for marking images to import to baseline
CREATE TABLE IF NOT EXISTS flagged_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    image_file_id INTEGER NOT NULL UNIQUE,
    flagged_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    notes TEXT,
    tags TEXT,
    imported_to_baseline_at DATETIME DEFAULT NULL,
    baseline_import_path TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_flagged_images_image_file ON flagged_images(image_file_id);
`

// renameFlaggedImagesColumns renames old export columns to new baseline import columns
func renameFlaggedImagesColumns(db *sql.DB) error {
	// Check if flagged_images table exists
	var tableExists bool
	err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='flagged_images'").Scan(&tableExists)
	if err != nil || !tableExists {
		// Table doesn't exist, nothing to rename
		return nil
	}

	// Get existing columns
	rows, err := db.Query("PRAGMA table_info(flagged_images)")
	if err != nil {
		return fmt.Errorf("failed to get flagged_images table info: %w", err)
	}
	defer rows.Close()

	existingColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, pk int
		var dfltValue interface{}
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &pk); err != nil {
			return fmt.Errorf("failed to scan column info: %w", err)
		}
		existingColumns[name] = true
	}

	// If old column names exist, we need to rename the table and recreate
	if existingColumns["exported_at"] || existingColumns["export_path"] {
		fmt.Println("  Migrating flagged_images from old column names...")

		// SQLite doesn't support RENAME COLUMN before 3.25.0, so we use the table recreation method
		_, err = db.Exec(`
			-- Create new table with correct column names
			CREATE TABLE flagged_images_new (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				image_file_id INTEGER NOT NULL UNIQUE,
				flagged_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				notes TEXT,
				tags TEXT,
				imported_to_baseline_at DATETIME DEFAULT NULL,
				baseline_import_path TEXT,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE
			);

			-- Copy data from old table (map old column names to new)
			INSERT INTO flagged_images_new (id, image_file_id, flagged_at, notes, tags, imported_to_baseline_at, baseline_import_path, created_at, updated_at)
			SELECT id, image_file_id, flagged_at, notes, tags, exported_at, export_path, created_at, updated_at
			FROM flagged_images;

			-- Drop old table
			DROP TABLE flagged_images;

			-- Rename new table to original name
			ALTER TABLE flagged_images_new RENAME TO flagged_images;

			-- Recreate indexes
			CREATE INDEX IF NOT EXISTS idx_flagged_images_image_file ON flagged_images(image_file_id);
		`)
		if err != nil {
			return fmt.Errorf("failed to migrate flagged_images columns: %w", err)
		}
	}

	return nil
}

// addMissingAppSettingsColumns adds missing columns to app_settings table
// This handles the case where the table was created by GORM auto-migration
// before all fields were added to the model
func addMissingAppSettingsColumns(db *sql.DB) error {
	// Define columns to add with their SQL definitions
	columnsToAdd := map[string]string{
		"log_level":        "TEXT DEFAULT 'info'",
		"log_path":         "TEXT DEFAULT 'logs'",
		"setup_completed":  "BOOLEAN DEFAULT 0",
		"baseline_folder":  "TEXT DEFAULT ''",
	}

	// Get existing columns
	rows, err := db.Query("PRAGMA table_info(app_settings)")
	if err != nil {
		return fmt.Errorf("failed to get table info: %w", err)
	}
	defer rows.Close()

	existingColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, pk int
		var dfltValue interface{}
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &pk); err != nil {
			return fmt.Errorf("failed to scan column info: %w", err)
		}
		existingColumns[name] = true
	}

	// Add missing columns
	for columnName, columnDef := range columnsToAdd {
		if !existingColumns[columnName] {
			stmt := fmt.Sprintf("ALTER TABLE app_settings ADD COLUMN %s %s", columnName, columnDef)
			fmt.Printf("  Adding column: %s\n", columnName)
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("failed to add column %s: %w", columnName, err)
			}
		}
	}

	return nil
}