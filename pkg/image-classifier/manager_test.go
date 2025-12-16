package image_classifier

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
)

// MockProvider is a test implementation of ClassificationProvider
type MockProvider struct {
	name           string
	classifyResult string
	classifyError  error
	healthError    error
	closeError     error
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) ClassifyImage(ctx context.Context, imagePath string) (string, error) {
	if m.classifyError != nil {
		return "", m.classifyError
	}
	return m.classifyResult, nil
}

func (m *MockProvider) Health(ctx context.Context) error {
	return m.healthError
}

func (m *MockProvider) Close() error {
	return m.closeError
}

func TestGetEnv(t *testing.T) {
	key := "TEST_ENV_VAR"
	value := "test_value"

	os.Setenv(key, value)
	defer os.Unsetenv(key)

	result := getEnv(key)
	assert.Equal(t, value, result)
}

func TestGetEnv_NotSet(t *testing.T) {
	result := getEnv("NONEXISTENT_ENV_VAR")
	assert.Equal(t, "", result)
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"valid positive", "42", 42},
		{"valid zero", "0", 0},
		{"valid negative", "-10", -10},
		{"invalid", "not a number", 0},
		{"empty", "", 0},
		{"float", "3.14", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseInt(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvOrDefault(t *testing.T) {
	t.Run("uses env value when set", func(t *testing.T) {
		key := "TEST_KEY"
		value := "env_value"
		os.Setenv(key, value)
		defer os.Unsetenv(key)

		result := getEnvOrDefault(key, "default")
		assert.Equal(t, value, result)
	})

	t.Run("uses default when not set", func(t *testing.T) {
		result := getEnvOrDefault("UNSET_KEY", "default")
		assert.Equal(t, "default", result)
	})

	t.Run("uses default when empty", func(t *testing.T) {
		key := "EMPTY_KEY"
		os.Setenv(key, "")
		defer os.Unsetenv(key)

		result := getEnvOrDefault(key, "default")
		assert.Equal(t, "default", result)
	})
}

func TestGetEnvOrDefaultInt(t *testing.T) {
	t.Run("uses env value when valid int", func(t *testing.T) {
		key := "TEST_INT"
		os.Setenv(key, "42")
		defer os.Unsetenv(key)

		result := getEnvOrDefaultInt(key, 10)
		assert.Equal(t, 42, result)
	})

	t.Run("uses default when not set", func(t *testing.T) {
		result := getEnvOrDefaultInt("UNSET_INT", 10)
		assert.Equal(t, 10, result)
	})

	t.Run("uses default when invalid", func(t *testing.T) {
		key := "INVALID_INT"
		os.Setenv(key, "not_a_number")
		defer os.Unsetenv(key)

		result := getEnvOrDefaultInt(key, 10)
		assert.Equal(t, 10, result)
	})

	t.Run("uses default when zero", func(t *testing.T) {
		key := "ZERO_INT"
		os.Setenv(key, "0")
		defer os.Unsetenv(key)

		result := getEnvOrDefaultInt(key, 10)
		assert.Equal(t, 10, result)
	})

	t.Run("uses default when negative", func(t *testing.T) {
		key := "NEG_INT"
		os.Setenv(key, "-5")
		defer os.Unsetenv(key)

		result := getEnvOrDefaultInt(key, 10)
		assert.Equal(t, 10, result)
	})
}

func TestLoadClassificationConfig(t *testing.T) {
	// Clear all classification env vars
	envVars := []string{
		"CLASSIFICATION_PROVIDER",
		"CLASSIFICATION_API_KEY",
		"CLASSIFICATION_BASE_URL",
		"CLASSIFICATION_MODEL",
		"CLASSIFICATION_MAX_RETRIES",
		"CLASSIFICATION_TIMEOUT",
	}
	for _, env := range envVars {
		os.Unsetenv(env)
	}

	t.Run("ollama defaults", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "ollama")
		defer os.Unsetenv("CLASSIFICATION_PROVIDER")

		config, err := LoadClassificationConfig(dummyAppConfig())
		require.NoError(t, err)

		assert.Equal(t, "ollama", config.Provider)
		assert.Equal(t, "http://localhost:11434", config.BaseURL)
		assert.Equal(t, "llava:7b", config.Model)
		assert.Equal(t, 3, config.MaxRetries)
		assert.Equal(t, 30, config.Timeout)
	})

	t.Run("openai defaults", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "openai")
		defer os.Unsetenv("CLASSIFICATION_PROVIDER")

		config, err := LoadClassificationConfig(dummyAppConfig())
		require.NoError(t, err)

		assert.Equal(t, "openai", config.Provider)
		assert.Equal(t, "gpt-4o", config.Model)
	})

	t.Run("anthropic defaults", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "anthropic")
		defer os.Unsetenv("CLASSIFICATION_PROVIDER")

		config, err := LoadClassificationConfig(dummyAppConfig())
		require.NoError(t, err)

		assert.Equal(t, "anthropic", config.Provider)
		assert.Equal(t, "claude-3-sonnet-20240229", config.Model)
	})

	t.Run("google defaults", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "google")
		defer os.Unsetenv("CLASSIFICATION_PROVIDER")

		config, err := LoadClassificationConfig(dummyAppConfig())
		require.NoError(t, err)

		assert.Equal(t, "google", config.Provider)
		assert.Equal(t, "gemini-pro-vision", config.Model)
	})

	t.Run("custom configuration", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "openai")
		os.Setenv("CLASSIFICATION_API_KEY", "sk-test")
		os.Setenv("CLASSIFICATION_BASE_URL", "https://api.custom.com")
		os.Setenv("CLASSIFICATION_MODEL", "custom-model")
		os.Setenv("CLASSIFICATION_MAX_RETRIES", "5")
		os.Setenv("CLASSIFICATION_TIMEOUT", "60")
		defer func() {
			for _, env := range envVars {
				os.Unsetenv(env)
			}
		}()

		config, err := LoadClassificationConfig(dummyAppConfig())
		require.NoError(t, err)

		assert.Equal(t, "openai", config.Provider)
		assert.Equal(t, "sk-test", config.APIKey)
		assert.Equal(t, "https://api.custom.com", config.BaseURL)
		assert.Equal(t, "custom-model", config.Model)
		assert.Equal(t, 5, config.MaxRetries)
		assert.Equal(t, 60, config.Timeout)
	})
}

