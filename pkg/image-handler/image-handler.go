package image_handler

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"strings"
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

func IsImageFile(fi fs.FileInfo) bool {
	types := []string{".png", ".jpg", ".jpeg", ".heic", ".tiff"}
	if fi.Mode().IsRegular() {
		for _, t := range types {
			if strings.HasSuffix(fi.Name(), t) == true {
				return true
			}
		}
	}
	return false
}
