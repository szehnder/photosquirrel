package image_classifier

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/image-classifier/providers"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

// ClassificationManager manages different classification providers
type ClassificationManager struct {
	provider ClassificationProvider
	db       *gorm.DB
	config   ClassificationConfig
}

// NewClassificationManager creates a new classification manager with the specified provider
func NewClassificationManager(injector *do.Injector) (*ClassificationManager, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	appConfig := do.MustInvoke[config.AppConfig](injector)

	// Load classification configuration
	classConfig, err := LoadClassificationConfig(appConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to load classification config: %w", err)
	}

	provider, err := CreateProvider(classConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	return &ClassificationManager{
		provider: provider,
		db:       db,
		config:   classConfig,
	}, nil
}

// NewClassificationManagerSimple creates a classification manager without database access
func NewClassificationManagerSimple() (*ClassificationManager, error) {
	// Load configuration from environment/defaults
	classConfig := ClassificationConfig{
		Provider:   getEnvOrDefault("CLASSIFICATION_PROVIDER", "ollama"),
		APIKey:     getEnvOrDefault("CLASSIFICATION_API_KEY", ""),
		BaseURL:    getEnvOrDefault("CLASSIFICATION_BASE_URL", ""),
		Model:      getEnvOrDefault("CLASSIFICATION_MODEL", ""),
		MaxRetries: getEnvOrDefaultInt("CLASSIFICATION_MAX_RETRIES", 3),
		Timeout:    getEnvOrDefaultInt("CLASSIFICATION_TIMEOUT", 30),
	}

	provider, err := CreateProvider(classConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	return &ClassificationManager{
		provider: provider,
		db:       nil,
		config:   classConfig,
	}, nil
}

// CreateProvider creates a classification provider based on configuration
func CreateProvider(config ClassificationConfig) (ClassificationProvider, error) {
	switch config.Provider {
	case "ollama":
		return providers.NewOllamaProvider(config)
	case "openai":
		return providers.NewOpenAIProvider(config)
	case "anthropic":
		return providers.NewAnthropicProvider(config)
	case "google":
		return providers.NewGoogleProvider(config)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", config.Provider)
	}
}

// ClassifyImage analyzes a single image and returns classification
func (cm *ClassificationManager) ClassifyImage(imagePath string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cm.config.Timeout)*time.Second)
	defer cancel()

	var lastErr error
	maxRetries := cm.config.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 1
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		result, err := cm.provider.ClassifyImage(ctx, imagePath)
		if err == nil {
			return result, nil
		}

		lastErr = err
		if attempt < maxRetries {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			time.Sleep(backoff)
		}
	}

	return "", fmt.Errorf("classification failed after %d attempts: %w", maxRetries, lastErr)
}

// ClassifyScanImages processes all images in a scan pass
func (cm *ClassificationManager) ClassifyScanImages(scanPassID uint) error {
	if cm.db == nil {
		return fmt.Errorf("database not available for batch classification")
	}

	var images []models.ImageFile
	if err := cm.db.Where("scan_pass_id = ?", scanPassID).Find(&images).Error; err != nil {
		return fmt.Errorf("failed to fetch images: %w", err)
	}

	for i, image := range images {
		classification, err := cm.ClassifyImage(image.FilePath)
		if err != nil {
			// Log error but continue with other images
			fmt.Printf("Failed to classify image %s: %v\n", image.FileName, err)
			continue
		}

		// Update the image with classification
		image.Classification = &classification
		if err := cm.db.Save(&image).Error; err != nil {
			fmt.Printf("Failed to save classification for image %s: %v\n", image.FileName, err)
		}

		fmt.Printf("Classified image %d/%d: %s -> %s\n", i+1, len(images), image.FileName, classification)

		// Small delay to avoid overwhelming the API
		time.Sleep(100 * time.Millisecond)
	}

	return nil
}

// GetProviderInfo returns information about the current provider
func (cm *ClassificationManager) GetProviderInfo() map[string]interface{} {
	return map[string]interface{}{
		"provider": cm.provider.Name(),
		"model":    cm.config.Model,
		"timeout":  cm.config.Timeout,
	}
}

// Health checks if the classification service is healthy
func (cm *ClassificationManager) Health() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return cm.provider.Health(ctx)
}

// Close cleans up resources
func (cm *ClassificationManager) Close() error {
	if cm.provider != nil {
		return cm.provider.Close()
	}
	return nil
}

// LoadClassificationConfig loads classification configuration from app config
func LoadClassificationConfig(appConfig config.AppConfig) (ClassificationConfig, error) {
	config := ClassificationConfig{
		Provider:   getEnvOrDefault("CLASSIFICATION_PROVIDER", "ollama"),
		APIKey:     getEnvOrDefault("CLASSIFICATION_API_KEY", ""),
		BaseURL:    getEnvOrDefault("CLASSIFICATION_BASE_URL", ""),
		Model:      getEnvOrDefault("CLASSIFICATION_MODEL", ""),
		MaxRetries: getEnvOrDefaultInt("CLASSIFICATION_MAX_RETRIES", 3),
		Timeout:    getEnvOrDefaultInt("CLASSIFICATION_TIMEOUT", 30),
		Extra:      make(map[string]string),
	}

	// Provider-specific defaults
	switch config.Provider {
	case "ollama":
		if config.BaseURL == "" {
			config.BaseURL = "http://localhost:11434"
		}
		if config.Model == "" {
			config.Model = "llava:7b"
		}
	case "openai":
		if config.Model == "" {
			config.Model = "gpt-4o"
		}
	case "anthropic":
		if config.Model == "" {
			config.Model = "claude-3-sonnet-20240229"
		}
	case "google":
		if config.Model == "" {
			config.Model = "gemini-pro-vision"
		}
	}

	return config, nil
}

// Helper functions
func getEnvOrDefault(key, defaultValue string) string {
	if value := getEnv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvOrDefaultInt(key string, defaultValue int) int {
	if value := getEnv(key); value != "" {
		if intValue := parseInt(value); intValue > 0 {
			return intValue
		}
	}
	return defaultValue
}

func getEnv(key string) string {
	return os.Getenv(key)
}

func parseInt(s string) int {
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	return 0
}