func TestNewClassificationManagerSimple(t *testing.T) {
	t.Run("creates manager with ollama defaults", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "ollama")
		defer os.Unsetenv("CLASSIFICATION_PROVIDER")

		mgr, err := NewClassificationManagerSimple()
		require.NoError(t, err)
		require.NotNil(t, mgr)

		assert.Equal(t, "ollama", mgr.config.Provider)
		assert.Nil(t, mgr.db)
	})

	t.Run("handles unsupported provider", func(t *testing.T) {
		os.Setenv("CLASSIFICATION_PROVIDER", "unsupported")
		defer os.Unsetenv("CLASSIFICATION_PROVIDER")

		mgr, err := NewClassificationManagerSimple()
		assert.Error(t, err)
		assert.Nil(t, mgr)
		assert.Contains(t, err.Error(), "unsupported provider")
	})
}

func TestCreateProvider(t *testing.T) {
	t.Run("creates ollama provider", func(t *testing.T) {
		config := ClassificationConfig{
			Provider: "ollama",
			BaseURL:  "http://localhost:11434",
			Model:    "llava:7b",
		}

		provider, err := CreateProvider(config)
		require.NoError(t, err)
		assert.Equal(t, "ollama", provider.Name())
	})

	t.Run("creates openai provider", func(t *testing.T) {
		config := ClassificationConfig{
			Provider: "openai",
			APIKey:   "sk-test",
			Model:    "gpt-4o",
		}

		provider, err := CreateProvider(config)
		require.NoError(t, err)
		assert.Equal(t, "openai", provider.Name())
	})

	t.Run("creates anthropic provider", func(t *testing.T) {
		config := ClassificationConfig{
			Provider: "anthropic",
			APIKey:   "sk-ant-test",
			Model:    "claude-3-sonnet-20240229",
		}

		provider, err := CreateProvider(config)
		require.NoError(t, err)
		assert.Equal(t, "anthropic", provider.Name())
	})

	t.Run("creates google provider", func(t *testing.T) {
		config := ClassificationConfig{
			Provider: "google",
			APIKey:   "test-key",
			Model:    "gemini-pro-vision",
		}

		provider, err := CreateProvider(config)
		require.NoError(t, err)
		assert.Equal(t, "google", provider.Name())
	})

	t.Run("fails with unsupported provider", func(t *testing.T) {
		config := ClassificationConfig{
			Provider: "unknown",
		}

		provider, err := CreateProvider(config)
		assert.Error(t, err)
		assert.Nil(t, provider)
		assert.Contains(t, err.Error(), "unsupported provider: unknown")
	})
}

