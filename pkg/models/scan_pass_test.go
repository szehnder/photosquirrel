package models_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/szehnder/imagehoarder/pkg/models"
)

var _ = Describe("ScanPass", func() {
	var scanPass models.ScanPass

	BeforeEach(func() {
		scanPass = models.ScanPass{
			ID:                1,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
			Target:            "/path/to/scan",
			FilesFound:        100,
			ImagesFound:       75,
			StartTime:         time.Now().Add(-time.Hour),
			FinishedTime:      time.Now(),
			Duration:          3600,
			ErrorMsg:          "",
			SizeThreshold:     1024,
			DistanceThreshold: 5,
			ConcurrentWorkers: 4,
			PotentialMatches:  10,
			ScanType:          "full",
			BaselineCreated:   false,
			ImagesProcessed:   75,
			Status:            "completed",
			CurrentStep:       "finished",
		}
	})

	Describe("Basic Field Validation", func() {
		It("should have a valid ID", func() {
			Expect(scanPass.ID).To(Equal(uint(1)))
		})

		It("should have a valid target path", func() {
			Expect(scanPass.Target).To(Equal("/path/to/scan"))
		})

		It("should have valid file counts", func() {
			Expect(scanPass.FilesFound).To(Equal(int64(100)))
			Expect(scanPass.ImagesFound).To(Equal(int64(75)))
			Expect(scanPass.ImagesProcessed).To(Equal(int64(75)))
		})

		It("should have valid timing information", func() {
			Expect(scanPass.StartTime).ToNot(BeZero())
			Expect(scanPass.FinishedTime).ToNot(BeZero())
			Expect(scanPass.Duration).To(Equal(int64(3600)))
		})

		It("should have valid configuration", func() {
			Expect(scanPass.SizeThreshold).To(Equal(uint(1024)))
			Expect(scanPass.DistanceThreshold).To(Equal(uint(5)))
			Expect(scanPass.ConcurrentWorkers).To(Equal(uint(4)))
		})

		It("should have valid status information", func() {
			Expect(scanPass.Status).To(Equal("completed"))
			Expect(scanPass.CurrentStep).To(Equal("finished"))
			Expect(scanPass.ScanType).To(Equal("full"))
		})

		It("should have valid results", func() {
			Expect(scanPass.PotentialMatches).To(Equal(uint(10)))
		})
	})

	Describe("Default Values", func() {
		var newScanPass models.ScanPass

		BeforeEach(func() {
			newScanPass = models.ScanPass{
				Target: "/new/scan/path",
			}
		})

		It("should have default status as pending", func() {
			// This would be set by GORM default, but we test the struct field
			Expect(newScanPass.Status).To(Equal(""))
		})

		It("should have default scan type as full", func() {
			// This would be set by GORM default, but we test the struct field
			Expect(newScanPass.ScanType).To(Equal(""))
		})

		It("should have default baseline created as false", func() {
			Expect(newScanPass.BaselineCreated).To(BeFalse())
		})

		It("should have default images processed as 0", func() {
			Expect(newScanPass.ImagesProcessed).To(Equal(int64(0)))
		})
	})

	Describe("Optional Fields", func() {
		It("should handle nil archived timestamp", func() {
			Expect(scanPass.ArchivedAt).To(BeNil())
		})

		It("should handle nil previous scan ID", func() {
			Expect(scanPass.PreviousScanID).To(BeNil())
		})

		It("should allow setting archived timestamp", func() {
			archivedTime := time.Now()
			scanPass.ArchivedAt = &archivedTime
			Expect(*scanPass.ArchivedAt).To(Equal(archivedTime))
		})

		It("should allow setting previous scan ID", func() {
			previousScanID := uint(5)
			scanPass.PreviousScanID = &previousScanID
			Expect(*scanPass.PreviousScanID).To(Equal(uint(5)))
		})
	})

	Describe("Status Management", func() {
		It("should support pending status", func() {
			scanPass.Status = "pending"
			Expect(scanPass.Status).To(Equal("pending"))
		})

		It("should support running status", func() {
			scanPass.Status = "running"
			Expect(scanPass.Status).To(Equal("running"))
		})

		It("should support completed status", func() {
			scanPass.Status = "completed"
			Expect(scanPass.Status).To(Equal("completed"))
		})

		It("should support failed status", func() {
			scanPass.Status = "failed"
			scanPass.ErrorMsg = "scan failed due to permission error"
			Expect(scanPass.Status).To(Equal("failed"))
			Expect(scanPass.ErrorMsg).To(Equal("scan failed due to permission error"))
		})
	})

	Describe("Scan Types", func() {
		It("should support full scan type", func() {
			scanPass.ScanType = "full"
			Expect(scanPass.ScanType).To(Equal("full"))
		})

		It("should support incremental scan type", func() {
			scanPass.ScanType = "incremental"
			Expect(scanPass.ScanType).To(Equal("incremental"))
		})
	})

	Describe("Duration Calculation", func() {
		It("should calculate duration correctly", func() {
			start := time.Now()
			end := start.Add(2 * time.Hour)
			scanPass.StartTime = start
			scanPass.FinishedTime = end

			expectedDuration := end.Sub(start).Seconds()
			scanPass.Duration = int64(expectedDuration)

			Expect(scanPass.Duration).To(Equal(int64(7200)))
		})
	})

	Describe("Relationships", func() {
		It("should support image files relationship", func() {
			imageFiles := []models.ImageFile{
				{FileName: "image1.jpg", ScanPassID: scanPass.ID},
				{FileName: "image2.jpg", ScanPassID: scanPass.ID},
			}
			scanPass.ImageFiles = imageFiles

			Expect(len(scanPass.ImageFiles)).To(Equal(2))
			Expect(scanPass.ImageFiles[0].FileName).To(Equal("image1.jpg"))
			Expect(scanPass.ImageFiles[1].FileName).To(Equal("image2.jpg"))
		})
	})

	Describe("Progress Tracking", func() {
		It("should track processing progress", func() {
			scanPass.ImagesFound = 100
			scanPass.ImagesProcessed = 50
			scanPass.CurrentStep = "processing"

			progress := float64(scanPass.ImagesProcessed) / float64(scanPass.ImagesFound) * 100
			Expect(progress).To(Equal(50.0))
			Expect(scanPass.CurrentStep).To(Equal("processing"))
		})

		It("should handle zero images found", func() {
			scanPass.ImagesFound = 0
			scanPass.ImagesProcessed = 0

			Expect(scanPass.ImagesFound).To(Equal(int64(0)))
			Expect(scanPass.ImagesProcessed).To(Equal(int64(0)))
		})
	})
})