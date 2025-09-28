package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	testutil "github.com/szehnder/imagehoarder/pkg/testing"
)

func TestResetScenariosDebug(t *testing.T) {
	// First, let's see what files are actually in the folder
	scanPath := "/home/szehnder/Sandbox/imagehoarder/testdata/reset-scenarios"

	fmt.Printf("=== DEBUGGING RESET-SCENARIOS SCAN ===\n")
	fmt.Printf("Scan path: %s\n", scanPath)

	// Count files by extension
	allFiles := make(map[string]int)
	totalFiles := 0
	totalSize := int64(0)

	err := filepath.Walk(scanPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(path))
			allFiles[ext]++
			totalFiles++
			totalSize += info.Size()

			fmt.Printf("File: %s (size: %d bytes, ext: %s)\n",
				filepath.Base(path), info.Size(), ext)
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Failed to walk directory: %v", err)
	}

	fmt.Printf("\n=== FILE SUMMARY ===\n")
	fmt.Printf("Total files: %d\n", totalFiles)
	fmt.Printf("Total size: %d bytes\n", totalSize)
	fmt.Printf("Files by extension:\n")
	for ext, count := range allFiles {
		fmt.Printf("  %s: %d files\n", ext, count)
	}

	// Now let's run the actual scan and see what happens
	fmt.Printf("\n=== RUNNING ACTUAL SCAN ===\n")

	// Create test context
	ctx := testutil.NewTestContext(t)
	defer ctx.Cleanup()

	// Get configuration
	conf := do.MustInvoke[config.AppConfig](ctx.Injector)
	fmt.Printf("Configuration:\n")
	fmt.Printf("  Size threshold: %d bytes\n", conf.SizeThreshold)
	fmt.Printf("  Distance threshold: %d\n", conf.DistanceThreshold)
	fmt.Printf("  Concurrent workers: %d\n", conf.ConcurrentWorkers)
	fmt.Printf("  Hash algorithm: %s\n", conf.HashAlgorithm)

	// Check how many files meet the size threshold
	filesOverThreshold := 0
	err = filepath.Walk(scanPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Size() >= int64(conf.SizeThreshold) {
			filesOverThreshold++
			fmt.Printf("File over threshold: %s (%d bytes)\n",
				filepath.Base(path), info.Size())
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Failed to check size threshold: %v", err)
	}

	fmt.Printf("\nFiles over %d byte threshold: %d\n", conf.SizeThreshold, filesOverThreshold)

	// Run the scan
	fmt.Printf("\n=== STARTING SCAN ===\n")
	err = ctx.App.StartScan(scanPath, nil, nil)
	if err != nil {
		t.Fatalf("Failed to start scan: %v", err)
	}

	// Wait a bit for scan to process
	fmt.Printf("Waiting for scan to complete...\n")

	// Check database results
	var scanPassID uint
	err = ctx.DB.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	if err != nil {
		t.Fatalf("Failed to get scan pass ID: %v", err)
	}

	if scanPassID == 0 {
		t.Fatalf("No scan pass found")
	}

	fmt.Printf("Scan pass ID: %d\n", scanPassID)

	// Get scan pass details
	var filesFound, imagesFound, imagesProcessed int64
	var status, currentStep string
	err = ctx.DB.Raw(`
		SELECT files_found, images_found, images_processed, status, current_step
		FROM scan_passes WHERE id = ?
	`, scanPassID).Row().Scan(&filesFound, &imagesFound, &imagesProcessed, &status, &currentStep)

	if err != nil {
		t.Fatalf("Failed to get scan pass details: %v", err)
	}

	fmt.Printf("\n=== SCAN RESULTS ===\n")
	fmt.Printf("Files found: %d\n", filesFound)
	fmt.Printf("Images found: %d\n", imagesFound)
	fmt.Printf("Images processed: %d\n", imagesProcessed)
	fmt.Printf("Status: %s\n", status)
	fmt.Printf("Current step: %s\n", currentStep)

	// Get actual image files from database
	var imageCount int64
	err = ctx.DB.Raw("SELECT COUNT(*) FROM image_files WHERE scan_pass_id = ?", scanPassID).Scan(&imageCount).Error
	if err != nil {
		t.Fatalf("Failed to count image files: %v", err)
	}

	fmt.Printf("Image files in database: %d\n", imageCount)

	// Show the specific files that were processed
	var imageFiles []struct {
		FileName string
		FilePath string
		FileSize int64
	}

	err = ctx.DB.Raw(`
		SELECT file_name, file_path, file_size
		FROM image_files
		WHERE scan_pass_id = ?
		ORDER BY file_size DESC
	`, scanPassID).Scan(&imageFiles).Error

	if err != nil {
		t.Fatalf("Failed to get image file details: %v", err)
	}

	fmt.Printf("\n=== PROCESSED IMAGE FILES ===\n")
	for i, img := range imageFiles {
		fmt.Printf("%d. %s (%d bytes)\n", i+1, img.FileName, img.FileSize)
	}

	// The issue is probably size filtering - let's verify
	fmt.Printf("\n=== ANALYSIS ===\n")
	if int64(filesOverThreshold) == imagesFound {
		fmt.Printf("✅ CONFIRMED: Size threshold (%d bytes) is filtering out smaller images\n", conf.SizeThreshold)
		fmt.Printf("   Only %d files are larger than %d bytes\n", filesOverThreshold, conf.SizeThreshold)
		fmt.Printf("   You have %d total image files but only %d meet the size requirement\n",
			totalFiles, filesOverThreshold)
	} else {
		fmt.Printf("❓ Size threshold doesn't fully explain the discrepancy\n")
		fmt.Printf("   Files over threshold: %d\n", filesOverThreshold)
		fmt.Printf("   Images found: %d\n", imagesFound)
	}
}