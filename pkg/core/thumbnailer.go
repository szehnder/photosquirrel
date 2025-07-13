package core

import (
	"encoding/base64"
	"os"
	"strings"
)

// Helper function to load and encode image thumbnails
func LoadImageThumbnail(filepath string) (string, error) {
	// Handle Docker container file access
	// If running in Docker, the host filesystem is mounted at /host
	// Check if we're in a container and need to adjust the path
	adjustedPath := filepath
	if _, err := os.Stat("/host"); err == nil {
		// We're in a container with host filesystem mounted
		// If the path doesn't already start with /host, prepend it
		if !strings.HasPrefix(filepath, "/host") {
			adjustedPath = "/host" + filepath
		}
	}

	data, err := os.ReadFile(adjustedPath)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
