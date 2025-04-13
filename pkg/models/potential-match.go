package models

import (
	"time"

	"gorm.io/datatypes"
)

type PotentialMatch struct {
	ID           uint `gorm:"primarykey"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Target       int64          `gorm:"uniqueIndex:compositeindex;index;not null" json:"target"`
	Match        int64          `gorm:"uniqueIndex:compositeindex;index;not null" json:"match"`
	Confidence   uint           `json:"confidence"`
	MatchDetails datatypes.JSON `json:"match_details"`
	IgnoredAt    int64          `json:"ignored_at"`
	ArchivedAt   *time.Time     `json:"archived_at"`
}
