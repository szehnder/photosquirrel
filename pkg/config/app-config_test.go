package config

import (
	"os"
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	// Save original environment variables
	originalEnv := make(map[string]string)
	envVars := []string{
		"PSQL_HOST",
		"PSQL_PORT",
		"PSQL_USER",
		"PSQL_PASSWORD",
		"PSQL_DATABASE",
		"PSQL_OPTIONS",
		"REDIS_HOST",
		"REDIS_PORT",
		"REDIS_PASSWORD",
		"CONCURRENT_WORKERS",
		"DISTANCE_THRESHOLD",
		"SIZE_THRESHOLD",
	}

	for _, env := range envVars {
		if val, exists := os.LookupEnv(env); exists {
			originalEnv[env] = val
		}
	}

	// Clean up after test
	defer func() {
		for _, env := range envVars {
			os.Unsetenv(env)
			if val, exists := originalEnv[env]; exists {
				os.Setenv(env, val)
			}
		}
	}()

	// Set test environment variables
	os.Setenv("PSQL_HOST", "test-host")
	os.Setenv("PSQL_PORT", "5433")
	os.Setenv("PSQL_USER", "test-user")
	os.Setenv("PSQL_PASSWORD", "test-password")
	os.Setenv("PSQL_DATABASE", "test-db")
	os.Setenv("PSQL_OPTIONS", "test-options")
	os.Setenv("REDIS_HOST", "redis-host")
	os.Setenv("REDIS_PORT", "6380")
	os.Setenv("REDIS_PASSWORD", "redis-password")
	os.Setenv("CONCURRENT_WORKERS", "8")
	os.Setenv("DISTANCE_THRESHOLD", "10")
	os.Setenv("SIZE_THRESHOLD", "200000")

	// Load configuration
	config, err := LoadConfig()
	assert.NoError(t, err)

	// Verify configuration values
	assert.Equal(t, "test-host", config.PSQL.Host)
	assert.Equal(t, "5433", config.PSQL.Port)
	assert.Equal(t, "test-user", config.PSQL.User)
	assert.Equal(t, "test-password", config.PSQL.Password)
	assert.Equal(t, "test-db", config.PSQL.Database)
	assert.Equal(t, "test-options", config.PSQL.Options)
	assert.Equal(t, "redis-host", config.Redis.Host)
	assert.Equal(t, "6380", config.Redis.Port)
	assert.Equal(t, "redis-password", config.Redis.Password)
	assert.Equal(t, 8, config.ConcurrentWorkers)
	assert.Equal(t, 10, config.DistanceThreshold)
	assert.Equal(t, 200000, config.SizeThreshold)

	// Verify Goose DB string
	expectedDBString := "host=test-host port=5433 user=test-user dbname=test-db password=test-password test-options"
	assert.Equal(t, expectedDBString, config.Goose.DBString)
}

func TestLoadConfig_Defaults(t *testing.T) {
	// Save original environment variables
	originalEnv := make(map[string]string)
	envVars := []string{
		"PSQL_PORT",
		"PSQL_OPTIONS",
		"PSQL_DATABASE",
		"CONCURRENT_WORKERS",
		"REDIS_PORT",
		"REDIS_HOST",
		"DISTANCE_THRESHOLD",
		"SIZE_THRESHOLD",
		"DATABASE_TYPE",
		"HASH_ALGORITHM",
		"MONGODB_URI",
		"MONGODB_DATABASE",
		"SQLITE_DATABASE_PATH",
	}

	for _, env := range envVars {
		if val, exists := os.LookupEnv(env); exists {
			originalEnv[env] = val
		}
		os.Unsetenv(env)
	}

	// Clean up after test
	defer func() {
		for _, env := range envVars {
			os.Unsetenv(env)
			if val, exists := originalEnv[env]; exists {
				os.Setenv(env, val)
			}
		}
	}()

	// Load configuration with no environment variables set
	config, err := LoadConfig()
	assert.NoError(t, err)

	// Verify default values
	assert.Equal(t, "5432", config.PSQL.Port)
	assert.Equal(t, "sslmode=disable", config.PSQL.Options)
	assert.Equal(t, "imagehoarder", config.PSQL.Database)
	assert.Equal(t, 1, config.ConcurrentWorkers)
	assert.Equal(t, "6379", config.Redis.Port)
	assert.Equal(t, "localhost", config.Redis.Host)
	assert.Equal(t, 15, config.DistanceThreshold)
	assert.Equal(t, 1, config.SizeThreshold)
	assert.Equal(t, "sqlite", config.DatabaseType)
	assert.Equal(t, "average", config.HashAlgorithm)
	assert.Equal(t, "mongodb://localhost:27017", config.MongoDB.URI)
	assert.Equal(t, "imagehoarder", config.MongoDB.Database)
	assert.Equal(t, "./data/imagehoarder.db", config.SQLite.DatabasePath)
}

