package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestImageFile_BeforeCreate(t *testing.T) {
	// Setup in-memory SQLite database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	t.Run("generates UUID if not set", func(t *testing.T) {
		img := &ImageFile{
			FileName: "test.jpg",
			FilePath: "/test/test.jpg",
		}

		err := img.BeforeCreate(db)
		assert.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, img.UUID)
		assert.NotEqual(t, uuid.UUID{}, img.UUID)
	})

	t.Run("preserves existing UUID", func(t *testing.T) {
		existingUUID := uuid.New()
		img := &ImageFile{
			FileName: "test.jpg",
			FilePath: "/test/test.jpg",
			UUID:     existingUUID,
		}

		err := img.BeforeCreate(db)
		assert.NoError(t, err)
		assert.Equal(t, existingUUID, img.UUID)
	})
}

func TestImageFile_GetResolution(t *testing.T) {
	t.Run("returns resolution when both width and height are set", func(t *testing.T) {
		width := 1920
		height := 1080
		img := &ImageFile{
			Width:  &width,
			Height: &height,
		}

		resolution := img.GetResolution()
		assert.Equal(t, 1920*1080, resolution)
		assert.Equal(t, 2073600, resolution)
	})

	t.Run("returns 0 when width is nil", func(t *testing.T) {
		height := 1080
		img := &ImageFile{
			Height: &height,
		}

		resolution := img.GetResolution()
		assert.Equal(t, 0, resolution)
	})

	t.Run("returns 0 when height is nil", func(t *testing.T) {
		width := 1920
		img := &ImageFile{
			Width: &width,
		}

		resolution := img.GetResolution()
		assert.Equal(t, 0, resolution)
	})

	t.Run("returns 0 when both are nil", func(t *testing.T) {
		img := &ImageFile{}

		resolution := img.GetResolution()
		assert.Equal(t, 0, resolution)
	})
}

func TestImageFile_HasEXIF(t *testing.T) {
	t.Run("returns true when EXIF data exists", func(t *testing.T) {
		img := &ImageFile{
			ExifData: datatypes.JSON(`{"camera": "Canon"}`),
		}

		assert.True(t, img.HasEXIF())
	})

	t.Run("returns false when EXIF data is nil", func(t *testing.T) {
		img := &ImageFile{}

		assert.False(t, img.HasEXIF())
	})

	t.Run("returns false when EXIF data is empty", func(t *testing.T) {
		img := &ImageFile{
			ExifData: datatypes.JSON(``),
		}

		assert.False(t, img.HasEXIF())
	})
}

func TestImageFile_GetQualityScore(t *testing.T) {
	t.Run("calculates score based on resolution", func(t *testing.T) {
		width := 1920
		height := 1080
		img := &ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 100000,
		}

		score := img.GetQualityScore()
		expectedScore := int64(1920*1080 + 100000)
		assert.Equal(t, expectedScore, score)
	})

	t.Run("adds file size to score", func(t *testing.T) {
		img := &ImageFile{
			FileSize: 500000,
		}

		score := img.GetQualityScore()
		assert.Equal(t, int64(500000), score)
	})

	t.Run("adds EXIF bonus when present", func(t *testing.T) {
		width := 1920
		height := 1080
		img := &ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 100000,
			ExifData: datatypes.JSON(`{"camera": "Canon"}`),
		}

		score := img.GetQualityScore()
		expectedScore := int64(1920*1080 + 100000 + 1000000)
		assert.Equal(t, expectedScore, score)
	})

	t.Run("returns file size only when no dimensions", func(t *testing.T) {
		img := &ImageFile{
			FileSize: 250000,
		}

		score := img.GetQualityScore()
		assert.Equal(t, int64(250000), score)
	})
}

