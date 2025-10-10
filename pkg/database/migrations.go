package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Execer interface that both *sql.DB and *sql.Tx implement
type Execer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

// Migration represents a single database migration
type Migration struct {
	Version     int       `json:"version"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SQL         string    `json:"sql"`
	Applied     bool      `json:"applied"`
	AppliedAt   time.Time `json:"applied_at,omitempty"`
}

// MigrationManager handles database migrations for SQLite
type MigrationManager struct {
	db        *gorm.DB
	sqlDB     *sql.DB
	dataPath  string
	backupDir string
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(db *gorm.DB, dataPath string) (*MigrationManager, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	backupDir := filepath.Join(dataPath, "backups")
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	return &MigrationManager{
		db:        db,
		sqlDB:     sqlDB,
		dataPath:  dataPath,
		backupDir: backupDir,
	}, nil
}

// InitializeMigrationSystem sets up the migration tracking system
func (mm *MigrationManager) InitializeMigrationSystem() error {
	// Check if the old schema_migrations table exists and migrate it
	var tableExists bool
	err := mm.sqlDB.QueryRow(`
		SELECT 1 FROM sqlite_master
		WHERE type='table' AND name='schema_migrations'
	`).Scan(&tableExists)

	if err == nil && tableExists {
		// Check if it's the old format by looking for the 'filename' column
		var hasFilenameColumn bool
		err = mm.sqlDB.QueryRow(`
			SELECT 1 FROM pragma_table_info('schema_migrations')
			WHERE name='filename'
		`).Scan(&hasFilenameColumn)

		if err == nil && hasFilenameColumn {
			log.Println("Migrating old schema_migrations table to new format...")
			// Rename the old table
			if _, err := mm.sqlDB.Exec("ALTER TABLE schema_migrations RENAME TO schema_migrations_old"); err != nil {
				return fmt.Errorf("failed to rename old migrations table: %w", err)
			}
		}
	}

	// Create the new migrations table
	createMigrationsTable := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			checksum TEXT
		);
	`

	if _, err := mm.sqlDB.Exec(createMigrationsTable); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	return nil
}

