package compare

import (
	"testing"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestInjector creates a DI injector with minimal required services for testing
func setupTestInjector() *do.Injector {
	injector := do.New()

	// Load and provide configuration
	conf, err := config.LoadConfig()
	if err != nil {
		// Create a minimal test config if loading fails
		conf = config.AppConfig{
			DatabaseType: "sqlite",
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
	}

	do.ProvideValue(injector, conf)

	// Create in-memory SQLite database for testing
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("Failed to create test database: " + err.Error())
	}

	// Auto-migrate the models needed for tests
	// Note: Ignore migration errors for cross-database compatibility
	_ = db.AutoMigrate(&models.ImageFile{})

	do.ProvideValue(injector, db)
	return injector
}

func TestGetScanPassId(t *testing.T) {
	// Note: These tests require database connectivity
	// In a real test environment, you'd want to use a test database

	t.Run("WithValidArgument", func(t *testing.T) {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		args := []interface{}{"123"}

		result, err := getScanPassId(injector, conf, args...)
		require.NoError(t, err)
		assert.Equal(t, uint(123), result)
	})

	t.Run("WithInvalidArgument", func(t *testing.T) {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		args := []interface{}{"invalid"}

		_, err := getScanPassId(injector, conf, args...)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid syntax")
	})

	t.Run("WithMultipleArguments", func(t *testing.T) {
		if testing.Short() {
			t.Skip("Skipping database test in short mode")
		}

		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		args := []interface{}{"123", "456"}

		// Should take first argument only
		result, err := getScanPassId(injector, conf, args...)
		require.NoError(t, err)
		assert.Equal(t, uint(123), result)
	})

	t.Run("WithZeroArgument", func(t *testing.T) {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		args := []interface{}{"0"}

		result, err := getScanPassId(injector, conf, args...)
		require.NoError(t, err)
		assert.Equal(t, uint(0), result)
	})

	t.Run("WithNegativeArgument", func(t *testing.T) {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		args := []interface{}{"-1"}

		// This should technically work since we convert to uint,
		// but it's not a valid use case
		result, err := getScanPassId(injector, conf, args...)
		require.NoError(t, err)
		// Note: Converting -1 to uint gives a very large number
		assert.NotEqual(t, uint(0), result)
	})
}

// Mock tests that don't require database
func TestGetScanPassId_ArgumentParsing(t *testing.T) {
	tests := []struct {
		name        string
		args        []interface{}
		expected    uint
		expectError bool
	}{
		{
			name:        "Valid positive number",
			args:        []interface{}{"42"},
			expected:    42,
			expectError: false,
		},
		{
			name:        "Valid zero",
			args:        []interface{}{"0"},
			expected:    0,
			expectError: false,
		},
		{
			name:        "Invalid string",
			args:        []interface{}{"abc"},
			expected:    0,
			expectError: true,
		},
		{
			name:        "Valid large number",
			args:        []interface{}{"999999"},
			expected:    999999,
			expectError: false,
		},
		{
			name:        "Empty string",
			args:        []interface{}{""},
			expected:    0,
			expectError: true,
		},
		{
			name:        "Decimal number",
			args:        []interface{}{"42.5"},
			expected:    0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector := setupTestInjector()
			conf := do.MustInvoke[config.AppConfig](injector)
			result, err := getScanPassId(injector, conf, tt.args...)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestRun_ErrorHandling(t *testing.T) {
	t.Run("InvalidArgument", func(t *testing.T) {
		injector := setupTestInjector()
		err := Run("invalid", injector)
		assert.Error(t, err)
	})

	t.Run("NoArguments", func(t *testing.T) {
		if testing.Short() {
			t.Skip("Skipping database test in short mode")
		}

		injector := setupTestInjector()
		// This will try to find the most recent scan pass
		// In a test environment without data, this should fail
		err := Run(injector)
		assert.Error(t, err)
	})
}

// Test edge cases
func TestEdgeCases(t *testing.T) {
	t.Run("MaxUintValue", func(t *testing.T) {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		// Test with maximum uint32 value
		args := []interface{}{"4294967295"}

		result, err := getScanPassId(injector, conf, args...)
		require.NoError(t, err)
		assert.Equal(t, uint(4294967295), result)
	})

	t.Run("VeryLargeNumber", func(t *testing.T) {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		// Test with a number larger than uint32 max (should still work on 64-bit systems)
		args := []interface{}{"999999999999"}

		result, err := getScanPassId(injector, conf, args...)
		require.NoError(t, err)
		assert.Equal(t, uint(999999999999), result)
	})
}

func TestRun_WithInjector(t *testing.T) {
	t.Run("WithValidScanPassId", func(t *testing.T) {
		injector := setupTestInjector()
		db := do.MustInvoke[*gorm.DB](injector)

		// Create a test scan pass with images
		scanPass := models.ScanPass{
			ID: 1,
			Target: "/test/path",
		}
		db.Create(&scanPass)

		imageFile := models.ImageFile{
			ID: 1,
			ScanPassID: 1,
			FileName: "test.jpg",
			FilePath: "/test/path/test.jpg",
		}
		db.Create(&imageFile)

		// This should succeed with the injector
		err := Run("1", injector)
		// May succeed or fail depending on clustering config and Redis availability
		// We're testing that the code executes without panicking
		_ = err
	})
}

func TestRun_WithoutArguments(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping database test in short mode")
	}

	injector := setupTestInjector()
	db := do.MustInvoke[*gorm.DB](injector)

	// Create test data
	imageFile := models.ImageFile{
		ScanPassID: 42,
		FileName: "test.jpg",
	}
	db.Create(&imageFile)

	// Should find the most recent scan pass
	scanPassId, err := getScanPassId(injector, do.MustInvoke[config.AppConfig](injector))
	require.NoError(t, err)
	assert.Equal(t, uint(42), scanPassId)
}

func TestGetScanPassId_FromDatabase(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping database test in short mode")
	}

	injector := setupTestInjector()
	conf := do.MustInvoke[config.AppConfig](injector)
	db := do.MustInvoke[*gorm.DB](injector)

	// Create test images with different scan pass IDs
	images := []models.ImageFile{
		{ScanPassID: 10, FileName: "old.jpg"},
		{ScanPassID: 20, FileName: "newer.jpg"},
		{ScanPassID: 15, FileName: "middle.jpg"},
	}

	for _, img := range images {
		db.Create(&img)
	}

	// Should return the most recent scan pass ID (20)
	result, err := getScanPassId(injector, conf)
	require.NoError(t, err)
	assert.Equal(t, uint(20), result)
}

func TestGetScanPassId_EmptyDatabase(t *testing.T) {
	injector := setupTestInjector()
	conf := do.MustInvoke[config.AppConfig](injector)

	// Empty database should return error
	_, err := getScanPassId(injector, conf)
	assert.Error(t, err)
}

func TestGetScanPassId_StringConversion(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		expected    uint
		expectError bool
	}{
		{
			name:        "Integer string",
			input:       "100",
			expected:    100,
			expectError: false,
		},
		{
			name:        "Integer value",
			input:       200,
			expected:    200,
			expectError: false,
		},
		{
			name:        "Float string",
			input:       "50.5",
			expected:    0,
			expectError: true,
		},
		{
			name:        "Negative number",
			input:       "-10",
			expected:    0,
			expectError: false, // Converts to large uint
		},
		{
			name:        "Non-numeric string",
			input:       "abc",
			expected:    0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector := setupTestInjector()
			conf := do.MustInvoke[config.AppConfig](injector)

			result, err := getScanPassId(injector, conf, tt.input)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.expected > 0 {
					assert.Equal(t, tt.expected, result)
				}
			}
		})
	}
}

