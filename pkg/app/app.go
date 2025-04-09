package app

import (
	"context"
	"log"

	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gorm.io/gorm"
)

// Wrapper types for Wails compatibility
type ScanPass struct {
	ID               uint   `json:"id"`
	Target           string `json:"target"`
	StartTime        string `json:"start_time"`
	FinishedTime     string `json:"finished_time"`
	FilesFound       int64  `json:"files_found"`
	ImagesFound      int64  `json:"images_found"`
	PotentialMatches uint   `json:"potential_matches"`
	ErrorMsg         string `json:"error_msg"`
}

type PotentialMatchDetails struct {
	TargetID         int64  `json:"target_id"`
	MatchID          int64  `json:"match_id"`
	TargetFilename   string `json:"target_filename"`
	MatchFilename    string `json:"match_filename"`
	TargetFilepath   string `json:"target_filepath"`
	MatchFilepath    string `json:"match_filepath"`
	TargetFilesize   int64  `json:"target_filesize"`
	MatchFilesize    int64  `json:"match_filesize"`
	TargetExtension  string `json:"target_extension"`
	MatchExtension   string `json:"match_extension"`
	TargetScanPassId int64  `json:"target_scan_pass_id"`
	MatchScanPassId  int64  `json:"match_scan_pass_id"`
	TargetHash       string `json:"target_hash"`
	MatchHash        string `json:"match_hash"`
	TargetHashkind   string `json:"target_hashkind"`
	MatchHashkind    string `json:"match_hashkind"`
	TargetBase64     string `json:"target_base64"`
	MatchBase64      string `json:"match_base64"`
}

type ConfigResponse struct {
	ConcurrentWorkers int `json:"concurrent_workers"`
	DistanceThreshold int `json:"distance_threshold"`
	SizeThreshold     int `json:"size_threshold"`
	PSQL              struct {
		Host     string `json:"host"`
		Port     string `json:"port"`
		Database string `json:"database"`
		Options  string `json:"options"`
	} `json:"psql"`
	Redis struct {
		Host string `json:"host"`
		Port string `json:"port"`
	} `json:"redis"`
	Error string `json:"error,omitempty"`
}

// App struct
type App struct {
	ctx context.Context
	db  *gorm.DB

	scanPassService       *core.ScanPassService
	potentialMatchService *core.PotentialMatchService
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	log.Println("ImageHoarder Wails app started")

	// Load config and setup database
	conf, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := config.SetupDB(conf)
	if err != nil {
		log.Fatal(err)
	}
	a.db = db

	// Initialize services
	a.scanPassService = core.NewScanPassService(db)
	a.potentialMatchService = core.NewPotentialMatchService(db)
}

// GetScanPasses returns all scan passes
func (a *App) GetScanPasses() ([]ScanPass, error) {
	scanPasses, err := a.scanPassService.GetScanPasses(a.ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ScanPass, len(scanPasses))
	for i, sp := range scanPasses {
		result[i] = ScanPass{
			ID:               sp.ID,
			Target:           sp.Target,
			StartTime:        sp.StartTime.Format("2006-01-02 15:04:05"),
			FinishedTime:     sp.FinishedTime.Format("2006-01-02 15:04:05"),
			FilesFound:       sp.FilesFound,
			ImagesFound:      sp.ImagesFound,
			PotentialMatches: sp.PotentialMatches,
			ErrorMsg:         sp.ErrorMsg,
		}
	}
	return result, nil
}

// GetScanPassDetails returns details for a specific scan pass
func (a *App) GetScanPassDetails(id uint) (*ScanPass, error) {
	sp, err := a.scanPassService.GetScanPassDetails(a.ctx, int64(id))
	if err != nil {
		return nil, err
	}

	return &ScanPass{
		ID:               sp.ID,
		Target:           sp.Target,
		StartTime:        sp.StartTime.Format("2006-01-02 15:04:05"),
		FinishedTime:     sp.FinishedTime.Format("2006-01-02 15:04:05"),
		FilesFound:       sp.FilesFound,
		ImagesFound:      sp.ImagesFound,
		PotentialMatches: sp.PotentialMatches,
		ErrorMsg:         sp.ErrorMsg,
	}, nil
}

// DeleteScanPass deletes a scan pass and all related data
func (a *App) DeleteScanPass(id uint) error {
	return a.scanPassService.DeleteScanPass(a.ctx, int64(id))
}

// GetPotentialMatches returns all potential matches for a scan pass
func (a *App) GetPotentialMatches(scanPassID uint) ([]PotentialMatchDetails, error) {
	matches, err := a.potentialMatchService.GetPotentialMatches(a.ctx, int64(scanPassID))
	if err != nil {
		return nil, err
	}

	result := make([]PotentialMatchDetails, len(matches))
	for i, m := range matches {
		result[i] = PotentialMatchDetails{
			TargetID:         m.TargetID,
			MatchID:          m.MatchID,
			TargetFilename:   m.TargetFilename,
			MatchFilename:    m.MatchFilename,
			TargetFilepath:   m.TargetFilepath,
			MatchFilepath:    m.MatchFilepath,
			TargetFilesize:   m.TargetFilesize,
			MatchFilesize:    m.MatchFilesize,
			TargetExtension:  m.TargetExtension,
			MatchExtension:   m.MatchExtension,
			TargetScanPassId: m.TargetScanPassId,
			MatchScanPassId:  m.MatchScanPassId,
			TargetHash:       m.TargetHash,
			MatchHash:        m.MatchHash,
			TargetHashkind:   m.TargetHashkind,
			MatchHashkind:    m.MatchHashkind,
			TargetBase64:     m.TargetBase64,
			MatchBase64:      m.MatchBase64,
		}
	}
	return result, nil
}

// IgnorePotentialMatch marks a potential match as ignored
func (a *App) IgnorePotentialMatch(matchID uint) error {
	return a.potentialMatchService.IgnorePotentialMatch(a.ctx, int64(matchID))
}

// ArchivePotentialMatch marks a potential match as archived
func (a *App) ArchivePotentialMatch(matchID uint) error {
	return a.potentialMatchService.ArchivePotentialMatch(a.ctx, int64(matchID))
}

// GetConfig returns the current application configuration
func (a *App) GetConfig() ConfigResponse {
	conf, err := config.LoadConfig()
	if err != nil {
		return ConfigResponse{
			Error: err.Error(),
		}
	}

	response := ConfigResponse{
		ConcurrentWorkers: conf.ConcurrentWorkers,
		DistanceThreshold: conf.DistanceThreshold,
		SizeThreshold:     conf.SizeThreshold,
	}
	response.PSQL.Host = conf.PSQL.Host
	response.PSQL.Port = conf.PSQL.Port
	response.PSQL.Database = conf.PSQL.Database
	response.PSQL.Options = conf.PSQL.Options
	response.Redis.Host = conf.Redis.Host
	response.Redis.Port = conf.Redis.Port

	return response
}

// StartScan initiates a new scan of the specified folder
func (a *App) StartScan(folderPath string) error {
	// TODO: Implement actual scan logic
	log.Printf("Starting scan of folder: %s", folderPath)
	return nil
}

// SelectDirectory opens a native directory picker dialog and returns the selected path
func (a *App) SelectDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Folder to Scan",
	})
}

// OpenDirectoryDialog opens a native directory picker dialog and returns the selected path
func (a *App) OpenDirectoryDialog() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Folder to Scan",
	})
}