func TestLoadConfig_DatabaseTypes(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected string
	}{
		{"default", "", "sqlite"},
		{"sqlite", "sqlite", "sqlite"},
		{"mongodb", "mongodb", "mongodb"},
		{"postgres", "postgres", "postgres"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv("DATABASE_TYPE", tt.envValue)
				defer os.Unsetenv("DATABASE_TYPE")
			}

			config, err := LoadConfig()
			require.NoError(t, err)
			assert.Equal(t, tt.expected, config.DatabaseType)
		})
	}
}

func TestLoadConfig_SQLiteConfiguration(t *testing.T) {
	envVars := map[string]string{
		"SQLITE_DATABASE_PATH":  "/custom/path/db.sqlite",
		"SQLITE_WAL_MODE":       "false",
		"SQLITE_CACHE_SIZE":     "20000",
		"SQLITE_BUSY_TIMEOUT":   "10000",
		"SQLITE_FOREIGN_KEYS":   "false",
		"SQLITE_JOURNAL_MODE":   "DELETE",
	}

	// Set environment variables
	for k, v := range envVars {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envVars {
			os.Unsetenv(k)
		}
	}()

	config, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, "/custom/path/db.sqlite", config.SQLite.DatabasePath)
	assert.Equal(t, false, config.SQLite.WALMode)
	assert.Equal(t, 20000, config.SQLite.CacheSize)
	assert.Equal(t, 10000, config.SQLite.BusyTimeout)
	assert.Equal(t, false, config.SQLite.ForeignKeys)
	assert.Equal(t, "DELETE", config.SQLite.JournalMode)
}

func TestLoadConfig_SQLiteDefaults(t *testing.T) {
	// Clear any SQLite environment variables
	envVars := []string{
		"SQLITE_DATABASE_PATH",
		"SQLITE_WAL_MODE",
		"SQLITE_CACHE_SIZE",
		"SQLITE_BUSY_TIMEOUT",
		"SQLITE_FOREIGN_KEYS",
		"SQLITE_JOURNAL_MODE",
	}
	for _, env := range envVars {
		os.Unsetenv(env)
	}

	config, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, "./data/imagehoarder.db", config.SQLite.DatabasePath)
	assert.Equal(t, true, config.SQLite.WALMode)
	assert.Equal(t, 10000, config.SQLite.CacheSize)
	assert.Equal(t, 5000, config.SQLite.BusyTimeout)
	assert.Equal(t, true, config.SQLite.ForeignKeys)
	assert.Equal(t, "WAL", config.SQLite.JournalMode)
}

