package app

import (
	"context"
	"log"

	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/szehnder/imagehoarder/pkg/finder"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gorm.io/gorm"
)

type ConfigResponse struct {
	ConcurrentWorkers int            `json:"concurrent_workers"`
	DistanceThreshold int            `json:"distance_threshold"`
	SizeThreshold     int            `json:"size_threshold"`
	PSQL              PostgresConfig `json:"psql"`
	Redis             RedisConfig    `json:"redis"`
	Error             string         `json:"error,omitempty"`
}

type PostgresConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Database string `json:"database"`
	Options  string `json:"options"`
}

type RedisConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

// App struct
type App struct {
	ctx context.Context
	db  *gorm.DB

	scanPassService       *core.ScanPassService
	potentialMatchService *core.PotentialMatchService
	imageFileService      *core.ImageFileService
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
	a.imageFileService = core.NewImageFileService(db)
}

// GetScanPasses returns all scan passes
func (a *App) GetScanPasses() ([]models.ScanPass, error) {
	scanPasses, err := a.scanPassService.GetScanPasses(a.ctx)
	if err != nil {
		return nil, err
	}

	result := make([]models.ScanPass, len(scanPasses))
	for i, sp := range scanPasses {
		result[i] = models.ScanPass{
			ID:               sp.ID,
			Target:           sp.Target,
			StartTime:        sp.StartTime,
			FinishedTime:     sp.FinishedTime,
			FilesFound:       sp.FilesFound,
			ImagesFound:      sp.ImagesFound,
			PotentialMatches: sp.PotentialMatches,
			ErrorMsg:         sp.ErrorMsg,
		}
	}
	return result, nil
}

// GetScanPassDetails returns details for a specific scan pass
func (a *App) GetScanPassDetails(id uint) (*models.ScanPass, error) {
	sp, err := a.scanPassService.GetScanPassDetails(a.ctx, int64(id))
	if err != nil {
		return nil, err
	}

	return &models.ScanPass{
		ID:               sp.ID,
		Target:           sp.Target,
		StartTime:        sp.StartTime,
		FinishedTime:     sp.FinishedTime,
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
func (a *App) GetPotentialMatches(scanPassID uint) ([]models.PotentialMatchDetails, error) {
	matches, err := a.potentialMatchService.GetPotentialMatches(a.ctx, int64(scanPassID))
	if err != nil {
		return nil, err
	}

	result := make([]models.PotentialMatchDetails, len(matches))
	for i, m := range matches {
		result[i] = models.PotentialMatchDetails{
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
	return finder.Run(folderPath)
}

// OpenDirectoryDialog opens a native directory picker dialog and returns the selected path
func (a *App) OpenDirectoryDialog() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Folder to Scan",
	})
}

// GetScanImages returns paginated images for a scan pass
func (a *App) GetScanImages(scanPassID uint, page int, pageSize int, sortBy string, sortOrder string) (GetScanImagesResponse, error) {
	images, total, err := a.imageFileService.GetScanImages(a.ctx, int64(scanPassID), page, pageSize, sortBy, sortOrder)
	return GetScanImagesResponse{Images: images, Total: total}, err
}

type GetScanImagesResponse struct {
	Images []models.ImageFile `json:"images"`
	Total  int64              `json:"total"`
}
