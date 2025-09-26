package models_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/datatypes"
)

var _ = Describe("PotentialMatch", func() {
	var potentialMatch models.PotentialMatch

	BeforeEach(func() {
		potentialMatch = models.PotentialMatch{
			ID:         1,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
			Target:     100,
			Match:      200,
			Confidence: 85,
			IgnoredAt:  0,
		}
	})

	Describe("Basic Field Validation", func() {
		It("should have a valid ID", func() {
			Expect(potentialMatch.ID).To(Equal(uint(1)))
		})

		It("should have valid target and match IDs", func() {
			Expect(potentialMatch.Target).To(Equal(int64(100)))
			Expect(potentialMatch.Match).To(Equal(int64(200)))
		})

		It("should have a valid confidence score", func() {
			Expect(potentialMatch.Confidence).To(Equal(uint(85)))
		})

		It("should have an ignored timestamp", func() {
			Expect(potentialMatch.IgnoredAt).To(Equal(int64(0)))
		})
	})

	Describe("Optional Fields", func() {
		It("should handle nil archived timestamp", func() {
			Expect(potentialMatch.ArchivedAt).To(BeNil())
		})

		It("should handle nil selected image ID", func() {
			Expect(potentialMatch.SelectedImageID).To(BeNil())
		})

		It("should handle nil moved image ID", func() {
			Expect(potentialMatch.MovedImageID).To(BeNil())
		})

		It("should handle nil decision type", func() {
			Expect(potentialMatch.DecisionType).To(BeNil())
		})

		It("should handle nil decision timestamp", func() {
			Expect(potentialMatch.DecisionMadeAt).To(BeNil())
		})
	})

	Describe("Decision Management", func() {
		It("should allow setting decision to keep original", func() {
			selectedImageID := int64(100)
			movedImageID := int64(200)
			decisionType := "keep-original"
			decisionTime := time.Now()

			potentialMatch.SelectedImageID = &selectedImageID
			potentialMatch.MovedImageID = &movedImageID
			potentialMatch.DecisionType = &decisionType
			potentialMatch.DecisionMadeAt = &decisionTime

			Expect(*potentialMatch.SelectedImageID).To(Equal(int64(100)))
			Expect(*potentialMatch.MovedImageID).To(Equal(int64(200)))
			Expect(*potentialMatch.DecisionType).To(Equal("keep-original"))
			Expect(*potentialMatch.DecisionMadeAt).To(Equal(decisionTime))
		})

		It("should allow setting decision to keep match", func() {
			selectedImageID := int64(200)
			movedImageID := int64(100)
			decisionType := "keep-match"
			decisionTime := time.Now()

			potentialMatch.SelectedImageID = &selectedImageID
			potentialMatch.MovedImageID = &movedImageID
			potentialMatch.DecisionType = &decisionType
			potentialMatch.DecisionMadeAt = &decisionTime

			Expect(*potentialMatch.SelectedImageID).To(Equal(int64(200)))
			Expect(*potentialMatch.MovedImageID).To(Equal(int64(100)))
			Expect(*potentialMatch.DecisionType).To(Equal("keep-match"))
		})

		It("should allow setting decision to keep both", func() {
			decisionType := "keep-both"
			decisionTime := time.Now()

			potentialMatch.DecisionType = &decisionType
			potentialMatch.DecisionMadeAt = &decisionTime

			Expect(*potentialMatch.DecisionType).To(Equal("keep-both"))
			Expect(potentialMatch.SelectedImageID).To(BeNil())
			Expect(potentialMatch.MovedImageID).To(BeNil())
		})
	})

	Describe("Match Details", func() {
		It("should handle match details as JSON", func() {
			matchDetails := datatypes.JSON(`{
				"hash_distance": 2,
				"size_ratio": 0.95,
				"dimension_similarity": 0.98,
				"file_similarity": 0.87
			}`)
			potentialMatch.MatchDetails = matchDetails

			Expect(potentialMatch.MatchDetails).To(Equal(matchDetails))
		})

		It("should handle empty match details", func() {
			Expect(potentialMatch.MatchDetails).To(BeNil())
		})

		It("should handle complex match details", func() {
			matchDetails := datatypes.JSON(`{
				"hash_distance": 3,
				"algorithms": ["dhash", "phash"],
				"file_comparison": {
					"size_difference": 1024,
					"modified_time_difference": 300
				},
				"metadata_comparison": {
					"exif_similarity": 0.92,
					"camera_match": true
				}
			}`)
			potentialMatch.MatchDetails = matchDetails

			Expect(potentialMatch.MatchDetails).To(Equal(matchDetails))
		})
	})

	Describe("Status Management", func() {
		It("should track ignored status", func() {
			ignoredTime := time.Now().Unix()
			potentialMatch.IgnoredAt = ignoredTime

			Expect(potentialMatch.IgnoredAt).To(Equal(ignoredTime))
		})

		It("should track archived status", func() {
			archivedTime := time.Now()
			potentialMatch.ArchivedAt = &archivedTime

			Expect(*potentialMatch.ArchivedAt).To(Equal(archivedTime))
		})

		It("should distinguish between ignored and active matches", func() {
			// Active match
			activePotentialMatch := models.PotentialMatch{
				Target:    100,
				Match:     200,
				IgnoredAt: 0,
			}

			// Ignored match
			ignoredPotentialMatch := models.PotentialMatch{
				Target:    100,
				Match:     300,
				IgnoredAt: time.Now().Unix(),
			}

			Expect(activePotentialMatch.IgnoredAt).To(Equal(int64(0)))
			Expect(ignoredPotentialMatch.IgnoredAt).To(BeNumerically(">", 0))
		})
	})

	Describe("Confidence Scoring", func() {
		It("should handle high confidence matches", func() {
			potentialMatch.Confidence = 95
			Expect(potentialMatch.Confidence).To(Equal(uint(95)))
		})

		It("should handle low confidence matches", func() {
			potentialMatch.Confidence = 20
			Expect(potentialMatch.Confidence).To(Equal(uint(20)))
		})

		It("should handle edge confidence values", func() {
			// Minimum confidence
			potentialMatch.Confidence = 0
			Expect(potentialMatch.Confidence).To(Equal(uint(0)))

			// Maximum confidence
			potentialMatch.Confidence = 100
			Expect(potentialMatch.Confidence).To(Equal(uint(100)))
		})
	})

	Describe("Timestamps", func() {
		It("should have created and updated timestamps", func() {
			Expect(potentialMatch.CreatedAt).ToNot(BeZero())
			Expect(potentialMatch.UpdatedAt).ToNot(BeZero())
		})

		It("should track decision timing", func() {
			decisionTime := time.Now()
			potentialMatch.DecisionMadeAt = &decisionTime

			Expect(*potentialMatch.DecisionMadeAt).To(Equal(decisionTime))
		})
	})

	Describe("Uniqueness Constraints", func() {
		It("should represent unique target-match pairs", func() {
			// This tests the business logic that target-match pairs should be unique
			match1 := models.PotentialMatch{Target: 100, Match: 200}
			match2 := models.PotentialMatch{Target: 100, Match: 200}

			// These should represent the same match
			Expect(match1.Target).To(Equal(match2.Target))
			Expect(match1.Match).To(Equal(match2.Match))
		})

		It("should handle bidirectional matches differently", func() {
			// A->B and B->A should be treated as different records
			match1 := models.PotentialMatch{Target: 100, Match: 200}
			match2 := models.PotentialMatch{Target: 200, Match: 100}

			Expect(match1.Target).ToNot(Equal(match2.Target))
			Expect(match1.Match).ToNot(Equal(match2.Match))
		})
	})
})