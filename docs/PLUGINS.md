# Plugin Development Guide

Photo Squirrel features an extensible plugin architecture that allows developers to add custom functionality for image classification, processing, hashing, and more. This guide covers how to create, register, and deploy plugins.

## Plugin Architecture Overview

The plugin system is built around well-defined interfaces that allow for loose coupling and easy extensibility. Plugins are discovered and loaded dynamically at runtime.

```mermaid
graph TB
    subgraph "Plugin System"
        PM[Plugin Manager]
        PR[Plugin Registry]
        PL[Plugin Loader]
        PC[Plugin Config]
    end

    subgraph "Plugin Types"
        CP[Classification Plugins]
        HP[Hash Plugins]
        PP[Processing Plugins]
        SP[Storage Plugins]
        AP[Analytics Plugins]
    end

    subgraph "Core Interfaces"
        CI[ClassificationProvider]
        HI[HashProvider]
        PI[ProcessingProvider]
        SI[StorageProvider]
        AI[AnalyticsProvider]
    end

    PM --> PR
    PM --> PL
    PM --> PC

    PR --> CP
    PR --> HP
    PR --> PP
    PR --> SP
    PR --> AP

    CP --> CI
    HP --> HI
    PP --> PI
    SP --> SI
    AP --> AI
```

## Core Plugin Interfaces

### Classification Provider

The most common plugin type for adding AI-powered image classification:

```go
package plugins

import (
    "context"
    "time"
)

// ClassificationProvider defines the interface for image classification plugins
type ClassificationProvider interface {
    // Plugin metadata
    Name() string
    Version() string
    Description() string

    // Configuration
    Configure(config ProviderConfig) error
    ValidateConfig(config ProviderConfig) error

    // Core functionality
    Classify(ctx context.Context, image Image) (Classification, error)
    ClassifyBatch(ctx context.Context, images []Image) ([]Classification, error)

    // Capabilities
    SupportsImage(image Image) bool
    SupportedFormats() []string
    MaxImageSize() int64

    // Health and lifecycle
    HealthCheck(ctx context.Context) error
    Initialize(ctx context.Context) error
    Shutdown(ctx context.Context) error
}

// Classification result
type Classification struct {
    Category    string            `json:"category"`
    Confidence  float64           `json:"confidence"`
    Tags        []string          `json:"tags"`
    Metadata    map[string]any    `json:"metadata"`
    ProcessedAt time.Time         `json:"processed_at"`
    Provider    string            `json:"provider"`
}

// Provider configuration
type ProviderConfig struct {
    APIKey      string            `json:"api_key,omitempty"`
    BaseURL     string            `json:"base_url,omitempty"`
    Model       string            `json:"model,omitempty"`
    Timeout     time.Duration     `json:"timeout"`
    MaxRetries  int               `json:"max_retries"`
    BatchSize   int               `json:"batch_size"`
    Metadata    map[string]any    `json:"metadata,omitempty"`
}
```

### Hash Provider

For custom perceptual hashing algorithms:

```go
// HashProvider defines the interface for image hashing plugins
type HashProvider interface {
    // Plugin metadata
    Name() string
    Algorithm() string
    Version() string

    // Core functionality
    ComputeHash(image Image) (string, error)
    CompareHashes(hash1, hash2 string) (float64, error)

    // Configuration
    Configure(config HashConfig) error

    // Capabilities
    HashSize() int
    SupportsParallel() bool
}

type HashConfig struct {
    Size       int               `json:"size"`
    Quality    string            `json:"quality"`
    Options    map[string]any    `json:"options"`
}
```

### Processing Provider

For custom image processing workflows:

```go
// ProcessingProvider defines the interface for image processing plugins
type ProcessingProvider interface {
    // Plugin metadata
    Name() string
    ProcessingType() string
    Version() string

    // Core functionality
    ProcessImage(ctx context.Context, image Image) (ProcessingResult, error)
    ProcessBatch(ctx context.Context, images []Image) ([]ProcessingResult, error)

    // Configuration
    Configure(config ProcessingConfig) error

    // Pipeline integration
    RequiredInputs() []string
    ProvidedOutputs() []string
    Priority() int
}

type ProcessingResult struct {
    Success     bool              `json:"success"`
    Data        map[string]any    `json:"data"`
    Metadata    map[string]any    `json:"metadata"`
    Error       string            `json:"error,omitempty"`
    Duration    time.Duration     `json:"duration"`
}
```

