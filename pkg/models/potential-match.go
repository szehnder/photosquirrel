package models

import (
	"time"

	"gorm.io/datatypes"
)

type PotentialMatch struct {
	ID              uint `gorm:"primarykey"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Target          int64          `gorm:"uniqueIndex:compositeindex;index;not null" json:"target"`
	Match           int64          `gorm:"uniqueIndex:compositeindex;index;not null" json:"match"`
	Confidence      uint           `json:"confidence"`
	MatchDetails    datatypes.JSON `json:"match_details"`
	IgnoredAt       *time.Time     `json:"ignored_at"`
	ArchivedAt      *time.Time     `json:"archived_at"`
	SelectedImageID *int64         `json:"selected_image_id"` // Which image was selected to keep
	MovedImageID    *int64         `json:"moved_image_id"`    // Which image was moved to duplicates
	DecisionType    *string        `json:"decision_type"`     // 'keep-original', 'keep-match', 'keep-both'
	DecisionMadeAt  *time.Time     `json:"decision_made_at"`  // When the decision was made
}
