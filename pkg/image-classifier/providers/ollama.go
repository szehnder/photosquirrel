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

type OllamaProvider struct {
	baseURL string
	model   string
	client  *http.Client
}

type OllamaRequest struct {
	Model    string           `json:"model"`
	Messages []OllamaMessage  `json:"messages"`
	Stream   bool             `json:"stream"`
}

type OllamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OllamaResponse struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Message   struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
	Done bool `json:"done"`
}

func NewOllamaProvider(config interfaces.ClassificationConfig) (*OllamaProvider, error) {
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = os.Getenv("OLLAMA_URL")
	}
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	model := config.Model
	if model == "" {
		model = os.Getenv("OLLAMA_MODEL")
	}
	if model == "" {
		model = "llava:7b"
	}

	timeout := time.Duration(config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 60 * time.Second // Ollama can be slower
	}

	return &OllamaProvider{
		baseURL: baseURL,
		model:   model,
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (p *OllamaProvider) Name() string {
	return "ollama"
}

func (p *OllamaProvider) ClassifyImage(ctx context.Context, imagePath string) (string, error) {
	// Handle Docker container file access
	adjustedPath := imagePath
	if _, err := os.Stat("/host"); err == nil {
		if !strings.HasPrefix(imagePath, "/host") {
			adjustedPath = "/host" + imagePath
		}
	}

	// Read and encode the image
	imageData, err := os.ReadFile(adjustedPath)
	if err != nil {
		return "", fmt.Errorf("failed to read image at %s: %w", adjustedPath, err)
	}

	base64Image := base64.StdEncoding.EncodeToString(imageData)
	filename := filepath.Base(imagePath)

	// Determine image type from extension
	ext := strings.ToLower(filepath.Ext(imagePath))
	var imageType string
	switch ext {
	case ".jpg", ".jpeg":
		imageType = "jpeg"
	case ".png":
		imageType = "png"
	case ".gif":
		imageType = "gif"
	case ".webp":
		imageType = "webp"
	default:
		imageType = "jpeg"
	}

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

	request := OllamaRequest{
		Model: p.model,
		Messages: []OllamaMessage{
			{
				Role:    "user",
				Content: fmt.Sprintf(`<image src="data:image/%s;base64,%s" /> %s`, imageType, base64Image, prompt),
			},
		},
		Stream: false,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/chat", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama API error: %s - %s", resp.Status, string(body))
	}

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode Ollama response: %w", err)
	}

	classification := strings.TrimSpace(ollamaResp.Message.Content)
	classification = strings.ToLower(classification)
	classification = strings.Trim(classification, `"'`)

	// Additional logic to help with screenshot detection based on filename
	if classification == "" || classification == "other" {
		filenameLower := strings.ToLower(filename)
		screenshotKeywords := []string{"screenshot", "screen", "capture", "shot", "desktop", "window", "app", "ui", "interface"}
		for _, keyword := range screenshotKeywords {
			if strings.Contains(filenameLower, keyword) {
				if classification == "" {
					classification = "screenshot"
				} else if !strings.Contains(classification, "screenshot") {
					classification = "screenshot, " + classification
				}
				break
			}
		}
	}

	return classification, nil
}

func (p *OllamaProvider) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", p.baseURL+"/api/tags", nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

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

func (p *OllamaProvider) Close() error {
	// Nothing to clean up for HTTP client
	return nil
}