## Creating a Custom Classification Plugin

Let's create a custom classification plugin that integrates with a hypothetical "SuperAI" service:

### Step 1: Implement the Interface

```go
package plugins

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type SuperAIProvider struct {
    config    ProviderConfig
    client    *http.Client
    apiKey    string
    baseURL   string
    model     string
}

// Plugin metadata
func (p *SuperAIProvider) Name() string { return "superai" }
func (p *SuperAIProvider) Version() string { return "1.0.0" }
func (p *SuperAIProvider) Description() string {
    return "SuperAI classification provider with advanced scene detection"
}

// Configuration
func (p *SuperAIProvider) Configure(config ProviderConfig) error {
    p.config = config
    p.apiKey = config.APIKey
    p.baseURL = config.BaseURL
    p.model = config.Model

    if p.baseURL == "" {
        p.baseURL = "https://api.superai.com/v1"
    }
    if p.model == "" {
        p.model = "vision-pro"
    }

    p.client = &http.Client{
        Timeout: config.Timeout,
    }

    return p.ValidateConfig(config)
}

func (p *SuperAIProvider) ValidateConfig(config ProviderConfig) error {
    if config.APIKey == "" {
        return fmt.Errorf("API key is required for SuperAI provider")
    }
    if config.Timeout <= 0 {
        return fmt.Errorf("timeout must be positive")
    }
    return nil
}

// Core functionality
func (p *SuperAIProvider) Classify(ctx context.Context, image Image) (Classification, error) {
    // Prepare the request
    requestBody := map[string]any{
        "model": p.model,
        "image": map[string]any{
            "data": image.Base64Data,
            "format": image.Format,
        },
        "options": map[string]any{
            "include_tags": true,
            "confidence_threshold": 0.1,
        },
    }

    jsonBody, err := json.Marshal(requestBody)
    if err != nil {
        return Classification{}, fmt.Errorf("failed to marshal request: %w", err)
    }

    // Make API request
    req, err := http.NewRequestWithContext(ctx, "POST",
        p.baseURL+"/classify", bytes.NewReader(jsonBody))
    if err != nil {
        return Classification{}, fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("Authorization", "Bearer "+p.apiKey)
    req.Header.Set("Content-Type", "application/json")

    resp, err := p.client.Do(req)
    if err != nil {
        return Classification{}, fmt.Errorf("API request failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return Classification{}, fmt.Errorf("API returned status %d", resp.StatusCode)
    }

    // Parse response
    var response struct {
        Category   string   `json:"category"`
        Confidence float64  `json:"confidence"`
        Tags       []string `json:"tags"`
        Metadata   map[string]any `json:"metadata"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
        return Classification{}, fmt.Errorf("failed to decode response: %w", err)
    }

    return Classification{
        Category:    response.Category,
        Confidence:  response.Confidence,
        Tags:        response.Tags,
        Metadata:    response.Metadata,
        ProcessedAt: time.Now(),
        Provider:    p.Name(),
    }, nil
}

// Batch processing
func (p *SuperAIProvider) ClassifyBatch(ctx context.Context, images []Image) ([]Classification, error) {
    results := make([]Classification, len(images))

    // Process in smaller batches to respect API limits
    batchSize := p.config.BatchSize
    if batchSize <= 0 {
        batchSize = 5 // Default batch size
    }

    for i := 0; i < len(images); i += batchSize {
        end := i + batchSize
        if end > len(images) {
            end = len(images)
        }

        batch := images[i:end]
        for j, image := range batch {
            result, err := p.Classify(ctx, image)
            if err != nil {
                // Log error but continue with batch
                results[i+j] = Classification{
                    Category:    "error",
                    Confidence:  0.0,
                    Metadata:    map[string]any{"error": err.Error()},
                    ProcessedAt: time.Now(),
                    Provider:    p.Name(),
                }
            } else {
                results[i+j] = result
            }
        }

        // Respect rate limits
        if end < len(images) {
            time.Sleep(100 * time.Millisecond)
        }
    }

    return results, nil
}

