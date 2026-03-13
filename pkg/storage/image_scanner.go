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
	".cr3":  true,
	".nef":  true,
	".arw":  true,
	".dng":  true,
	".orf":  true,
	".rw2":  true,
	".raf":  true,
	".pef":  true,
	".srw":  true,
	".x3f":  true,
}

// cameraBrandPatterns are substrings found in camera card volume names or mount points.
var cameraBrandPatterns = []string{
	"dcim",
	"canon", "eos",
	"nikon",
	"sony", "dsca",
	"fuji", "fujifilm",
	"olympus",
	"panasonic", "lumix",
	"pentax",
	"samsung",
	"leica",
	"gopro",
	"dji",
	"ricoh",
	"casio",
	"minolta",
	"sd card", "sdcard",
	"cf card", "cfcard",
	"xqd",
}

// hasDCIMFolder checks if a DCIM directory exists at the root of the given path.
// Camera cards almost always have a DCIM folder at their root.
func hasDCIMFolder(path string) bool {
	info, err := os.Stat(filepath.Join(path, "DCIM"))
	if err != nil {
		return false
	}
	return info.IsDir()
}

// quickImageScan performs a fast check for image files.
// Scans max 100 files or 5 directories deep (covers DCIM/100EOSR6/IMG_001.CR3 depth).
// Returns hasImages, imageCount, and whether the count was capped.
func quickImageScan(path string) (hasImages bool, count int, capped bool) {
	const maxFiles = 100
	const maxDepth = 5

	imageCount := 0
	fileCount := 0

	_ = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return filepath.SkipDir
		}

		// Stop walking once we hit the file cap
		if fileCount >= maxFiles {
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

	return imageCount > 0, imageCount, fileCount >= maxFiles
}

func guessDeviceType(path, name string) DeviceType {
	nameLower := strings.ToLower(name)
	pathLower := strings.ToLower(path)

	// Check for DCIM folder — strongest camera card signal
	if hasDCIMFolder(path) {
		return DeviceTypeSDCard
	}

	// Check camera brand patterns in name or path
	for _, pattern := range cameraBrandPatterns {
		if strings.Contains(nameLower, pattern) || strings.Contains(pathLower, pattern) {
			return DeviceTypeSDCard
		}
	}

	if strings.Contains(nameLower, "usb") {
		return DeviceTypeUSB
	}

	return DeviceTypeExternal
}

// isCameraCard returns true if the device looks like a camera memory card.
func isCameraCard(path, name string) bool {
	if hasDCIMFolder(path) {
		return true
	}
	nameLower := strings.ToLower(name)
	pathLower := strings.ToLower(path)
	for _, pattern := range cameraBrandPatterns {
		if strings.Contains(nameLower, pattern) || strings.Contains(pathLower, pattern) {
			return true
		}
	}
	return false
}