func TestLoadConfig_QueueConfiguration(t *testing.T) {
	envVars := map[string]string{
		"QUEUE_ENABLED":                      "false",
		"QUEUE_STORE_PATH":                   "/custom/queues.db",
		"QUEUE_DEFAULT_WORKERS":              "8",
		"QUEUE_MONITORING_ENABLED":           "false",
		"QUEUE_MONITORING_PORT":              "9090",
		"QUEUE_RETRY_BACKOFF_MS":             "2000",
		"QUEUE_MAX_RETRY_DELAY_SEC":          "1200",
		"QUEUE_CLEANUP_INTERVAL_HOURS":       "2",
		"QUEUE_TASK_RETENTION_HOURS":         "336",
		"QUEUE_COMPARISON_WORKERS":           "8",
		"QUEUE_CLASSIFICATION_WORKERS":       "4",
		"QUEUE_IMAGE_PROCESSING_WORKERS":     "12",
		"QUEUE_HASH_PROCESSING_WORKERS":      "8",
		"QUEUE_EXIF_PROCESSING_WORKERS":      "4",
	}

	for k, v := range envVars {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envVars {
			os.Unsetenv(k)
		}
	}()

	config, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, false, config.Queue.Enabled)
	assert.Equal(t, "/custom/queues.db", config.Queue.StorePath)
	assert.Equal(t, 8, config.Queue.DefaultWorkers)
	assert.Equal(t, false, config.Queue.MonitoringEnabled)
	assert.Equal(t, 9090, config.Queue.MonitoringPort)
	assert.Equal(t, 2000, config.Queue.RetryBackoffMs)
	assert.Equal(t, 1200*time.Second, config.Queue.MaxRetryDelay)
	assert.Equal(t, 2*time.Hour, config.Queue.CleanupInterval)
	assert.Equal(t, 336*time.Hour, config.Queue.TaskRetention)
	assert.Equal(t, 8, config.Queue.ComparisonWorkers)
	assert.Equal(t, 4, config.Queue.ClassificationWorkers)
	assert.Equal(t, 12, config.Queue.ImageProcessingWorkers)
	assert.Equal(t, 8, config.Queue.HashProcessingWorkers)
	assert.Equal(t, 4, config.Queue.ExifProcessingWorkers)
}

func TestLoadConfig_QueueDefaults(t *testing.T) {
	// Clear queue environment variables
	queueEnvVars := []string{
		"QUEUE_ENABLED",
		"QUEUE_STORE_PATH",
		"QUEUE_DEFAULT_WORKERS",
		"QUEUE_MONITORING_ENABLED",
		"QUEUE_MONITORING_PORT",
		"QUEUE_RETRY_BACKOFF_MS",
		"QUEUE_MAX_RETRY_DELAY_SEC",
		"QUEUE_CLEANUP_INTERVAL_HOURS",
		"QUEUE_TASK_RETENTION_HOURS",
		"QUEUE_COMPARISON_WORKERS",
		"QUEUE_CLASSIFICATION_WORKERS",
		"QUEUE_IMAGE_PROCESSING_WORKERS",
		"QUEUE_HASH_PROCESSING_WORKERS",
		"QUEUE_EXIF_PROCESSING_WORKERS",
	}
	for _, env := range queueEnvVars {
		os.Unsetenv(env)
	}

	config, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, true, config.Queue.Enabled)
	assert.Equal(t, "./data/queues.db", config.Queue.StorePath)
	assert.Equal(t, 4, config.Queue.DefaultWorkers)
	assert.Equal(t, true, config.Queue.MonitoringEnabled)
	assert.Equal(t, 8081, config.Queue.MonitoringPort)
	assert.Equal(t, 1000, config.Queue.RetryBackoffMs)
	assert.Equal(t, 600*time.Second, config.Queue.MaxRetryDelay)
	assert.Equal(t, 1*time.Hour, config.Queue.CleanupInterval)
	assert.Equal(t, 168*time.Hour, config.Queue.TaskRetention) // 7 days
	assert.Equal(t, 4, config.Queue.ComparisonWorkers)
	assert.Equal(t, 2, config.Queue.ClassificationWorkers)
	assert.Equal(t, 6, config.Queue.ImageProcessingWorkers)
	assert.Equal(t, 4, config.Queue.HashProcessingWorkers)
	assert.Equal(t, 2, config.Queue.ExifProcessingWorkers)
}

