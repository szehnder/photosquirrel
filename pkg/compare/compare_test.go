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