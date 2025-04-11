package models

import (
	"gorm.io/datatypes"
)

// type PotentialMatchDetails struct {
// 	TargetID         int64  `json:"target_id"`
// 	MatchID          int64  `json:"match_id"`
// 	TargetFilename   string `json:"target_filename"`
// 	MatchFilename    string `json:"match_filename"`
// 	TargetFilepath   string `json:"target_filepath"`
// 	MatchFilepath    string `json:"match_filepath"`
// 	TargetFilesize   int64  `json:"target_filesize"`
// 	MatchFilesize    int64  `json:"match_filesize"`
// 	TargetExtension  string `json:"target_extension"`
// 	MatchExtension   string `json:"match_extension"`
// 	TargetScanPassId int64  `json:"target_scan_pass_id"`
// 	MatchScanPassId  int64  `json:"match_scan_pass_id"`
// 	TargetHash       string `json:"target_hash"`
// 	MatchHash        string `json:"match_hash"`
// 	TargetHashkind   string `json:"target_hashkind"`
// 	MatchHashkind    string `json:"match_hashkind"`
// 	TargetBase64     string `json:"target_base64"`
// 	MatchBase64      string `json:"match_base64"`
// }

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
	TargetBase64     string         `gorm:"-" json:"target_base64"` // not stored in the database
	MatchBase64      string         `gorm:"-" json:"match_base64"`  // not stored in the database
}