// Capabilities
func (p *SuperAIProvider) SupportsImage(image Image) bool {
    supportedFormats := p.SupportedFormats()
    for _, format := range supportedFormats {
        if image.Format == format {
            return true
        }
    }
    return false
}

func (p *SuperAIProvider) SupportedFormats() []string {
    return []string{"jpeg", "jpg", "png", "webp", "bmp"}
}

func (p *SuperAIProvider) MaxImageSize() int64 {
    return 10 * 1024 * 1024 // 10MB
}

// Health and lifecycle
func (p *SuperAIProvider) HealthCheck(ctx context.Context) error {
    req, err := http.NewRequestWithContext(ctx, "GET", p.baseURL+"/health", nil)
    if err != nil {
        return err
    }

    req.Header.Set("Authorization", "Bearer "+p.apiKey)

    resp, err := p.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("health check failed with status %d", resp.StatusCode)
    }

    return nil
}

func (p *SuperAIProvider) Initialize(ctx context.Context) error {
    return p.HealthCheck(ctx)
}

func (p *SuperAIProvider) Shutdown(ctx context.Context) error {
    // Cleanup resources if needed
    return nil
}
```

### Step 2: Register the Plugin

```go
package main

import (
    "github.com/your-username/imagehoarder/pkg/plugins"
)

func init() {
    // Register the plugin with the plugin manager
    plugins.RegisterClassificationProvider("superai", func() plugins.ClassificationProvider {
        return &SuperAIProvider{}
    })
}
```

### Step 3: Configuration

Add configuration for your plugin in the application config:

```bash
# Environment variables
CLASSIFICATION_PROVIDER=superai
CLASSIFICATION_API_KEY=your-superai-api-key
CLASSIFICATION_MODEL=vision-pro
CLASSIFICATION_BASE_URL=https://api.superai.com/v1
CLASSIFICATION_TIMEOUT=30s
CLASSIFICATION_BATCH_SIZE=5
```

Or use a configuration file:

```yaml
# config.yaml
classification:
  provider: superai
  config:
    api_key: your-superai-api-key
    base_url: https://api.superai.com/v1
    model: vision-pro
    timeout: 30s
    batch_size: 5
    max_retries: 3
```

## Advanced Plugin Features

### Plugin Lifecycle Management

```go
type PluginLifecycle interface {
    // Called when plugin is loaded
    OnLoad(ctx context.Context) error

    // Called when plugin is activated
    OnActivate(ctx context.Context) error

    // Called when plugin is deactivated
    OnDeactivate(ctx context.Context) error

    // Called when plugin is unloaded
    OnUnload(ctx context.Context) error
}
```

### Plugin Dependencies

```go
type PluginDependencies interface {
    // Required plugins
    RequiredPlugins() []string

    // Optional plugins
    OptionalPlugins() []string

    // Dependency resolution
    ResolveDependency(name string) (any, error)
}
```

### Plugin Metrics

```go
type PluginMetrics interface {
    // Expose metrics for monitoring
    GetMetrics() map[string]any

    // Health status
    GetHealth() HealthStatus

    // Performance stats
    GetStats() PerformanceStats
}

type HealthStatus struct {
    Status      string            `json:"status"`
    LastCheck   time.Time         `json:"last_check"`
    Details     map[string]any    `json:"details"`
}

type PerformanceStats struct {
    RequestCount    int64         `json:"request_count"`
    AverageLatency  time.Duration `json:"average_latency"`
    ErrorRate       float64       `json:"error_rate"`
    LastReset       time.Time     `json:"last_reset"`
}
```

## Plugin Testing

### Unit Testing

```go
package plugins_test

