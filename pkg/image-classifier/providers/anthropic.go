package providers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/szehnder/imagehoarder/pkg/image-classifier"
)

type AnthropicProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

type AnthropicRequest struct {
	Model     string              `json:"model"`
	MaxTokens int                 `json:"max_tokens"`
	Messages  []AnthropicMessage  `json:"messages"`
}

type AnthropicMessage struct {
	Role    string              `json:"role"`
	Content []AnthropicContent  `json:"content"`
}

type AnthropicContent struct {
	Type   string                `json:"type"`
	Text   string                `json:"text,omitempty"`
	Source *AnthropicImageSource `json:"source,omitempty"`
}

type AnthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type AnthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
		Type string `json:"type"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func NewAnthropicProvider(config image_classifier.ClassificationConfig) (*AnthropicProvider, error) {
	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("Anthropic API key is required")
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}

	model := config.Model
	if model == "" {
		model = "claude-3-sonnet-20240229" // Good balance of speed and accuracy
	}

	timeout := time.Duration(config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &AnthropicProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (p *AnthropicProvider) Name() string {
	return "anthropic"
}

func (p *AnthropicProvider) ClassifyImage(ctx context.Context, imagePath string) (string, error) {
	// Read and encode the image
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to read image: %w", err)
	}

	// Get file extension to determine mime type
	ext := strings.ToLower(filepath.Ext(imagePath))
	var mediaType string
	switch ext {
	case ".jpg", ".jpeg":
		mediaType = "image/jpeg"
	case ".png":
		mediaType = "image/png"
	case ".gif":
		mediaType = "image/gif"
	case ".webp":
		mediaType = "image/webp"
	default:
		mediaType = "image/jpeg"
	}

	base64Image := base64.StdEncoding.EncodeToString(imageData)
	filename := filepath.Base(imagePath)

	// Create the classification prompt
	prompt := fmt.Sprintf(`Analyze this image and classify it into one or more of these categories:

- screenshot: Computer screenshots, software interfaces, desktop captures, application windows, browser screenshots, mobile screenshots, UI elements, menus, toolbars, dialog boxes, error messages, system notifications
- logo: Company logos, brand symbols, text-based graphics, corporate branding, product logos
- icon: Simple graphical symbols, interface icons, small graphics, app icons, system icons, button icons
- people: Human faces, portraits, groups of people, selfies, family photos, group shots
- nature: Landscapes, animals, plants, outdoor scenes, wildlife, scenery, natural environments
- photo: General photographs, snapshots, candid shots, event photos, travel photos
- diagram: Charts, graphs, technical drawings, schematics, flowcharts, blueprints, architectural plans
- art: Paintings, drawings, artistic works, illustrations, digital art, creative designs
- document: Text documents, papers, forms, letters, certificates, printed materials
- other: Anything that doesn't fit the above categories

IMPORTANT: Pay special attention to screenshots. Look for:
- Computer/mobile interfaces
- Application windows
- Browser windows
- System menus and dialogs
- UI elements and controls
- Software interfaces
- Desktop environments
- Mobile app screens

Filename hint: "%s"

Respond with only the category names separated by commas, no explanations. For example: "screenshot" or "photo, people" or "logo" or "nature, animals"`, filename)

	request := AnthropicRequest{
		Model:     p.model,
		MaxTokens: 300,
		Messages: []AnthropicMessage{
			{
				Role: "user",
				Content: []AnthropicContent{
					{
						Type: "image",
						Source: &AnthropicImageSource{
							Type:      "base64",
							MediaType: mediaType,
							Data:      base64Image,
						},
					},
					{
						Type: "text",
						Text: prompt,
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Anthropic API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Anthropic API error %d: %s", resp.StatusCode, string(body))
	}

	var anthropicResp AnthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&anthropicResp); err != nil {
		return "", fmt.Errorf("failed to decode Anthropic response: %w", err)
	}

	if len(anthropicResp.Content) == 0 {
		return "", fmt.Errorf("no response from Anthropic")
	}

	classification := strings.TrimSpace(anthropicResp.Content[0].Text)
	classification = strings.ToLower(classification)
	classification = strings.Trim(classification, `"'`)

	return classification, nil
}

func (p *AnthropicProvider) Health(ctx context.Context) error {
	// Anthropic doesn't have a simple health endpoint, so we'll do a minimal request
	request := AnthropicRequest{
		Model:     p.model,
		MaxTokens: 10,
		Messages: []AnthropicMessage{
			{
				Role: "user",
				Content: []AnthropicContent{
					{
						Type: "text",
						Text: "Hi",
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal health check request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status %d", resp.StatusCode)
	}

	return nil
}

func (p *AnthropicProvider) Close() error {
	// Nothing to clean up for HTTP client
	return nil
}