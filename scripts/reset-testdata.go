package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

const (
	testDataDir       = "testdata"
	sourceDir         = "testdata/exif-samples/jpg"
	resetDir          = "testdata/reset-scenarios"
	originalDir       = "testdata/reset-scenarios/originals"
	duplicatesDir     = "testdata/reset-scenarios/duplicates"
	thumbnailsDir     = "testdata/reset-scenarios/thumbnails"
	croppedDir        = "testdata/reset-scenarios/cropped"
	compressedDir     = "testdata/reset-scenarios/compressed"
	screenshotsDir    = "testdata/reset-scenarios/screenshots"
	mixedDir          = "testdata/reset-scenarios/mixed-categories"
	familyPhotosDir   = "testdata/reset-scenarios/family-photos"
)

type TestScenario struct {
	Name        string
	Description string
	Generate    func() error
}

func main() {
	fmt.Println("🔄 Resetting testdata to known state...")

	scenarios := []TestScenario{
		{"cleanup", "Remove existing reset scenarios", cleanupExisting},
		{"setup-dirs", "Create directory structure", setupDirectories},
		{"copy-originals", "Copy source images as originals", copyOriginals},
		{"create-exact-dupes", "Create exact duplicates with different names", createExactDuplicates},
		{"create-resized", "Create resized thumbnails and web versions", createResizedVersions},
		{"create-cropped", "Create slightly cropped versions", createCroppedVersions},
		{"create-compressed", "Create lower quality JPEG versions", createCompressedVersions},
		{"create-screenshots", "Simulate screenshot scenarios", createScreenshots},
		{"create-mixed", "Create mixed category examples", createMixedCategories},
		{"create-family", "Create family photo scenarios", createFamilyPhotoScenarios},
	}

	for _, scenario := range scenarios {
		fmt.Printf("  📁 %s: %s\n", scenario.Name, scenario.Description)
		if err := scenario.Generate(); err != nil {
			log.Fatalf("❌ Failed %s: %v", scenario.Name, err)
		}
	}

	fmt.Println("✅ Testdata reset complete!")
	printSummary()
}

func cleanupExisting() error {
	if _, err := os.Stat(resetDir); err == nil {
		return os.RemoveAll(resetDir)
	}
	return nil
}

