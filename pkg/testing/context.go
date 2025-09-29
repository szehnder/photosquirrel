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
			BusyTimeout:  5000,
			ForeignKeys:  true,
			JournalMode:  "DELETE", // Use DELETE mode for in-memory databases
		},
		Queue: config.QueueConfig{
			Enabled:        false, // Disable queue for testing
			DefaultWorkers: 0,
		},
	}

	// Store the original DefaultInjector
	originalInjector := do.DefaultInjector

	// Create a new injector for this test context
	injector := do.New()
	do.DefaultInjector = injector

	// Provide database
	do.Provide(injector, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})

	// Provide configuration (both pointer and value types like in main setup)
	do.ProvideValue(injector, &testConfig)
	do.ProvideValue(injector, testConfig)

	// Provide services
	do.Provide(injector, core.NewScanPassService)
	do.Provide(injector, core.NewPotentialMatchService)
	do.Provide(injector, core.NewImageFileService)
	do.Provide(injector, core.NewSettingsService)
	do.Provide(injector, core.NewChangeDetector)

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

// runTestMigrations applies the full SQLite migrations for testing
func runTestMigrations(db *gorm.DB) error {
	// Use the full SQLite migrations to ensure complete schema including views and clustering tables
	return sqlitedao.RunSQLiteMigrations(db)
}

// setupTestDAOs provides test implementations of the DAO interfaces
func setupTestDAOs(injector *do.Injector) {
	// Use SQLite implementations for testing
	do.Provide(injector, sqlitedao.NewScanPassDAO)
	do.Provide(injector, sqlitedao.NewImageFileDAO)
	do.Provide(injector, sqlitedao.NewPotentialMatchDAO)
	do.Provide(injector, sqlitedao.NewPotentialMatchDetailsDAO)
	do.Provide(injector, sqlitedao.NewFolderScanHistoryDAO)
}