func TestLoadConfig_ClusteringConfiguration(t *testing.T) {
	envVars := map[string]string{
		"CLUSTERING_ENABLED":                "false",
		"CLUSTERING_SIMILARITY_THRESHOLD":   "0.95",
		"CLUSTERING_HASH_PREFIX_BITS":       "24",
		"CLUSTERING_NUM_HASH_FUNCTIONS":     "8",
		"CLUSTERING_MIN_CLUSTER_SIZE":       "5",
		"CLUSTERING_MAX_CLUSTER_SIZE":       "100",
		"CLUSTERING_BATCH_SIZE":             "200",
		"CLUSTERING_BACKGROUND_ENABLED":     "false",
		"CLUSTERING_NOTIFICATION_THRESHOLD": "0.95",
		"CLUSTERING_PROCESSING_MODE":        "thorough",
	}

	for k, v := range envVars {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envVars {
			os.Unsetenv(k)
		}
	}()

	config, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, false, config.Clustering.Enabled)
	assert.Equal(t, 0.95, config.Clustering.SimilarityThreshold)
	assert.Equal(t, 24, config.Clustering.HashPrefixBits)
	assert.Equal(t, 8, config.Clustering.NumHashFunctions)
	assert.Equal(t, 5, config.Clustering.MinClusterSize)
	assert.Equal(t, 100, config.Clustering.MaxClusterSize)
	assert.Equal(t, 200, config.Clustering.BatchSize)
	assert.Equal(t, false, config.Clustering.BackgroundEnabled)
	assert.Equal(t, 0.95, config.Clustering.NotificationThreshold)
	assert.Equal(t, "thorough", config.Clustering.ProcessingMode)
}

func TestLoadConfig_ClusteringDefaults(t *testing.T) {
	// Clear clustering environment variables
	clusteringEnvVars := []string{
		"CLUSTERING_ENABLED",
		"CLUSTERING_SIMILARITY_THRESHOLD",
		"CLUSTERING_HASH_PREFIX_BITS",
		"CLUSTERING_NUM_HASH_FUNCTIONS",
		"CLUSTERING_MIN_CLUSTER_SIZE",
		"CLUSTERING_MAX_CLUSTER_SIZE",
		"CLUSTERING_BATCH_SIZE",
		"CLUSTERING_BACKGROUND_ENABLED",
		"CLUSTERING_NOTIFICATION_THRESHOLD",
		"CLUSTERING_PROCESSING_MODE",
	}
	for _, env := range clusteringEnvVars {
		os.Unsetenv(env)
	}

	config, err := LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, true, config.Clustering.Enabled)
	assert.Equal(t, 0.85, config.Clustering.SimilarityThreshold)
	assert.Equal(t, 16, config.Clustering.HashPrefixBits)
	assert.Equal(t, 5, config.Clustering.NumHashFunctions)
	assert.Equal(t, 2, config.Clustering.MinClusterSize)
	assert.Equal(t, 50, config.Clustering.MaxClusterSize)
	assert.Equal(t, 100, config.Clustering.BatchSize)
	assert.Equal(t, true, config.Clustering.BackgroundEnabled)
	assert.Equal(t, 0.9, config.Clustering.NotificationThreshold)
	assert.Equal(t, "balanced", config.Clustering.ProcessingMode)
}

func TestGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		envValue     string
		defaultValue string
		expected     string
	}{
		{"uses env value", "TEST_KEY", "env_value", "default", "env_value"},
		{"uses default when not set", "UNSET_KEY", "", "default", "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvOrDefault(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvOrDefaultInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		envValue     string
		defaultValue int
		expected     int
	}{
		{"valid int", "TEST_INT", "42", 10, 42},
		{"invalid int uses default", "TEST_INT", "not_an_int", 10, 10},
		{"empty uses default", "TEST_INT", "", 10, 10},
		{"unset uses default", "UNSET_INT", "", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvOrDefaultInt(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvOrDefaultBool(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		envValue     string
		defaultValue bool
		expected     bool
	}{
		{"true", "TEST_BOOL", "true", false, true},
		{"false", "TEST_BOOL", "false", true, false},
		{"1", "TEST_BOOL", "1", false, true},
		{"0", "TEST_BOOL", "0", true, false},
		{"invalid uses default", "TEST_BOOL", "not_a_bool", true, true},
		{"empty uses default", "TEST_BOOL", "", false, false},
		{"unset uses default", "UNSET_BOOL", "", true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvOrDefaultBool(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvOrDefaultFloat(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		envValue     string
		defaultValue float64
		expected     float64
	}{
		{"valid float", "TEST_FLOAT", "3.14", 1.0, 3.14},
		{"valid int as float", "TEST_FLOAT", "42", 1.0, 42.0},
		{"invalid uses default", "TEST_FLOAT", "not_a_float", 2.5, 2.5},
		{"empty uses default", "TEST_FLOAT", "", 1.5, 1.5},
		{"unset uses default", "UNSET_FLOAT", "", 3.0, 3.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnvOrDefaultFloat(tt.key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAppConfig_PSQLConnectionString(t *testing.T) {
	config := AppConfig{
		PSQL: struct {
			Host     string
			User     string
			Port     string
			Password string
			Database string
			Options  string
		}{
			Host:     "localhost",
			Port:     "5432",
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
			Options:  "sslmode=require",
		},
	}

	expected := "host=localhost port=5432 user=testuser dbname=testdb password=testpass sslmode=require"
	assert.Equal(t, expected, config.PSQLConnectionString())
}

func TestAppConfig_RedisAddr(t *testing.T) {
	config := AppConfig{
		Redis: struct {
			Password string
			Host     string
			Port     string
		}{
			Host: "redis.example.com",
			Port: "6380",
		},
	}

	expected := "redis.example.com:6380"
	assert.Equal(t, expected, config.RedisAddr())
}

func TestAppConfig_GetDatabaseConfig(t *testing.T) {
	config := AppConfig{
		PSQL: struct {
			Host     string
			User     string
			Port     string
			Password string
			Database string
			Options  string
		}{
			Host:     "db.example.com",
			Port:     "5433",
			User:     "appuser",
			Password: "secret",
			Database: "appdb",
			Options:  "sslmode=verify-full",
		},
	}

	dbConfig := config.GetDatabaseConfig()
	assert.Equal(t, "db.example.com", dbConfig.Host)
	assert.Equal(t, 5433, dbConfig.Port)
	assert.Equal(t, "appuser", dbConfig.User)
	assert.Equal(t, "secret", dbConfig.Password)
	assert.Equal(t, "appdb", dbConfig.Database)
	assert.Equal(t, "sslmode=verify-full", dbConfig.SSLMode)
}

func TestAppConfig_GetConnectionConfig(t *testing.T) {
	config := AppConfig{}
	connConfig := config.GetConnectionConfig()

	assert.Equal(t, 10, connConfig.MaxIdleConns)
	assert.Equal(t, 100, connConfig.MaxOpenConns)
	assert.Equal(t, time.Hour, connConfig.ConnMaxLifetime)
	assert.Equal(t, 10*time.Minute, connConfig.ConnMaxIdleTime)
	assert.Equal(t, 30*time.Second, connConfig.QueryTimeout)
	assert.Equal(t, 30*time.Second, connConfig.HealthCheckInterval)
	assert.Equal(t, true, connConfig.PreparedStatements)
	assert.Equal(t, 3, connConfig.LogLevel)
}

func TestAppConfig_GetRedisConfig(t *testing.T) {
	config := AppConfig{
		Redis: struct {
			Password string
			Host     string
			Port     string
		}{
			Host:     "redis.local",
			Port:     "6380",
			Password: "redispass",
		},
	}

	redisConfig := config.GetRedisConfig()
	assert.Equal(t, "redis.local", redisConfig.Host)
	assert.Equal(t, 6380, redisConfig.Port)
	assert.Equal(t, "redispass", redisConfig.Password)
	assert.Equal(t, 0, redisConfig.Database)
}

func TestAppConfig_GetDatabaseConfig_InvalidPort(t *testing.T) {
	config := AppConfig{
		PSQL: struct {
			Host     string
			User     string
			Port     string
			Password string
			Database string
			Options  string
		}{
			Host: "localhost",
			Port: "not_a_number",
		},
	}

	dbConfig := config.GetDatabaseConfig()
	// When port parsing fails, it defaults to 0
	assert.Equal(t, 0, dbConfig.Port)
}

func TestAppConfig_GetRedisConfig_InvalidPort(t *testing.T) {
	config := AppConfig{
		Redis: struct {
			Password string
			Host     string
			Port     string
		}{
			Host: "localhost",
			Port: "invalid",
		},
	}

	redisConfig := config.GetRedisConfig()
	// When port parsing fails, it defaults to 0
	assert.Equal(t, 0, redisConfig.Port)
}

func TestSetDefaultInjector(t *testing.T) {
	// Save the original injector and restore it after the test
	originalInjector := do.DefaultInjector
	defer func() {
		do.DefaultInjector = originalInjector
	}()

	// Test that we can set a new injector without panicking
	newInjector := do.New()
	assert.NotPanics(t, func() {
		SetDefaultInjector(newInjector)
	})

	// Verify it was actually set
	assert.Equal(t, newInjector, do.DefaultInjector)
}

func TestSetupDependencies_SQLite(t *testing.T) {
	// Create a fresh injector for this test to avoid conflicts
	originalInjector := do.DefaultInjector
	do.DefaultInjector = do.New()
	defer func() {
		do.DefaultInjector = originalInjector
	}()

	// Set SQLite as database type
	os.Setenv("DATABASE_TYPE", "sqlite")
	defer os.Unsetenv("DATABASE_TYPE")

	injector, err := SetupDependencies(false)
	require.NoError(t, err)
	require.NotNil(t, injector)

	// Verify config was injected
	config := do.MustInvoke[AppConfig](injector)
	assert.Equal(t, "sqlite", config.DatabaseType)
}

func TestSetupDependencies_MongoDB(t *testing.T) {
	// Create a fresh injector for this test to avoid conflicts
	originalInjector := do.DefaultInjector
	do.DefaultInjector = do.New()
	defer func() {
		do.DefaultInjector = originalInjector
	}()

	// Set MongoDB as database type
	os.Setenv("DATABASE_TYPE", "mongodb")
	defer os.Unsetenv("DATABASE_TYPE")

	injector, err := SetupDependencies(false)
	require.NoError(t, err)
	require.NotNil(t, injector)

	// Verify config was injected
	config := do.MustInvoke[AppConfig](injector)
	assert.Equal(t, "mongodb", config.DatabaseType)
}

func TestSetupDependencies_Default(t *testing.T) {
	// Create a fresh injector for this test to avoid conflicts
	originalInjector := do.DefaultInjector
	do.DefaultInjector = do.New()
	defer func() {
		do.DefaultInjector = originalInjector
	}()

	// Don't set DATABASE_TYPE, should default to sqlite
	os.Unsetenv("DATABASE_TYPE")

	injector, err := SetupDependencies(false)
	require.NoError(t, err)
	require.NotNil(t, injector)

	// Should default to sqlite
	config := do.MustInvoke[AppConfig](injector)
	assert.Equal(t, "sqlite", config.DatabaseType)
}

func TestSetupDependencies_Postgres(t *testing.T) {
	// Create a fresh injector for this test to avoid conflicts
	originalInjector := do.DefaultInjector
	do.DefaultInjector = do.New()
	defer func() {
		do.DefaultInjector = originalInjector
	}()

	// Set Postgres as database type (should fall back to default setup)
	os.Setenv("DATABASE_TYPE", "postgres")
	defer os.Unsetenv("DATABASE_TYPE")

	injector, err := SetupDependencies(false)
	require.NoError(t, err)
	require.NotNil(t, injector)

	// Verify config was injected
	config := do.MustInvoke[AppConfig](injector)
	assert.Equal(t, "postgres", config.DatabaseType)
}
