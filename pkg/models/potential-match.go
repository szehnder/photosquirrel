package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PotentialMatch struct {
	gorm.Model
	Target       int64          `gorm:"uniqueIndex:compositeindex;index;not null" json:"target"`
	Match        int64          `gorm:"uniqueIndex:compositeindex;index;not null" json:"match"`
	Confidence   uint           `json:"confidence"`
	MatchDetails datatypes.JSON `json:"match_details"`
	IgnoredAt    int64         `json:"ignored_at"`
	ArchivedAt   int64         `json:"archived_at"`
}
