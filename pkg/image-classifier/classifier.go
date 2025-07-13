package image_classifier

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

type OllamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type Message struct {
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

type ImageClassifier struct {
	ollamaURL string
	model     string
	db        *gorm.DB
}

func NewImageClassifier(injector *do.Injector) (*ImageClassifier, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	_ = do.MustInvoke[config.AppConfig](injector)

	// Default to localhost:11434 if not configured
	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}

	// Default model
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "llava:7b"
	}

	return &ImageClassifier{
		ollamaURL: ollamaURL,
		model:     model,
		db:        db,
	}, nil
}

// NewImageClassifierSimple creates an ImageClassifier without dependency injection
// This is useful for async task processing where we don't need DB access
func NewImageClassifierSimple() (*ImageClassifier, error) {
	// Default to localhost:11434 if not configured
	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}

	// Default model
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "llava:7b"
	}

	return &ImageClassifier{
		ollamaURL: ollamaURL,
		model:     model,
		db:        nil, // No DB access needed for simple classification
	}, nil
}

// ClassifyImage analyzes an image and returns classification categories
func (ic *ImageClassifier) ClassifyImage(imagePath string) (string, error) {
	// Handle Docker container file access
	// If running in Docker, the host filesystem is mounted at /host
	// Check if we're in a container and need to adjust the path
	adjustedPath := imagePath
	if _, err := os.Stat("/host"); err == nil {
		// We're in a container with host filesystem mounted
		// If the path doesn't already start with /host, prepend it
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

	// Get filename for additional context
	filename := filepath.Base(imagePath) // Use original path for filename
	filenameLower := strings.ToLower(filename)

	// Determine image type from extension
	ext := strings.ToLower(filepath.Ext(imagePath)) // Use original path for extension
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
		imageType = "jpeg" // default
	}

	// Create an enhanced prompt for better classification
	prompt := `Analyze this image and classify it into one or more of these categories:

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

Filename hint: "${filename}"

Respond with only the category names separated by commas, no explanations. For example: "screenshot" or "photo, people" or "logo" or "nature, animals"`

	// Create the request
	request := OllamaRequest{
		Model: ic.model,
		Messages: []Message{
			{
				Role:    "user",
				Content: fmt.Sprintf(`<image src="data:image/%s;base64,%s" /> %s`, imageType, base64Image, prompt),
			},
		},
		Stream: false,
	}

	// Send request to Ollama
	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := http.Post(ic.ollamaURL+"/api/chat", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Ollama API error: %s - %s", resp.Status, string(body))
	}

	// Parse response
	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode Ollama response: %w", err)
	}

	// Clean up the response
	classification := strings.TrimSpace(ollamaResp.Message.Content)
	classification = strings.ToLower(classification)

	// Remove quotes and extra punctuation
	classification = strings.Trim(classification, `"'`)

	// Additional logic to help with screenshot detection based on filename
	if classification == "" || classification == "other" {
		// Check filename for screenshot indicators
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

// ClassifyScanImages processes all images in a scan pass
func (ic *ImageClassifier) ClassifyScanImages(scanPassID uint) error {
	var images []models.ImageFile
	if err := ic.db.Where("scan_pass_id = ?", scanPassID).Find(&images).Error; err != nil {
		return fmt.Errorf("failed to fetch images: %w", err)
	}

	log.Printf("Starting classification for %d images in scan pass %d", len(images), scanPassID)

	for i, image := range images {
		log.Printf("Classifying image %d/%d: %s", i+1, len(images), image.FileName)

		classification, err := ic.ClassifyImage(image.FilePath)
		if err != nil {
			log.Printf("Failed to classify image %s: %v", image.FileName, err)
			// Continue with other images even if one fails
			continue
		}

		// Update the image with classification
		image.Classification = &classification
		if err := ic.db.Save(&image).Error; err != nil {
			log.Printf("Failed to save classification for image %s: %v", image.FileName, err)
		}

		// Small delay to avoid overwhelming the Ollama server
		time.Sleep(100 * time.Millisecond)
	}

	log.Printf("Completed classification for scan pass %d", scanPassID)
	return nil
}
