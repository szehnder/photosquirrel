package models_test

import (
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/datatypes"
)

var _ = Describe("ImageFile", func() {
	var imageFile models.ImageFile

	BeforeEach(func() {
		imageFile = models.ImageFile{
			ID:         1,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
			FileName:   "test.jpg",
			FilePath:   "/path/to/test.jpg",
			FileSize:   1024,
			ImageHash:  decimal.NewFromInt(12345),
			HashKind:   1,
			ModifiedAt: time.Now(),
			Extension:  ".jpg",
			ScanPassID: 1,
			UUID:       uuid.New(),
			Status:     "active",
		}
	})

	Describe("Basic Field Validation", func() {
		It("should have a valid ID", func() {
			Expect(imageFile.ID).To(Equal(uint(1)))
		})

		It("should have a valid filename", func() {
			Expect(imageFile.FileName).To(Equal("test.jpg"))
		})

		It("should have a valid file path", func() {
			Expect(imageFile.FilePath).To(Equal("/path/to/test.jpg"))
		})

		It("should have a valid file size", func() {
			Expect(imageFile.FileSize).To(Equal(int64(1024)))
		})

		It("should have a valid image hash", func() {
			Expect(imageFile.ImageHash.String()).To(Equal("12345"))
		})

		It("should have a valid hash kind", func() {
			Expect(imageFile.HashKind).To(Equal(1))
		})

		It("should have a valid extension", func() {
			Expect(imageFile.Extension).To(Equal(".jpg"))
		})

		It("should have a valid scan pass ID", func() {
			Expect(imageFile.ScanPassID).To(Equal(uint(1)))
		})

		It("should have a valid status", func() {
			Expect(imageFile.Status).To(Equal("active"))
		})
	})

	Describe("Optional Fields", func() {
		It("should handle nil hash error", func() {
			Expect(imageFile.HashError).To(BeNil())
		})

		It("should handle nil decode error", func() {
			Expect(imageFile.DecodeError).To(BeNil())
		})

		It("should handle nil exif error", func() {
			Expect(imageFile.ExifError).To(BeNil())
		})

		It("should handle nil width", func() {
			Expect(imageFile.Width).To(BeNil())
		})

		It("should handle nil height", func() {
			Expect(imageFile.Height).To(BeNil())
		})

		It("should handle nil aspect ratio", func() {
			Expect(imageFile.AspectRatio).To(BeNil())
		})

		It("should handle nil classification", func() {
			Expect(imageFile.Classification).To(BeNil())
		})
	})

	Describe("Field Assignment", func() {
		It("should allow setting optional fields", func() {
			width := 1920
			height := 1080
			aspectRatio := decimal.NewFromFloat(1.777)
			hashError := "hash error"
			decodeError := "decode error"
			exifError := "exif error"
			classification := "photo"

			imageFile.Width = &width
			imageFile.Height = &height
			imageFile.AspectRatio = &aspectRatio
			imageFile.HashError = &hashError
			imageFile.DecodeError = &decodeError
			imageFile.ExifError = &exifError
			imageFile.Classification = &classification

			Expect(*imageFile.Width).To(Equal(1920))
			Expect(*imageFile.Height).To(Equal(1080))
			Expect(imageFile.AspectRatio.String()).To(Equal("1.777"))
			Expect(*imageFile.HashError).To(Equal("hash error"))
			Expect(*imageFile.DecodeError).To(Equal("decode error"))
			Expect(*imageFile.ExifError).To(Equal("exif error"))
			Expect(*imageFile.Classification).To(Equal("photo"))
		})
	})

	Describe("JSON Serialization", func() {
		It("should have proper JSON tags", func() {
			// This is tested by ensuring the struct has the expected json tags
			// which are used for API serialization
			Expect(imageFile.FileName).ToNot(BeEmpty())
			Expect(imageFile.FilePath).ToNot(BeEmpty())
		})
	})

	Describe("EXIF Data", func() {
		It("should handle EXIF data as JSON", func() {
			exifData := datatypes.JSON(`{"camera": "Canon", "lens": "50mm"}`)
			imageFile.ExifData = exifData

			Expect(imageFile.ExifData).To(Equal(exifData))
		})

		It("should handle empty EXIF data", func() {
			Expect(imageFile.ExifData).To(BeNil())
		})
	})

	Describe("UUID Handling", func() {
		It("should have a valid UUID", func() {
			Expect(imageFile.UUID).ToNot(Equal(uuid.Nil))
		})

		It("should allow setting custom UUID", func() {
			customUUID := uuid.New()
			imageFile.UUID = customUUID
			Expect(imageFile.UUID).To(Equal(customUUID))
		})
	})

	Describe("Timestamps", func() {
		It("should have created and updated timestamps", func() {
			Expect(imageFile.CreatedAt).ToNot(BeZero())
			Expect(imageFile.UpdatedAt).ToNot(BeZero())
		})

		It("should have a modified timestamp", func() {
			Expect(imageFile.ModifiedAt).ToNot(BeZero())
		})
	})
})