func TestClassificationManager_ClassifyImage(t *testing.T) {
	t.Run("successful classification", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:           "mock",
			classifyResult: "photo",
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
			config: ClassificationConfig{
				Timeout:    30,
				MaxRetries: 1,
			},
		}

		result, err := mgr.ClassifyImage("/test/image.jpg")
		assert.NoError(t, err)
		assert.Equal(t, "photo", result)
	})

	t.Run("retries on failure", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:          "mock",
			classifyError: errors.New("temporary error"),
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
			config: ClassificationConfig{
				Timeout:    1,
				MaxRetries: 2,
			},
		}

		_, err := mgr.ClassifyImage("/test/image.jpg")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "classification failed after 2 attempts")
	})

	t.Run("defaults to 1 retry when MaxRetries is 0", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:           "mock",
			classifyResult: "screenshot",
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
			config: ClassificationConfig{
				Timeout:    30,
				MaxRetries: 0, // Should default to 1
			},
		}

		result, err := mgr.ClassifyImage("/test/image.jpg")
		assert.NoError(t, err)
		assert.Equal(t, "screenshot", result)
	})
}

func TestClassificationManager_GetProviderInfo(t *testing.T) {
	mockProvider := &MockProvider{
		name: "test-provider",
	}

	mgr := &ClassificationManager{
		provider: mockProvider,
		config: ClassificationConfig{
			Model:   "test-model",
			Timeout: 45,
		},
	}

	info := mgr.GetProviderInfo()
	assert.Equal(t, "test-provider", info["provider"])
	assert.Equal(t, "test-model", info["model"])
	assert.Equal(t, 45, info["timeout"])
}

func TestClassificationManager_Health(t *testing.T) {
	t.Run("healthy provider", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:        "mock",
			healthError: nil,
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
		}

		err := mgr.Health()
		assert.NoError(t, err)
	})

	t.Run("unhealthy provider", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:        "mock",
			healthError: errors.New("service unavailable"),
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
		}

		err := mgr.Health()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "service unavailable")
	})
}

func TestClassificationManager_Close(t *testing.T) {
	t.Run("closes provider successfully", func(t *testing.T) {
		mockProvider := &MockProvider{
			name: "mock",
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
		}

		err := mgr.Close()
		assert.NoError(t, err)
	})

	t.Run("handles close error", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:       "mock",
			closeError: errors.New("close failed"),
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
		}

		err := mgr.Close()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "close failed")
	})

	t.Run("handles nil provider", func(t *testing.T) {
		mgr := &ClassificationManager{
			provider: nil,
		}

		err := mgr.Close()
		assert.NoError(t, err)
	})
}

func TestClassificationManager_ClassifyScanImages(t *testing.T) {
	t.Run("returns error when db is nil", func(t *testing.T) {
		mockProvider := &MockProvider{
			name:           "mock",
			classifyResult: "photo",
		}

		mgr := &ClassificationManager{
			provider: mockProvider,
			db:       nil,
			config: ClassificationConfig{
				Timeout:    30,
				MaxRetries: 1,
			},
		}

		err := mgr.ClassifyScanImages(1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database not available")
	})

	// Note: Full database integration tests for ClassifyScanImages would require
	// a real database connection and are better suited for integration tests.
	// The core logic is already tested via ClassifyImage tests.
}

// Helper function to create a dummy AppConfig for testing
// Note: LoadClassificationConfig doesn't actually use the AppConfig parameter currently,
// it only reads from environment variables. But we still need to pass a valid struct.
func dummyAppConfig() config.AppConfig {
	return config.AppConfig{}
}
