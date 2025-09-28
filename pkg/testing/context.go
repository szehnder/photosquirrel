package testing

import (
	"io/ioutil"
	"os"
	"testing"

	"github.com/samber/do"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/app"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
	sqlitedao "github.com/szehnder/imagehoarder/pkg/dao/sqlite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestContext provides a complete testing environment for Photo Squirrel
type TestContext struct {
	T                *testing.T
	DB               *gorm.DB
	TempDir          string
	App              *app.App
	Injector         *do.Injector
	TestData         *TestDataManager
	Assertions       *TestAssertions
	originalInjector *do.Injector // Store original to restore later
}

// NewTestContext creates a new isolated testing environment
func NewTestContext(t *testing.T) *TestContext {
	// Create temporary directory
	tempDir, err := ioutil.TempDir("", "photosquirrel-test-*")
	require.NoError(t, err)

	// Create in-memory SQLite database for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Run migrations on test database
	err = runTestMigrations(db)
	require.NoError(t, err)

	// Create test configuration
	testConfig := config.AppConfig{
		ConcurrentWorkers: 2,
		DistanceThreshold: 15,
		SizeThreshold:     100, // Small threshold for test files
		HashAlgorithm:     "average",
		DatabaseType:      "sqlite",
		SQLite: struct {
			DatabasePath   string
			WALMode        bool
			CacheSize      int
			BusyTimeout    int
			ForeignKeys    bool
			JournalMode    string
		}{
			DatabasePath: ":memory:",
			WALMode:      false,
			CacheSize:    1000,
			BusyTimeout:  1000,
			ForeignKeys:  true,
			JournalMode:  "DELETE",
		},
	}

	// Create a fresh injector for each test to avoid pollution
	injector := do.New()

	// Temporarily override the default injector for this test
	// Store the original default injector
	originalInjector := do.DefaultInjector
	do.DefaultInjector = injector

	// Provide services to our custom injector
	do.ProvideValue(injector, &testConfig)
	do.ProvideValue(injector, testConfig)
	do.ProvideValue(injector, db)

	// Setup DAOs (using SQLite implementations for testing)
	setupTestDAOs(injector)

	// Create app instance
	appInstance := app.NewApp(injector)

	// Create test data manager
	testData := NewTestDataManager(tempDir, db)

	// Create test assertions
	assertions := NewTestAssertions(t, db)

	ctx := &TestContext{
		T:                t,
		DB:               db,
		TempDir:          tempDir,
		App:              appInstance,
		Injector:         injector,
		TestData:         testData,
		Assertions:       assertions,
		originalInjector: originalInjector,
	}

	// Setup cleanup
	t.Cleanup(func() {
		ctx.Cleanup()
	})

	return ctx
}

// Cleanup removes temporary files and closes database connections
func (ctx *TestContext) Cleanup() {
	if ctx.TempDir != "" {
		os.RemoveAll(ctx.TempDir)
	}

	if ctx.DB != nil {
		sqlDB, err := ctx.DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}

	// Restore the original default injector
	if ctx.originalInjector != nil {
		do.DefaultInjector = ctx.originalInjector
	}
}

// runTestMigrations applies the minimal schema needed for testing
func runTestMigrations(db *gorm.DB) error {
	// Define the minimal schema for testing
	err := db.Exec(`
		CREATE TABLE scan_passes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			target TEXT NOT NULL,
			start_time DATETIME,
			finished_time DATETIME,
			files_found INTEGER DEFAULT 0,
			images_found INTEGER DEFAULT 0,
			images_processed INTEGER DEFAULT 0,
			potential_matches INTEGER DEFAULT 0,
			error_msg TEXT,
			status TEXT DEFAULT 'active',
			current_step TEXT,
			duration INTEGER DEFAULT 0,
			archived_at DATETIME,
			size_threshold INTEGER NOT NULL DEFAULT 100,
			distance_threshold INTEGER NOT NULL DEFAULT 15,
			concurrent_workers INTEGER NOT NULL DEFAULT 2,
			previous_scan_id INTEGER,
			scan_type TEXT DEFAULT 'full',
			baseline_created BOOLEAN DEFAULT false
		);
	`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`
		CREATE TABLE image_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			file_name TEXT NOT NULL,
			file_path TEXT NOT NULL,
			thumbnail BLOB,
			file_size INTEGER NOT NULL,
			image_hash TEXT,
			hash_kind INTEGER,
			hash_error TEXT,
			modified_at DATETIME,
			extension TEXT,
			scan_pass_id INTEGER NOT NULL,
			decode_error TEXT,
			exif_error TEXT,
			exif_data TEXT,
			uuid TEXT,
			width INTEGER,
			height INTEGER,
			aspect_ratio TEXT,
			status TEXT DEFAULT 'active',
			classification TEXT,
			FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id)
		);
	`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`
		CREATE TABLE potential_matches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			target INTEGER NOT NULL,
			match INTEGER NOT NULL,
			scan_pass_id INTEGER NOT NULL,
			distance INTEGER NOT NULL,
			confidence INTEGER DEFAULT 0,
			status TEXT DEFAULT 'pending',
			match_details TEXT,
			selected_image_id INTEGER,
			moved_image_id INTEGER,
			decision_type TEXT,
			decision_made_at DATETIME,
			FOREIGN KEY (target) REFERENCES image_files(id),
			FOREIGN KEY (match) REFERENCES image_files(id),
			FOREIGN KEY (scan_pass_id) REFERENCES scan_passes(id)
		);
	`).Error
	if err != nil {
		return err
	}

	// Create the hash_distance_view that the comparison task expects
	err = db.Exec(`
		CREATE VIEW hash_distance_view AS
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
		INNER JOIN image_files if2 ON if1.id != if2.id AND if1.scan_pass_id = if2.scan_pass_id
		WHERE if1.image_hash != '0' AND if2.image_hash != '0'
		  AND if1.image_hash IS NOT NULL AND if2.image_hash IS NOT NULL
		ORDER BY abs_distance;
	`).Error
	if err != nil {
		return err
	}

	// Create the potential_match_details view
	err = db.Exec(`
		CREATE VIEW potential_match_details AS
		SELECT
			target.id as target_id,
			target.file_name as target_filename,
			target.file_path as target_filepath,
			target.file_size as target_filesize,
			target.extension as target_extension,
			target.scan_pass_id as target_scan_pass_id,
			target.exif_data as target_exif_data,
			target.image_hash as target_hash,
			target.hash_kind as target_hashkind,
			target.width as target_width,
			target.height as target_height,
			target.status as target_status,
			match.id as match_id,
			match.file_name as match_filename,
			match.file_path as match_filepath,
			match.file_size as match_filesize,
			match.extension as match_extension,
			match.scan_pass_id as match_scan_pass_id,
			match.exif_data as match_exif_data,
			match.image_hash as match_hash,
			match.hash_kind as match_hashkind,
			match.width as match_width,
			match.height as match_height,
			match.status as match_status,
			pm.confidence,
			pm.match_details,
			pm.selected_image_id,
			pm.moved_image_id,
			pm.decision_type,
			pm.decision_made_at
		FROM potential_matches pm
		JOIN image_files target ON target.id = pm.target
		JOIN image_files match ON match.id = pm.match
		WHERE target.status = 'active' AND match.status = 'active'
		ORDER BY pm.confidence DESC;
	`).Error
	if err != nil {
		return err
	}

	return nil
}

// setupTestDAOs provides test implementations of the DAO interfaces
func setupTestDAOs(injector *do.Injector) {
	// Use SQLite DAOs for testing with in-memory SQLite database
	do.Provide(injector, sqlitedao.NewImageFileDAO)
	do.Provide(injector, sqlitedao.NewScanPassDAO)
	do.Provide(injector, sqlitedao.NewPotentialMatchDetailsDAO)
	do.Provide(injector, sqlitedao.NewPotentialMatchDAO)
	do.Provide(injector, sqlitedao.NewFolderScanHistoryDAO)

	// Provide core services
	do.Provide(injector, core.NewChangeDetector)
}