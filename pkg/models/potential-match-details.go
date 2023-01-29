package models

import "gorm.io/datatypes"

// Corresponds to the potential_match_details view
type PotentialMatchDetails struct {
	TargetID         int64
	MatchID          int64
	TargetFilename   string
	MatchFilename    string
	TargetFilepath   string
	MatchFilepath    string
	TargetFilesize   int64
	MatchFilesize    int64
	TargetExtension  string
	MatchExtension   string
	TargetScanPassId int64
	MatchScanPassId  int64
	TargetExifData   datatypes.JSON
	MatchExifData    datatypes.JSON
	TargetHash       string
	MatchHash        string
	TargetHashkind   string
	MatchHashkind    string
	TargetBase64     string `gorm:"-"` // not stored in the database
	MatchBase64      string `gorm:"-"` // not stored in the database
}