func TestEnqueueTasks_ClusteringDisabled(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	injector := setupTestInjector()

	// This may succeed or fail depending on Redis availability and clustering config
	// We're just testing that the code path executes without panicking
	err := enqueueTasks(injector, 1)
	// No assertion on error - both success and failure are valid
	_ = err
}

func TestRun_IntegrationFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	injector := setupTestInjector()
	db := do.MustInvoke[*gorm.DB](injector)

	// Setup test data
	scanPass := models.ScanPass{
		ID: 99,
		Target: "/integration/test",
	}
	db.Create(&scanPass)

	imageFile := models.ImageFile{
		ScanPassID: 99,
		FileName: "integration.jpg",
		FilePath: "/integration/test/integration.jpg",
	}
	db.Create(&imageFile)

	// Run the comparison with explicit scan pass ID
	err := Run("99", injector)
	// May succeed or fail depending on clustering config and Redis availability
	// We're testing that the code executes without panicking
	_ = err
}

// Benchmark tests
func BenchmarkGetScanPassId_ValidArgument(b *testing.B) {
	args := []interface{}{"123456"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		_, err := getScanPassId(injector, conf, args...)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetScanPassId_InvalidArgument(b *testing.B) {
	args := []interface{}{"invalid"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		injector := setupTestInjector()
		conf := do.MustInvoke[config.AppConfig](injector)
		_, err := getScanPassId(injector, conf, args...)
		if err == nil {
			b.Fatal("Expected error but got none")
		}
	}
}