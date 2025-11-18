package storage

import (
	"os"
	"path/filepath"
	"strings"
)

var imageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".bmp":  true,
	".tiff": true,
	".tif":  true,
	".webp": true,
	".heic": true,
	".heif": true,
	".raw":  true,
	".cr2":  true,
	".nef":  true,
	".arw":  true,
	".dng":  true,
}

// quickImageScan performs a fast check for image files
// Scans max 100 files or 3 directories deep
func quickImageScan(path string) (hasImages bool, count int) {
	const maxFiles = 100
	const maxDepth = 3

	imageCount := 0
	fileCount := 0

	_ = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil || fileCount >= maxFiles {
			return filepath.SkipDir
		}

		// Limit depth
		depth := strings.Count(strings.TrimPrefix(p, path), string(os.PathSeparator))
		if depth > maxDepth {
			return filepath.SkipDir
		}

		if info.IsDir() {
			return nil
		}

		fileCount++

		ext := strings.ToLower(filepath.Ext(p))
		if imageExtensions[ext] {
			imageCount++
		}

		return nil
	})

	return imageCount > 0, imageCount
}

func guessDeviceType(path, name string) DeviceType {
	nameLower := strings.ToLower(name)

	if strings.Contains(nameLower, "sd") || strings.Contains(nameLower, "card") {
		return DeviceTypeSDCard
	}

	if strings.Contains(nameLower, "usb") {
		return DeviceTypeUSB
	}

	return DeviceTypeExternal
}
