package image_handler

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"strings"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

func LoadImage(path string) (image.Image, error) {
	// Handle Docker container file access
	// If running in Docker, the host filesystem is mounted at /host
	// Check if we're in a container and need to adjust the path
	adjustedPath := path
	if _, err := os.Stat("/host"); err == nil {
		// We're in a container with host filesystem mounted
		// If the path doesn't already start with /host, prepend it
		if !strings.HasPrefix(path, "/host") {
			adjustedPath = "/host" + path
		}
	}

	imgFile, err := os.Open(adjustedPath)
	defer func() {
		_ = imgFile.Close()
	}()
	if err != nil {
		//log.Println("Cannot read file:", adjustedPath, err)
		return nil, err
	}

	img, _, err := image.Decode(imgFile)
	if err != nil {
		//log.Println("Cannot decode file:", path, err)
		return nil, err
	}
	return img, nil
}

// SupportedFormats returns a list of supported image formats
func SupportedFormats() []string {
	return []string{
		".png", ".jpg", ".jpeg", ".gif", ".tiff", ".tif",
		".bmp", ".webp", ".heic", ".heif", ".avif",
	}
}

// IsImageFile checks if a file is a supported image format
func IsImageFile(fi fs.FileInfo) bool {
	if !fi.Mode().IsRegular() {
		return false
	}

	name := strings.ToLower(fi.Name())
	for _, ext := range SupportedFormats() {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

// GetImageFormat determines the format of an image file
func GetImageFormat(filename string) string {
	ext := strings.ToLower(strings.TrimPrefix(strings.ToLower(filename), "."))

	// Normalize common variations
	switch ext {
	case "jpg":
		return "jpeg"
	case "tif":
		return "tiff"
	case "heif":
		return "heic"
	default:
		return ext
	}
}

// IsRawFormat checks if the file is a camera RAW format
func IsRawFormat(filename string) bool {
	rawFormats := []string{
		".cr2", ".cr3", ".nef", ".arw", ".dng", ".raf",
		".orf", ".rw2", ".pef", ".srw", ".x3f",
	}

	name := strings.ToLower(filename)
	for _, format := range rawFormats {
		if strings.HasSuffix(name, format) {
			return true
		}
	}
	return false
}

// LoadImageWithFormat attempts to load an image and returns both the image and detected format
func LoadImageWithFormat(path string) (image.Image, string, error) {
	img, err := LoadImage(path)
	if err != nil {
		return nil, "", err
	}

	format := GetImageFormat(path)
	return img, format, nil
}

// ValidateImageFile performs comprehensive validation of an image file
func ValidateImageFile(path string) error {
	// Check if file exists
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("file does not exist: %w", err)
	}

	// Check if it's a regular file
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", path)
	}

	// Check if it has a supported extension
	if !IsImageFile(info) {
		return fmt.Errorf("unsupported image format: %s", path)
	}

	// Try to load the image to verify it's valid
	_, err = LoadImage(path)
	if err != nil {
		return fmt.Errorf("invalid image file: %w", err)
	}

	return nil
}
