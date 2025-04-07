package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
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
	assert.Equal(t, 4, config.ConcurrentWorkers)
	assert.Equal(t, "6379", config.Redis.Port)
	assert.Equal(t, "localhost", config.Redis.Host)
	assert.Equal(t, 5, config.DistanceThreshold)
	assert.Equal(t, 100000, config.SizeThreshold)
}