// GetAppliedMigrations returns the list of applied migrations
func (mm *MigrationManager) GetAppliedMigrations() ([]Migration, error) {
	// First, ensure the schema_migrations table exists
	if err := mm.InitializeMigrationSystem(); err != nil {
		return nil, fmt.Errorf("failed to initialize migration system: %w", err)
	}

	rows, err := mm.sqlDB.Query(`
		SELECT version, name, description, applied_at
		FROM schema_migrations
		ORDER BY version
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query applied migrations: %w", err)
	}
	defer rows.Close()

	var migrations []Migration
	for rows.Next() {
		var m Migration
		var description sql.NullString
		err := rows.Scan(&m.Version, &m.Name, &description, &m.AppliedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan migration row: %w", err)
		}
		m.Description = description.String
		m.Applied = true
		migrations = append(migrations, m)
	}

	return migrations, nil
}

// IsMigrationApplied checks if a specific migration version has been applied
func (mm *MigrationManager) IsMigrationApplied(version int) (bool, error) {
	// First, ensure the schema_migrations table exists
	if err := mm.InitializeMigrationSystem(); err != nil {
		return false, fmt.Errorf("failed to initialize migration system: %w", err)
	}

	var count int
	err := mm.sqlDB.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateBackup creates a backup of the current database
func (mm *MigrationManager) CreateBackup() (string, error) {
	timestamp := time.Now().Format("20060102_150405")
	backupPath := filepath.Join(mm.backupDir, fmt.Sprintf("imagehoarder_%s.db", timestamp))

	dbPath := filepath.Join(mm.dataPath, "imagehoarder.db")

	// Read source file
	sourceData, err := os.ReadFile(dbPath)
	if err != nil {
		return "", fmt.Errorf("failed to read source database: %w", err)
	}

	// Write backup file
	if err := os.WriteFile(backupPath, sourceData, 0644); err != nil {
		return "", fmt.Errorf("failed to write backup: %w", err)
	}

	log.Printf("Database backup created: %s", backupPath)
	return backupPath, nil
}

// CleanupOldBackups removes backups older than the specified number of days
func (mm *MigrationManager) CleanupOldBackups(daysToKeep int) error {
	entries, err := os.ReadDir(mm.backupDir)
	if err != nil {
		return fmt.Errorf("failed to read backup directory: %w", err)
	}

	cutoff := time.Now().AddDate(0, 0, -daysToKeep)

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".db") {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			if info.ModTime().Before(cutoff) {
				backupPath := filepath.Join(mm.backupDir, entry.Name())
				if err := os.Remove(backupPath); err != nil {
					log.Printf("Failed to remove old backup %s: %v", backupPath, err)
				} else {
					log.Printf("Removed old backup: %s", entry.Name())
				}
			}
		}
	}

	return nil
}

// ApplyMigration applies a single migration
func (mm *MigrationManager) ApplyMigration(migration Migration) error {
	// Check if already applied
	applied, err := mm.IsMigrationApplied(migration.Version)
	if err != nil {
		return fmt.Errorf("failed to check migration status: %w", err)
	}

	if applied {
		log.Printf("Migration %d (%s) already applied, skipping", migration.Version, migration.Name)
		return nil
	}

	log.Printf("Applying migration %d: %s", migration.Version, migration.Name)

	// Begin transaction
	tx, err := mm.sqlDB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Apply migration SQL using proper statement parsing
	if err := mm.applySchemaFromString(tx, migration.SQL); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to apply migration SQL: %w", err)
	}

	// Record migration as applied
	_, err = tx.Exec(`
		INSERT INTO schema_migrations (version, name, description, applied_at)
		VALUES (?, ?, ?, ?)
	`, migration.Version, migration.Name, migration.Description, time.Now())

	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to record migration: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migration: %w", err)
	}

	log.Printf("Migration %d applied successfully", migration.Version)
	return nil
}

// GetPendingMigrations returns migrations that haven't been applied yet
func (mm *MigrationManager) GetPendingMigrations() ([]Migration, error) {
	allMigrations := mm.getAllMigrations()
	appliedMigrations, err := mm.GetAppliedMigrations()
	if err != nil {
		return nil, err
	}

	appliedVersions := make(map[int]bool)
	for _, applied := range appliedMigrations {
		appliedVersions[applied.Version] = true
	}

	var pending []Migration
	for _, migration := range allMigrations {
		if !appliedVersions[migration.Version] {
			pending = append(pending, migration)
		}
	}

	return pending, nil
}

// RunAllPendingMigrations applies all pending migrations
func (mm *MigrationManager) RunAllPendingMigrations(createBackup bool) error {
	pending, err := mm.GetPendingMigrations()
	if err != nil {
		return fmt.Errorf("failed to get pending migrations: %w", err)
	}

	if len(pending) == 0 {
		log.Println("No pending migrations")
		return nil
	}

	// Create backup before running migrations
	if createBackup {
		if _, err := mm.CreateBackup(); err != nil {
			return fmt.Errorf("failed to create backup before migrations: %w", err)
		}
	}

	log.Printf("Running %d pending migrations", len(pending))

	for _, migration := range pending {
		if err := mm.ApplyMigration(migration); err != nil {
			return fmt.Errorf("failed to apply migration %d: %w", migration.Version, err)
		}
	}

	log.Printf("All %d migrations applied successfully", len(pending))
	return nil
}

// applySchemaFromString parses and executes SQL statements from a string
func (mm *MigrationManager) applySchemaFromString(exec Execer, schema string) error {
	lines := strings.Split(schema, "\n")
	var currentStatement strings.Builder

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}

		if currentStatement.Len() > 0 {
			currentStatement.WriteString(" ")
		}
		currentStatement.WriteString(line)

		if strings.HasSuffix(line, ";") {
			stmt := strings.TrimSpace(currentStatement.String())
			stmt = strings.TrimSuffix(stmt, ";")
			if stmt != "" {
				if _, err := exec.Exec(stmt); err != nil {
					return fmt.Errorf("failed to execute statement: %s\nError: %w", stmt, err)
				}
			}
			currentStatement.Reset()
		}
	}

	return nil
}

// getAllMigrations returns all available migrations (hardcoded for now)
func (mm *MigrationManager) getAllMigrations() []Migration {
	return []Migration{
		{
			Version:     1,
			Name:        "initial_schema",
			Description: "Create initial database schema with tables and views",
			SQL: `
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
			`,
		},
		{
			Version:     2,
			Name:        "add_app_settings",
			Description: "Create app_settings table for application configuration",
			SQL: `
-- App Settings table
CREATE TABLE IF NOT EXISTS app_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    key TEXT UNIQUE NOT NULL,
    value TEXT,
    data_type TEXT DEFAULT 'string',
    description TEXT,
    category TEXT DEFAULT 'general'
);

-- Insert default settings
INSERT OR IGNORE INTO app_settings (key, value, data_type, description, category) VALUES
    ('concurrent_workers', '4', 'integer', 'Number of concurrent workers for image processing', 'performance'),
    ('distance_threshold', '5', 'integer', 'Hamming distance threshold for duplicate detection', 'detection'),
    ('size_threshold', '100', 'integer', 'Minimum file size in bytes for processing', 'detection'),
    ('hash_algorithm', 'average', 'string', 'Hashing algorithm to use (average, difference, perception)', 'detection'),
    ('classification_enabled', 'false', 'boolean', 'Enable AI-powered image classification', 'classification'),
    ('classification_provider', '', 'string', 'AI provider for classification (openai, anthropic, google, ollama)', 'classification'),
    ('auto_backup', 'true', 'boolean', 'Automatically create backups before migrations', 'backup'),
    ('backup_retention_days', '30', 'integer', 'Number of days to retain backup files', 'backup');

-- Create index for faster lookups
CREATE INDEX IF NOT EXISTS idx_app_settings_key ON app_settings(key);
CREATE INDEX IF NOT EXISTS idx_app_settings_category ON app_settings(category);
			`,
		},
		{
			Version:     3,
			Name:        "add_views",
			Description: "Add hash distance view and potential match details view",
			SQL: `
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

-- Potential match details view (with correct name for compatibility)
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
			`,
		},
		{
			Version:     4,
			Name:        "restructure_app_settings",
			Description: "Convert app_settings from key-value to structured table",
			SQL: `
-- Save existing data
CREATE TABLE IF NOT EXISTS app_settings_backup AS SELECT * FROM app_settings;

-- Drop the old table
DROP TABLE app_settings;

-- Create new structured app_settings table
CREATE TABLE IF NOT EXISTS app_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,

    -- Classification Provider Configuration
    classification_provider TEXT DEFAULT 'ollama',
    classification_api_key_encrypted TEXT,
    classification_base_url TEXT,
    classification_model TEXT,
    classification_max_retries INTEGER DEFAULT 3,
    classification_timeout INTEGER DEFAULT 30,

    -- Processing Configuration
    concurrent_workers INTEGER DEFAULT 4,
    distance_threshold INTEGER DEFAULT 5,
    size_threshold INTEGER DEFAULT 100000,
    hash_algorithm TEXT DEFAULT 'average',

    -- Additional configuration as JSON for extensibility
    extra_config TEXT
);

