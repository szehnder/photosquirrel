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

	"github.com/szehnder/imagehoarder/pkg/interfaces"
)

type OpenAIProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

type OpenAIRequest struct {
	Model     string           `json:"model"`
	Messages  []OpenAIMessage  `json:"messages"`
	MaxTokens int              `json:"max_tokens"`
}

type OpenAIMessage struct {
	Role    string    `json:"role"`
	Content []Content `json:"content"`
}

type Content struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

type ImageURL struct {
	URL string `json:"url"`
}

type OpenAIResponse struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

type Usage struct {
	TotalTokens int `json:"total_tokens"`
}

func NewOpenAIProvider(config interfaces.ClassificationConfig) (*OpenAIProvider, error) {
	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	model := config.Model
	if model == "" {
		model = "gpt-4o" // Latest vision model
	}

	timeout := time.Duration(config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &OpenAIProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (p *OpenAIProvider) Name() string {
	return "openai"
}

func (p *OpenAIProvider) ClassifyImage(ctx context.Context, imagePath string) (string, error) {
	// Read and encode the image
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		return "", fmt.Errorf("failed to read image: %w", err)
	}

	// Get file extension to determine mime type
	ext := strings.ToLower(filepath.Ext(imagePath))
	var mimeType string
	switch ext {
	case ".jpg", ".jpeg":
		mimeType = "image/jpeg"
	case ".png":
		mimeType = "image/png"
	case ".gif":
		mimeType = "image/gif"
	case ".webp":
		mimeType = "image/webp"
	default:
		mimeType = "image/jpeg"
	}

	base64Image := base64.StdEncoding.EncodeToString(imageData)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, base64Image)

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

	request := OpenAIRequest{
		Model: p.model,
		Messages: []OpenAIMessage{
			{
				Role: "user",
				Content: []Content{
					{
						Type: "text",
						Text: prompt,
					},
					{
						Type: "image_url",
						ImageURL: &ImageURL{
							URL: dataURL,
						},
					},
				},
			},
		},
		MaxTokens: 300,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call OpenAI API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("OpenAI API error %d: %s", resp.StatusCode, string(body))
	}

	var openaiResp OpenAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&openaiResp); err != nil {
		return "", fmt.Errorf("failed to decode OpenAI response: %w", err)
	}

	if len(openaiResp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI")
	}

	classification := strings.TrimSpace(openaiResp.Choices[0].Message.Content)
	classification = strings.ToLower(classification)
	classification = strings.Trim(classification, `"'`)

	return classification, nil
}

func (p *OpenAIProvider) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", p.baseURL+"/models", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.apiKey)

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

func (p *OpenAIProvider) Close() error {
	// Nothing to clean up for HTTP client
	return nil
}