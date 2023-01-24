package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PotentialMatch struct {
	gorm.Model
	Target       int64 `gorm:"uniqueIndex:compositeindex;index;not null"`
	Match        int64 `gorm:"uniqueIndex:compositeindex;index;not null"`
	Confidence   uint
	MatchDetails datatypes.JSON // this field is used for additional information such as the kind of match performed
}
