package models

import (
	"gorm.io/datatypes"
)

// Corresponds to the potential_match_details view
type PotentialMatchDetails struct {
	TargetID         int64          `json:"target_id"`
	MatchID          int64          `json:"match_id"`
	TargetFilename   string         `json:"target_filename"`
	MatchFilename    string         `json:"match_filename"`
	TargetFilepath   string         `json:"target_filepath"`
	MatchFilepath    string         `json:"match_filepath"`
	TargetFilesize   int64          `json:"target_filesize"`
	MatchFilesize    int64          `json:"match_filesize"`
	TargetExtension  string         `json:"target_extension"`
	MatchExtension   string         `json:"match_extension"`
	TargetScanPassId int64          `json:"target_scan_pass_id"`
	MatchScanPassId  int64          `json:"match_scan_pass_id"`
	TargetExifData   datatypes.JSON `json:"target_exif_data"`
	MatchExifData    datatypes.JSON `json:"match_exif_data"`
	TargetHash       string         `json:"target_hash"`
	MatchHash        string         `json:"match_hash"`
	TargetHashkind   string         `json:"target_hashkind"`
	MatchHashkind    string         `json:"match_hashkind"`
	TargetWidth      *int           `json:"target_width"`
	TargetHeight     *int           `json:"target_height"`
	MatchWidth       *int           `json:"match_width"`
	MatchHeight      *int           `json:"match_height"`
	Confidence       uint           `json:"confidence"`
	MatchDetails     datatypes.JSON `json:"match_details"`
	TargetBase64     string         `gorm:"-" json:"target_base64"` // not stored in the database
	MatchBase64      string         `gorm:"-" json:"match_base64"`  // not stored in the database
	SelectedImageID  *int64         `json:"selected_image_id"`      // Which image was selected to keep
	MovedImageID     *int64         `json:"moved_image_id"`         // Which image was moved to duplicates
	DecisionType     *string        `json:"decision_type"`          // 'keep-original', 'keep-match', 'keep-both'
	DecisionMadeAt   *string        `json:"decision_made_at"`       // When the decision was made
}