func TestImageFile_IsHigherQualityThan(t *testing.T) {
	t.Run("prefers higher resolution", func(t *testing.T) {
		width1 := 1920
		height1 := 1080
		img1 := &ImageFile{
			Width:    &width1,
			Height:   &height1,
			FileSize: 100000,
		}

		width2 := 1280
		height2 := 720
		img2 := ImageFile{
			Width:    &width2,
			Height:   &height2,
			FileSize: 200000,
		}

		assert.True(t, img1.IsHigherQualityThan(img2))
		assert.False(t, (&img2).IsHigherQualityThan(*img1))
	})

	t.Run("prefers larger file size when same resolution", func(t *testing.T) {
		width := 1920
		height := 1080
		img1 := &ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 500000,
		}

		img2 := ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 300000,
		}

		assert.True(t, img1.IsHigherQualityThan(img2))
		assert.False(t, (&img2).IsHigherQualityThan(*img1))
	})

	t.Run("prefers image with EXIF when same resolution and size", func(t *testing.T) {
		width := 1920
		height := 1080
		img1 := &ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 300000,
			ExifData: datatypes.JSON(`{"camera": "Canon"}`),
		}

		img2 := ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 300000,
		}

		assert.True(t, img1.IsHigherQualityThan(img2))
		assert.False(t, (&img2).IsHigherQualityThan(*img1))
	})

	t.Run("returns false when exactly equal quality", func(t *testing.T) {
		width := 1920
		height := 1080
		img1 := &ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 300000,
		}

		img2 := ImageFile{
			Width:    &width,
			Height:   &height,
			FileSize: 300000,
		}

		assert.False(t, img1.IsHigherQualityThan(img2))
		assert.False(t, (&img2).IsHigherQualityThan(*img1))
	})
}

func TestAppSettings_GetClassificationConfig(t *testing.T) {
	settings := &AppSettings{
		ClassificationProvider:   "openai",
		ClassificationAPIKey:     "sk-test123",
		ClassificationBaseURL:    "https://api.openai.com",
		ClassificationModel:      "gpt-4o",
		ClassificationMaxRetries: 3,
		ClassificationTimeout:    30,
	}

	config := settings.GetClassificationConfig()
	assert.Equal(t, "openai", config.Provider)
	assert.Equal(t, "sk-test123", config.APIKey)
	assert.Equal(t, "https://api.openai.com", config.BaseURL)
	assert.Equal(t, "gpt-4o", config.Model)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 30, config.Timeout)
}

func TestAppSettings_GetClassificationConfigMasked(t *testing.T) {
	t.Run("masks non-empty API key", func(t *testing.T) {
		settings := &AppSettings{
			ClassificationProvider: "openai",
			ClassificationAPIKey:   "sk-test123",
			ClassificationModel:    "gpt-4o",
		}

		config := settings.GetClassificationConfigMasked()
		assert.Equal(t, "openai", config.Provider)
		assert.Equal(t, "••••••••", config.APIKey)
		assert.Equal(t, "gpt-4o", config.Model)
	})

	t.Run("preserves empty API key", func(t *testing.T) {
		settings := &AppSettings{
			ClassificationProvider: "ollama",
			ClassificationAPIKey:   "",
		}

		config := settings.GetClassificationConfigMasked()
		assert.Equal(t, "", config.APIKey)
	})
}

func TestAppSettings_SetClassificationConfig(t *testing.T) {
	settings := &AppSettings{}
	config := ClassificationConfig{
		Provider:   "anthropic",
		APIKey:     "sk-ant-test",
		BaseURL:    "https://api.anthropic.com",
		Model:      "claude-3-opus",
		MaxRetries: 5,
		Timeout:    60,
	}

	settings.SetClassificationConfig(config)

	assert.Equal(t, "anthropic", settings.ClassificationProvider)
	assert.Equal(t, "sk-ant-test", settings.ClassificationAPIKey)
	assert.Equal(t, "https://api.anthropic.com", settings.ClassificationBaseURL)
	assert.Equal(t, "claude-3-opus", settings.ClassificationModel)
	assert.Equal(t, 5, settings.ClassificationMaxRetries)
	assert.Equal(t, 60, settings.ClassificationTimeout)
}

func TestAppSettings_TableName(t *testing.T) {
	settings := AppSettings{}
	assert.Equal(t, "app_settings", settings.TableName())
}

func TestFlaggedImage_TableName(t *testing.T) {
	flagged := FlaggedImage{}
	assert.Equal(t, "flagged_images", flagged.TableName())
}
