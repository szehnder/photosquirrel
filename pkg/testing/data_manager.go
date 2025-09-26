package testing

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"

	"gorm.io/gorm"
)

// TestDataManager handles generation and management of test data
type TestDataManager struct {
	BaseDir string
	DB      *gorm.DB
}

// NewTestDataManager creates a new test data manager
func NewTestDataManager(baseDir string, db *gorm.DB) *TestDataManager {
	return &TestDataManager{
		BaseDir: baseDir,
		DB:      db,
	}
}

// TestScenario defines a test data scenario
type TestScenario struct {
	Name        string
	Description string
	Files       []TestFile
}

// TestFile represents a test image file
type TestFile struct {
	Name     string
	Path     string
	Width    int
	Height   int
	Color    color.RGBA
	IsExact  bool // If true, this is an exact duplicate
	Original string // Path to original file if this is a duplicate
}

// GenerateBasicDuplicates creates a simple test scenario with exact duplicates
func (tdm *TestDataManager) GenerateBasicDuplicates() (*TestScenario, error) {
	scenario := &TestScenario{
		Name:        "basic_duplicates",
		Description: "Two identical files with different names",
	}

	// Create the test directory
	testDir := filepath.Join(tdm.BaseDir, scenario.Name)
	if err := os.MkdirAll(testDir, 0755); err != nil {
		return nil, err
	}

	// Generate original image
	originalPath := filepath.Join(testDir, "original.jpg")
	if err := tdm.createTestImage(originalPath, 100, 100, color.RGBA{255, 0, 0, 255}); err != nil {
		return nil, err
	}

	// Create exact duplicate
	duplicatePath := filepath.Join(testDir, "duplicate_copy.jpg")
	if err := tdm.copyFile(originalPath, duplicatePath); err != nil {
		return nil, err
	}

	scenario.Files = []TestFile{
		{
			Name:   "original.jpg",
			Path:   originalPath,
			Width:  100,
			Height: 100,
			Color:  color.RGBA{255, 0, 0, 255},
		},
		{
			Name:     "duplicate_copy.jpg",
			Path:     duplicatePath,
			Width:    100,
			Height:   100,
			Color:    color.RGBA{255, 0, 0, 255},
			IsExact:  true,
			Original: originalPath,
		},
	}

	return scenario, nil
}

// GenerateComprehensiveScenario creates a complex test scenario with multiple duplicate types
func (tdm *TestDataManager) GenerateComprehensiveScenario() (*TestScenario, error) {
	scenario := &TestScenario{
		Name:        "comprehensive",
		Description: "Multiple files with various duplicate relationships",
	}

	testDir := filepath.Join(tdm.BaseDir, scenario.Name)
	if err := os.MkdirAll(testDir, 0755); err != nil {
		return nil, err
	}

	var files []TestFile

	// Create multiple original images
	colors := []color.RGBA{
		{255, 0, 0, 255},   // Red
		{0, 255, 0, 255},   // Green
		{0, 0, 255, 255},   // Blue
		{255, 255, 0, 255}, // Yellow
	}

	for i, clr := range colors {
		// Original file
		originalName := fmt.Sprintf("image_%d_original.jpg", i+1)
		originalPath := filepath.Join(testDir, originalName)
		if err := tdm.createTestImage(originalPath, 200, 200, clr); err != nil {
			return nil, err
		}

		files = append(files, TestFile{
			Name:   originalName,
			Path:   originalPath,
			Width:  200,
			Height: 200,
			Color:  clr,
		})

		// Exact duplicate
		dupName := fmt.Sprintf("image_%d_duplicate.jpg", i+1)
		dupPath := filepath.Join(testDir, dupName)
		if err := tdm.copyFile(originalPath, dupPath); err != nil {
			return nil, err
		}

		files = append(files, TestFile{
			Name:     dupName,
			Path:     dupPath,
			Width:    200,
			Height:   200,
			Color:    clr,
			IsExact:  true,
			Original: originalPath,
		})

		// Different naming patterns for first image only
		if i == 0 {
			patterns := []string{
				fmt.Sprintf("image_%d_copy.jpg", i+1),
				fmt.Sprintf("image_%d (1).jpg", i+1),
				fmt.Sprintf("Copy of image_%d_original.jpg", i+1),
			}

			for _, pattern := range patterns {
				patternPath := filepath.Join(testDir, pattern)
				if err := tdm.copyFile(originalPath, patternPath); err != nil {
					return nil, err
				}

				files = append(files, TestFile{
					Name:     pattern,
					Path:     patternPath,
					Width:    200,
					Height:   200,
					Color:    clr,
					IsExact:  true,
					Original: originalPath,
				})
			}
		}
	}

	scenario.Files = files
	return scenario, nil
}

// GeneratePerformanceScenario creates a large number of files for performance testing
func (tdm *TestDataManager) GeneratePerformanceScenario(fileCount int) (*TestScenario, error) {
	scenario := &TestScenario{
		Name:        "performance",
		Description: fmt.Sprintf("Performance test with %d files", fileCount),
	}

	testDir := filepath.Join(tdm.BaseDir, scenario.Name)
	if err := os.MkdirAll(testDir, 0755); err != nil {
		return nil, err
	}

	var files []TestFile

	// Generate files in batches, with some duplicates
	for i := 0; i < fileCount; i++ {
		filename := fmt.Sprintf("perf_image_%04d.jpg", i)
		filePath := filepath.Join(testDir, filename)

		// Every 10th file is a duplicate of the first file
		if i > 0 && i%10 == 0 {
			originalPath := filepath.Join(testDir, "perf_image_0000.jpg")
			if err := tdm.copyFile(originalPath, filePath); err != nil {
				return nil, err
			}

			files = append(files, TestFile{
				Name:     filename,
				Path:     filePath,
				Width:    50,
				Height:   50,
				IsExact:  true,
				Original: originalPath,
			})
		} else {
			// Create unique image
			clr := color.RGBA{
				uint8(i % 255),
				uint8((i * 2) % 255),
				uint8((i * 3) % 255),
				255,
			}

			if err := tdm.createTestImage(filePath, 50, 50, clr); err != nil {
				return nil, err
			}

			files = append(files, TestFile{
				Name:   filename,
				Path:   filePath,
				Width:  50,
				Height: 50,
				Color:  clr,
			})
		}
	}

	scenario.Files = files
	return scenario, nil
}

// CleanupScenario removes all files for a test scenario
func (tdm *TestDataManager) CleanupScenario(scenario *TestScenario) error {
	testDir := filepath.Join(tdm.BaseDir, scenario.Name)
	return os.RemoveAll(testDir)
}

// GetScenarioPath returns the directory path for a test scenario
func (tdm *TestDataManager) GetScenarioPath(scenario *TestScenario) string {
	return filepath.Join(tdm.BaseDir, scenario.Name)
}

// createTestImage creates a simple colored rectangle image
func (tdm *TestDataManager) createTestImage(path string, width, height int, clr color.RGBA) error {
	// Create image
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with color
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, clr)
		}
	}

	// Save to file
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
}

// copyFile creates an exact copy of a file
func (tdm *TestDataManager) copyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, input, 0644)
}