import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestSuperAIProvider(t *testing.T) {
    provider := &SuperAIProvider{}

    // Test configuration
    config := ProviderConfig{
        APIKey:  "test-key",
        BaseURL: "https://api.test.com",
        Timeout: 10 * time.Second,
    }

    err := provider.Configure(config)
    require.NoError(t, err)

    // Test image support
    image := Image{
        Format: "jpeg",
        Data:   []byte("test-image-data"),
    }

    assert.True(t, provider.SupportsImage(image))

    // Test metadata
    assert.Equal(t, "superai", provider.Name())
    assert.Equal(t, "1.0.0", provider.Version())
}
```

### Integration Testing

```go
func TestSuperAIIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    provider := &SuperAIProvider{}
    config := ProviderConfig{
        APIKey:  os.Getenv("SUPERAI_API_KEY"),
        Timeout: 30 * time.Second,
    }

    require.NotEmpty(t, config.APIKey, "SUPERAI_API_KEY must be set")

    err := provider.Configure(config)
    require.NoError(t, err)

    // Load test image
    testImage := loadTestImage(t, "testdata/sample.jpg")

    // Test classification
    ctx := context.Background()
    result, err := provider.Classify(ctx, testImage)
    require.NoError(t, err)

    assert.NotEmpty(t, result.Category)
    assert.Greater(t, result.Confidence, 0.0)
    assert.Equal(t, "superai", result.Provider)
}
```

## Plugin Deployment

### Docker Plugin

Create a Docker image for your plugin:

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o plugin-superai ./cmd/plugin

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/plugin-superai /usr/local/bin/

ENTRYPOINT ["/usr/local/bin/plugin-superai"]
```

### Plugin Registry

Plugins can be distributed through a registry:

```yaml
# plugin.yaml
name: superai
version: 1.0.0
description: SuperAI classification provider
author: Your Name
license: MIT
homepage: https://github.com/your-username/superai-plugin

dependencies:
  - imagehoarder: ">=1.0.0"

installation:
  binary:
    url: https://github.com/your-username/superai-plugin/releases/download/v1.0.0/plugin-superai
    checksum: sha256:abcd1234...

configuration:
  schema: config-schema.json
  example: config-example.yaml
```

## Best Practices

### 1. Error Handling

```go
func (p *SuperAIProvider) Classify(ctx context.Context, image Image) (Classification, error) {
    // Always check context cancellation
    if err := ctx.Err(); err != nil {
        return Classification{}, err
    }

    // Validate inputs
    if !p.SupportsImage(image) {
        return Classification{}, ErrUnsupportedImage
    }

    // Implement retry logic
    var lastErr error
    for attempt := 0; attempt < p.config.MaxRetries; attempt++ {
        result, err := p.doClassify(ctx, image)
        if err == nil {
            return result, nil
        }

        lastErr = err

        // Check if error is retryable
        if !isRetryableError(err) {
            break
        }

        // Exponential backoff
        backoff := time.Duration(attempt) * time.Second
        select {
        case <-ctx.Done():
            return Classification{}, ctx.Err()
        case <-time.After(backoff):
            continue
        }
    }

    return Classification{}, fmt.Errorf("classification failed after %d attempts: %w",
        p.config.MaxRetries, lastErr)
}
```

### 2. Resource Management

```go
func (p *SuperAIProvider) Initialize(ctx context.Context) error {
    // Create connection pool
    p.client = &http.Client{
        Timeout: p.config.Timeout,
        Transport: &http.Transport{
            MaxIdleConns:        100,
            MaxIdleConnsPerHost: 10,
            IdleConnTimeout:     90 * time.Second,
        },
    }

    // Initialize rate limiter
    p.rateLimiter = rate.NewLimiter(rate.Limit(10), 1) // 10 requests per second

    return nil
}

func (p *SuperAIProvider) Shutdown(ctx context.Context) error {
    // Close connections gracefully
    if p.client != nil {
        p.client.CloseIdleConnections()
    }

    return nil
}
```

### 3. Configuration Validation

```go
func (p *SuperAIProvider) ValidateConfig(config ProviderConfig) error {
    var errors []string

    if config.APIKey == "" {
        errors = append(errors, "api_key is required")
    }

    if config.Timeout <= 0 {
        errors = append(errors, "timeout must be positive")
    }

    if config.BatchSize < 0 || config.BatchSize > 100 {
        errors = append(errors, "batch_size must be between 0 and 100")
    }

    if len(errors) > 0 {
        return fmt.Errorf("configuration validation failed: %s", strings.Join(errors, ", "))
    }

    return nil
}
```

This plugin architecture enables Photo Squirrel to be easily extended with new capabilities while maintaining clean separation of concerns and robust error handling.