func setupDirectories() error {
	dirs := []string{
		resetDir, originalDir, duplicatesDir, thumbnailsDir,
		croppedDir, compressedDir, screenshotsDir, mixedDir, familyPhotosDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func copyOriginals() error {
	sourceImages, err := filepath.Glob(filepath.Join(sourceDir, "*.jpg"))
	if err != nil {
		return err
	}

	for i, src := range sourceImages {
		if i >= 10 { // Limit to first 10 images for manageable test set
			break
		}

		basename := filepath.Base(src)
		dst := filepath.Join(originalDir, basename)

		if err := copyFile(src, dst); err != nil {
			return err
		}
	}
	return nil
}

func createExactDuplicates() error {
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	for i, original := range originals {
		if i >= 5 { // Create duplicates for first 5 images
			break
		}

		basename := strings.TrimSuffix(filepath.Base(original), ".jpg")

		// Create various duplicate naming patterns
		duplicates := []string{
			fmt.Sprintf("%s_copy.jpg", basename),
			fmt.Sprintf("%s (1).jpg", basename),
			fmt.Sprintf("%s-duplicate.jpg", basename),
			fmt.Sprintf("Copy of %s.jpg", basename),
		}

		for _, dupName := range duplicates {
			dst := filepath.Join(duplicatesDir, dupName)
			if err := copyFile(original, dst); err != nil {
				return err
			}
		}
	}
	return nil
}

func createResizedVersions() error {
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	sizes := []struct{
		suffix string
		width  int
		height int
	}{
		{"_thumb", 150, 150},
		{"_small", 400, 300},
		{"_medium", 800, 600},
		{"_web", 1024, 768},
	}

	for _, original := range originals {
		img, err := imaging.Open(original)
		if err != nil {
			continue // Skip problematic images
		}

		basename := strings.TrimSuffix(filepath.Base(original), ".jpg")

		for _, size := range sizes {
			resized := imaging.Resize(img, size.width, size.height, imaging.Lanczos)

			filename := fmt.Sprintf("%s%s.jpg", basename, size.suffix)
			dst := filepath.Join(thumbnailsDir, filename)

			if err := imaging.Save(resized, dst); err != nil {
				return err
			}
		}
	}
	return nil
}

func createCroppedVersions() error {
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	crops := []struct{
		suffix string
		cropPercent float64
	}{
		{"_crop_slight", 0.95},   // 5% crop
		{"_crop_moderate", 0.85}, // 15% crop
		{"_crop_square", 0.8},    // Square crop
	}

	for i, original := range originals {
		if i >= 3 { // Limit cropping to first 3 images
			break
		}

		img, err := imaging.Open(original)
		if err != nil {
			continue
		}

		bounds := img.Bounds()
		basename := strings.TrimSuffix(filepath.Base(original), ".jpg")

		for _, crop := range crops {
			var cropped image.Image

			if crop.suffix == "_crop_square" {
				// Square crop from center
				size := min(bounds.Dx(), bounds.Dy())
				size = int(float64(size) * crop.cropPercent)
				cropped = imaging.CropCenter(img, size, size)
			} else {
				// Proportional crop from center
				newW := int(float64(bounds.Dx()) * crop.cropPercent)
				newH := int(float64(bounds.Dy()) * crop.cropPercent)
				cropped = imaging.CropCenter(img, newW, newH)
			}

			filename := fmt.Sprintf("%s%s.jpg", basename, crop.suffix)
			dst := filepath.Join(croppedDir, filename)

			if err := imaging.Save(cropped, dst); err != nil {
				return err
			}
		}
	}
	return nil
}

func createCompressedVersions() error {
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	qualities := []struct{
		suffix  string
		quality int
	}{
		{"_low_quality", 30},
		{"_medium_quality", 60},
		{"_high_quality", 85},
	}

	for i, original := range originals {
		if i >= 4 { // Limit to first 4 images
			break
		}

		img, err := imaging.Open(original)
		if err != nil {
			continue
		}

		basename := strings.TrimSuffix(filepath.Base(original), ".jpg")

		for _, qual := range qualities {
			filename := fmt.Sprintf("%s%s.jpg", basename, qual.suffix)
			dst := filepath.Join(compressedDir, filename)

			outFile, err := os.Create(dst)
			if err != nil {
				return err
			}
			defer outFile.Close()

			if err := jpeg.Encode(outFile, img, &jpeg.Options{Quality: qual.quality}); err != nil {
				return err
			}
		}
	}
	return nil
}

func createScreenshots() error {
	// Simulate screenshots by creating bordered versions
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	for i, original := range originals {
		if i >= 2 { // Create screenshots for first 2 images
			break
		}

		img, err := imaging.Open(original)
		if err != nil {
			continue
		}

		// Add a border to simulate screenshot chrome
		bordered := imaging.New(img.Bounds().Dx()+40, img.Bounds().Dy()+80, image.White)
		bordered = imaging.Paste(bordered, img, image.Pt(20, 60))

		basename := strings.TrimSuffix(filepath.Base(original), ".jpg")
		filename := fmt.Sprintf("screenshot_%s.png", basename)
		dst := filepath.Join(screenshotsDir, filename)

		if err := imaging.Save(bordered, dst); err != nil {
			return err
		}
	}
	return nil
}

func createMixedCategories() error {
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	categories := []struct{
		prefix string
		transform func(image.Image) image.Image
	}{
		{"logo_", func(img image.Image) image.Image {
			// Small square for logo simulation
			return imaging.Resize(img, 200, 200, imaging.Lanczos)
		}},
		{"icon_", func(img image.Image) image.Image {
			// Tiny square for icon simulation
			return imaging.Resize(img, 64, 64, imaging.Lanczos)
		}},
		{"document_", func(img image.Image) image.Image {
			// Tall aspect ratio for document simulation
			return imaging.Resize(img, 600, 800, imaging.Lanczos)
		}},
	}

	for i, original := range originals {
		if i >= 3 { // Process first 3 images
			break
		}

		img, err := imaging.Open(original)
		if err != nil {
			continue
		}

		basename := strings.TrimSuffix(filepath.Base(original), ".jpg")

		for j, cat := range categories {
			if j > i { // Distribute categories across images
				break
			}

			transformed := cat.transform(img)
			filename := fmt.Sprintf("%s%s.jpg", cat.prefix, basename)
			dst := filepath.Join(mixedDir, filename)

			if err := imaging.Save(transformed, dst); err != nil {
				return err
			}
		}
	}
	return nil
}

func createFamilyPhotoScenarios() error {
	// Create a realistic family photo scenario with originals and various copies
	originals, err := filepath.Glob(filepath.Join(originalDir, "*.jpg"))
	if err != nil {
		return err
	}

	if len(originals) == 0 {
		return fmt.Errorf("no original images found")
	}

	// Use first image as "family photo"
	familyPhoto := originals[0]
	img, err := imaging.Open(familyPhoto)
	if err != nil {
		return err
	}

	scenarios := []struct{
		name string
		transform func(image.Image) image.Image
		ext string
	}{
		{"family_vacation_2023_original", func(img image.Image) image.Image { return img }, ".jpg"},
		{"family_vacation_2023_edited", func(img image.Image) image.Image {
			return imaging.AdjustBrightness(img, 10)
		}, ".jpg"},
		{"family_vacation_2023_phone_backup", func(img image.Image) image.Image {
			return imaging.Resize(img, 1080, 0, imaging.Lanczos)
		}, ".jpg"},
		{"family_vacation_2023_cloud_sync", func(img image.Image) image.Image {
			return imaging.Resize(img, 2048, 0, imaging.Lanczos)
		}, ".jpg"},
		{"IMG_0001", func(img image.Image) image.Image { return img }, ".jpg"}, // Phone naming
		{"DSC_0001", func(img image.Image) image.Image { return img }, ".jpg"}, // Camera naming
	}

	for _, scenario := range scenarios {
		transformed := scenario.transform(img)
		dst := filepath.Join(familyPhotosDir, scenario.name + scenario.ext)

		if err := imaging.Save(transformed, dst); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func printSummary() error {
	fmt.Println("\n📊 Test Data Summary:")

	dirs := []string{
		originalDir, duplicatesDir, thumbnailsDir, croppedDir,
		compressedDir, screenshotsDir, mixedDir, familyPhotosDir,
	}

	totalFiles := 0
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*"))
		if err != nil {
			continue
		}

		dirName := filepath.Base(dir)
		fmt.Printf("  📁 %-15s: %d files\n", dirName, len(files))
		totalFiles += len(files)
	}

	fmt.Printf("\n🎯 Total test files: %d\n", totalFiles)
	fmt.Println("\n💡 Test scenarios include:")
	fmt.Println("  • Exact duplicates with different names")
	fmt.Println("  • Resized thumbnails and web versions")
	fmt.Println("  • Slightly cropped versions")
	fmt.Println("  • Different JPEG quality levels")
	fmt.Println("  • Screenshot simulations")
	fmt.Println("  • Mixed categories (logos, icons, documents)")
	fmt.Println("  • Family photo scenarios with realistic naming")

	return nil
}