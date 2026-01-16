package models

import (
	"time"

	"gorm.io/datatypes"
)

// AppSettings stores application-wide configuration settings
type AppSettings struct {
	ID                    uint           `gorm:"primarykey" json:"id"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`

	// Classification Provider Configuration
	ClassificationProvider string `json:"classification_provider" gorm:"default:ollama"`
	ClassificationAPIKey   string `json:"-" gorm:"column:classification_api_key_encrypted"` // Encrypted, not exported to JSON
	ClassificationBaseURL  string `json:"classification_base_url"`
	ClassificationModel    string `json:"classification_model"`
	ClassificationMaxRetries int  `json:"classification_max_retries" gorm:"default:3"`
	ClassificationTimeout    int  `json:"classification_timeout" gorm:"default:30"`

	// Processing Configuration
	ConcurrentWorkers      int `json:"concurrent_workers" gorm:"default:4"`
	DistanceThreshold      int `json:"distance_threshold" gorm:"default:5"`
	SizeThreshold          int `json:"size_threshold" gorm:"default:100000"`
	HashAlgorithm          string `json:"hash_algorithm" gorm:"default:average"`

	// Logging Configuration
	LogLevel               string `json:"log_level" gorm:"default:info"`
	LogPath                string `json:"log_path" gorm:"default:logs"`

	// Export Configuration
	DefaultFlaggedExportPath string `json:"default_flagged_export_path" gorm:"default:./flagged_exports"`

	// Import/Baseline Configuration
	BaselineFolder string `json:"baseline_folder" gorm:"default:"`

	// Onboarding and Setup
	SetupCompleted bool `json:"setup_completed" gorm:"default:false"`

	// Additional configuration as JSON for extensibility
	ExtraConfig            datatypes.JSON `json:"extra_config"`
}

// ClassificationConfig represents the classification configuration
type ClassificationConfig struct {
	Provider   string `json:"provider"`
	APIKey     string `json:"api_key,omitempty"` // Will be masked in responses
	BaseURL    string `json:"base_url,omitempty"`
	Model      string `json:"model,omitempty"`
	MaxRetries int    `json:"max_retries"`
	Timeout    int    `json:"timeout"`
}

// GetClassificationConfig returns the classification configuration
func (s *AppSettings) GetClassificationConfig() ClassificationConfig {
	return ClassificationConfig{
		Provider:   s.ClassificationProvider,
		APIKey:     s.ClassificationAPIKey, // This will be decrypted when retrieved
		BaseURL:    s.ClassificationBaseURL,
		Model:      s.ClassificationModel,
		MaxRetries: s.ClassificationMaxRetries,
		Timeout:    s.ClassificationTimeout,
	}
}

// GetClassificationConfigMasked returns the classification configuration with masked API key
func (s *AppSettings) GetClassificationConfigMasked() ClassificationConfig {
	config := s.GetClassificationConfig()
	if config.APIKey != "" {
		config.APIKey = "••••••••" // Mask the API key for display
	}
	return config
}

// SetClassificationConfig updates the classification configuration
func (s *AppSettings) SetClassificationConfig(config ClassificationConfig) {
	s.ClassificationProvider = config.Provider
	s.ClassificationAPIKey = config.APIKey
	s.ClassificationBaseURL = config.BaseURL
	s.ClassificationModel = config.Model
	s.ClassificationMaxRetries = config.MaxRetries
	s.ClassificationTimeout = config.Timeout
}

// TableName specifies the table name for GORM
func (AppSettings) TableName() string {
	return "app_settings"
}