-- Migrate data from backup to new structure
INSERT INTO app_settings (
    classification_provider,
    concurrent_workers,
    distance_threshold,
    size_threshold,
    hash_algorithm
)
SELECT
    COALESCE((SELECT value FROM app_settings_backup WHERE key = 'classification_provider'), 'ollama') as classification_provider,
    COALESCE(CAST((SELECT value FROM app_settings_backup WHERE key = 'concurrent_workers') AS INTEGER), 4) as concurrent_workers,
    COALESCE(CAST((SELECT value FROM app_settings_backup WHERE key = 'distance_threshold') AS INTEGER), 5) as distance_threshold,
    COALESCE(CAST((SELECT value FROM app_settings_backup WHERE key = 'size_threshold') AS INTEGER), 100000) as size_threshold,
    COALESCE((SELECT value FROM app_settings_backup WHERE key = 'hash_algorithm'), 'average') as hash_algorithm
WHERE NOT EXISTS (SELECT 1 FROM app_settings);

-- Clean up backup table
DROP TABLE app_settings_backup;
			`,
		},
		{
			Version:     5,
			Name:        "clustering_schema",
			Description: "Add clustering tables for efficient duplicate detection",
			SQL: `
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
			`,
		},
		{
			Version:     6,
			Name:        "cluster_status",
			Description: "Add status column to duplicate_clusters for tracking resolved clusters",
			SQL: `
-- Add status column to duplicate_clusters table
ALTER TABLE duplicate_clusters ADD COLUMN status TEXT DEFAULT 'pending';

-- Create index for faster filtering by status
CREATE INDEX IF NOT EXISTS idx_duplicate_clusters_status ON duplicate_clusters(status);
			`,
		},
		{
			Version:     7,
			Name:        "flagged_images",
			Description: "Add flagged images table for saving important images",
			SQL: `
-- Flagged Images table
CREATE TABLE IF NOT EXISTS flagged_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    image_file_id INTEGER NOT NULL,
    flagged_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    notes TEXT,
    tags TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (image_file_id) REFERENCES image_files(id) ON DELETE CASCADE,
    UNIQUE(image_file_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_flagged_images_flagged_at ON flagged_images(flagged_at);
CREATE INDEX IF NOT EXISTS idx_flagged_images_image_file_id ON flagged_images(image_file_id);
			`,
		},
		{
			Version:     8,
			Name:        "export_settings",
			Description: "Add export folder settings to app_settings",
			SQL: `
-- Add default_flagged_export_path column for flagged image exports
ALTER TABLE app_settings ADD COLUMN default_flagged_export_path TEXT DEFAULT './flagged_exports';
			`,
		},
		{
			Version:     9,
			Name:        "flagged_images_export_tracking",
			Description: "Add export tracking fields to flagged_images table",
			SQL: `
-- Add exported_at column to track when an image was exported
ALTER TABLE flagged_images ADD COLUMN exported_at DATETIME DEFAULT NULL;

-- Add export_path column to track where an image was exported
ALTER TABLE flagged_images ADD COLUMN export_path TEXT;

-- Create index for faster filtering by export status
CREATE INDEX IF NOT EXISTS idx_flagged_images_exported_at ON flagged_images(exported_at);
			`,
		},
	}
}