package image_handler

import (
	"bytes"
	"image"
	"image/jpeg"

	"github.com/disintegration/imaging"
)

const (
	// ThumbnailMaxWidth is the maximum width for generated thumbnails
	ThumbnailMaxWidth = 300
	// ThumbnailMaxHeight is the maximum height for generated thumbnails
	ThumbnailMaxHeight = 300
	// ThumbnailJPEGQuality is the JPEG quality for thumbnails (0-100)
	ThumbnailJPEGQuality = 85
)

// GenerateThumbnail creates a thumbnail from an image file and returns it as JPEG bytes
// The thumbnail will be scaled to fit within ThumbnailMaxWidth x ThumbnailMaxHeight while
// preserving aspect ratio
func GenerateThumbnail(path string) ([]byte, error) {
	// Load the image
	img, err := LoadImage(path)
	if err != nil {
		return nil, err
	}

	// Generate thumbnail from the loaded image
	return GenerateThumbnailFromImage(img)
}

// GenerateThumbnailFromImage creates a thumbnail from an already-loaded image
func GenerateThumbnailFromImage(img image.Image) ([]byte, error) {
	// Resize the image to fit within thumbnail dimensions while preserving aspect ratio
	thumbnail := imaging.Fit(img, ThumbnailMaxWidth, ThumbnailMaxHeight, imaging.Lanczos)

	// Encode to JPEG
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, thumbnail, &jpeg.Options{Quality: ThumbnailJPEGQuality})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
