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

type GoogleProvider struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

type GoogleRequest struct {
	Contents []GoogleContent `json:"contents"`
}

type GoogleContent struct {
	Parts []GooglePart `json:"parts"`
}

type GooglePart struct {
	Text       string           `json:"text,omitempty"`
	InlineData *GoogleImageData `json:"inlineData,omitempty"`
}

type GoogleImageData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type GoogleResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

func NewGoogleProvider(config interfaces.ClassificationConfig) (*GoogleProvider, error) {
	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("GOOGLE_API_KEY")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("Google API key is required")
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1beta"
	}

	// Use configured model or default to updated Gemini model
	model := config.Model
	if model == "" || model == "gemini-pro-vision" {
		// Default to the latest Gemini vision model
		model = "gemini-1.5-flash"
	}

	timeout := time.Duration(config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &GoogleProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (p *GoogleProvider) Name() string {
	return "google"
}

func (p *GoogleProvider) ClassifyImage(ctx context.Context, imagePath string) (string, error) {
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

	request := GoogleRequest{
		Contents: []GoogleContent{
			{
				Parts: []GooglePart{
					{
						Text: prompt,
					},
					{
						InlineData: &GoogleImageData{
							MimeType: mimeType,
							Data:     base64Image,
						},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Use configured model
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", p.baseURL, p.model, p.apiKey)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Google API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Google API error %d: %s", resp.StatusCode, string(body))
	}

	var googleResp GoogleResponse
	if err := json.NewDecoder(resp.Body).Decode(&googleResp); err != nil {
		return "", fmt.Errorf("failed to decode Google response: %w", err)
	}

	if len(googleResp.Candidates) == 0 || len(googleResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response from Google")
	}

	classification := strings.TrimSpace(googleResp.Candidates[0].Content.Parts[0].Text)
	classification = strings.ToLower(classification)
	classification = strings.Trim(classification, `"'`)

	return classification, nil
}

func (p *GoogleProvider) Health(ctx context.Context) error {
	// Use the models list endpoint to verify API access
	url := fmt.Sprintf("%s/models?key=%s", p.baseURL, p.apiKey)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid API key or insufficient permissions")
	}

	if resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("API key lacks required permissions for Generative Language API")
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (p *GoogleProvider) Close() error {
	// Nothing to clean up for HTTP client
	return nil
}