package core

import (
	"encoding/base64"
	"os"
)

// Helper function to load and encode image thumbnails
func LoadImageThumbnail(filepath string) (string, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
