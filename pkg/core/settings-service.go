package core

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/image-classifier/providers"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

// SettingsService manages application settings with encryption for sensitive data
type SettingsService struct {
	db         *gorm.DB
	encryptKey []byte
}

// NewSettingsService creates a new settings service
func NewSettingsService(injector *do.Injector) (*SettingsService, error) {
	db := do.MustInvoke[*gorm.DB](injector)

	// Generate or load encryption key
	encryptKey, err := getOrCreateEncryptionKey()
	if err != nil {
		return nil, fmt.Errorf("failed to setup encryption key: %w", err)
	}

	return &SettingsService{
		db:         db,
		encryptKey: encryptKey,
	}, nil
}

// GetSettings retrieves the current application settings
func (s *SettingsService) GetSettings() (*models.AppSettings, error) {
	var settings models.AppSettings

	// Try to find existing settings
	result := s.db.First(&settings)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// Create default settings if none exist
			return s.createDefaultSettings()
		}
		return nil, fmt.Errorf("failed to retrieve settings: %w", result.Error)
	}

	// Decrypt sensitive fields
	if err := s.decryptSensitiveFields(&settings); err != nil {
		return nil, fmt.Errorf("failed to decrypt settings: %w", err)
	}

	return &settings, nil
}

// SaveSettings saves the application settings with encryption for sensitive data
func (s *SettingsService) SaveSettings(settings *models.AppSettings) error {
	// Create a copy to avoid modifying the original
	settingsCopy := *settings

	// Encrypt sensitive fields
	if err := s.encryptSensitiveFields(&settingsCopy); err != nil {
		return fmt.Errorf("failed to encrypt settings: %w", err)
	}

	// Save to database
	result := s.db.Save(&settingsCopy)
	if result.Error != nil {
		return fmt.Errorf("failed to save settings: %w", result.Error)
	}

	return nil
}

// UpdateClassificationConfig updates only the classification configuration
func (s *SettingsService) UpdateClassificationConfig(config models.ClassificationConfig) error {
	settings, err := s.GetSettings()
	if err != nil {
		return err
	}

	settings.SetClassificationConfig(config)
	return s.SaveSettings(settings)
}

// GetClassificationConfig returns the current classification configuration
func (s *SettingsService) GetClassificationConfig() (models.ClassificationConfig, error) {
	settings, err := s.GetSettings()
	if err != nil {
		return models.ClassificationConfig{}, err
	}

	return settings.GetClassificationConfig(), nil
}

// GetClassificationConfigMasked returns the classification configuration with masked sensitive data
func (s *SettingsService) GetClassificationConfigMasked() (models.ClassificationConfig, error) {
	settings, err := s.GetSettings()
	if err != nil {
		return models.ClassificationConfig{}, err
	}

	return settings.GetClassificationConfigMasked(), nil
}

// TestConnection tests the connection to the configured classification provider
func (s *SettingsService) TestClassificationConnection() error {
	config, err := s.GetClassificationConfig()
	if err != nil {
		return err
	}

	// First validate that required fields are present
	if config.Provider == "" {
		return errors.New("no classification provider configured")
	}

	switch config.Provider {
	case "openai", "anthropic", "google":
		if config.APIKey == "" {
			return fmt.Errorf("API key required for provider %s", config.Provider)
		}
	case "ollama":
		if config.BaseURL == "" {
			return errors.New("base URL required for Ollama provider")
		}
	default:
		return fmt.Errorf("unsupported provider: %s", config.Provider)
	}

	// Convert to interfaces.ClassificationConfig for provider creation
	interfaceConfig := interfaces.ClassificationConfig{
		Provider:   config.Provider,
		APIKey:     config.APIKey,
		BaseURL:    config.BaseURL,
		Model:      config.Model,
		MaxRetries: config.MaxRetries,
		Timeout:    config.Timeout,
	}

	// Create provider directly to avoid import cycles
	var provider interfaces.ClassificationProvider
	switch config.Provider {
	case "ollama":
		provider, err = providers.NewOllamaProvider(interfaceConfig)
	case "openai":
		provider, err = providers.NewOpenAIProvider(interfaceConfig)
	case "anthropic":
		provider, err = providers.NewAnthropicProvider(interfaceConfig)
	case "google":
		provider, err = providers.NewGoogleProvider(interfaceConfig)
	default:
		return fmt.Errorf("unsupported provider: %s", config.Provider)
	}

	if err != nil {
		return fmt.Errorf("failed to create provider: %w", err)
	}
	defer provider.Close()

	// Test with a short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := provider.Health(ctx); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	return nil
}

// createDefaultSettings creates default application settings
func (s *SettingsService) createDefaultSettings() (*models.AppSettings, error) {
	settings := &models.AppSettings{
		ClassificationProvider:   "ollama",
		ClassificationBaseURL:    "http://localhost:11434",
		ClassificationModel:      "llava:7b",
		ClassificationMaxRetries: 3,
		ClassificationTimeout:    30,
		ConcurrentWorkers:        4,
		DistanceThreshold:        5,
		SizeThreshold:           100000,
		HashAlgorithm:           "average",
	}

	if err := s.SaveSettings(settings); err != nil {
		return nil, err
	}

	return settings, nil
}

// encryptSensitiveFields encrypts sensitive data in settings
func (s *SettingsService) encryptSensitiveFields(settings *models.AppSettings) error {
	if settings.ClassificationAPIKey != "" {
		encrypted, err := s.encrypt(settings.ClassificationAPIKey)
		if err != nil {
			return err
		}
		settings.ClassificationAPIKey = encrypted
	}
	return nil
}

// decryptSensitiveFields decrypts sensitive data in settings
func (s *SettingsService) decryptSensitiveFields(settings *models.AppSettings) error {
	if settings.ClassificationAPIKey != "" {
		decrypted, err := s.decrypt(settings.ClassificationAPIKey)
		if err != nil {
			return err
		}
		settings.ClassificationAPIKey = decrypted
	}
	return nil
}

// encrypt encrypts a string using AES-GCM
func (s *SettingsService) encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	block, err := aes.NewCipher(s.encryptKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt decrypts a string using AES-GCM
func (s *SettingsService) decrypt(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(s.encryptKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext_bytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext_bytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// getOrCreateEncryptionKey gets or creates an encryption key for the application
func getOrCreateEncryptionKey() ([]byte, error) {
	// Try to get key from environment first
	if keyStr := os.Getenv("SZ_ENCRYPTION_KEY"); keyStr != "" {
		// Hash the provided key to ensure it's the right length
		hash := sha256.Sum256([]byte(keyStr))
		return hash[:], nil
	}

	// If no key in environment, derive from machine-specific data
	// In production, you might want to use a more sophisticated key management system
	machineID, err := getMachineID()
	if err != nil {
		return nil, err
	}

	// Create a deterministic key based on machine ID
	hash := sha256.Sum256([]byte("imagehoarder-" + machineID))
	return hash[:], nil
}

// getMachineID returns a machine-specific identifier
func getMachineID() (string, error) {
	// Try to read machine ID from various sources
	sources := []string{
		"/etc/machine-id",
		"/var/lib/dbus/machine-id",
	}

	for _, source := range sources {
		if data, err := os.ReadFile(source); err == nil {
			return string(data), nil
		}
	}

	// Fallback to hostname
	hostname, err := os.Hostname()
	if err != nil {
		return "default-machine", nil
	}

	return hostname, nil
}

// Close cleans up the settings service (placeholder for future cleanup needs)
func (s *SettingsService) Close() error {
	// Currently no cleanup needed, but this provides interface consistency
	return nil
}