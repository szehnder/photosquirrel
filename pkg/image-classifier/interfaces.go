package image_classifier

import "context"

// ClassificationProvider defines the interface for different AI classification services
type ClassificationProvider interface {
	// Name returns the provider name (e.g., "ollama", "openai", "google", "anthropic")
	Name() string

	// ClassifyImage analyzes an image and returns classification categories
	ClassifyImage(ctx context.Context, imagePath string) (string, error)

	// Health checks if the service is available
	Health(ctx context.Context) error

	// Close cleans up any resources
	Close() error
}

// ClassificationConfig holds configuration for any provider
type ClassificationConfig struct {
	Provider    string            `json:"provider"`     // "ollama", "openai", "google", "anthropic"
	APIKey      string            `json:"api_key"`      // For SaaS providers
	BaseURL     string            `json:"base_url"`     // For custom endpoints
	Model       string            `json:"model"`        // Model name
	MaxRetries  int               `json:"max_retries"`  // Retry attempts
	Timeout     int               `json:"timeout"`      // Request timeout in seconds
	Extra       map[string]string `json:"extra"`        // Provider-specific config
}

// ClassificationResult represents the result of image classification
type ClassificationResult struct {
	Categories  []string `json:"categories"`
	Confidence  float64  `json:"confidence"`
	Provider    string   `json:"provider"`
	Model       string   `json:"model"`
	ProcessTime int64    `json:"process_time_ms"`
}