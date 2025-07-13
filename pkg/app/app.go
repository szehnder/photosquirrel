package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/szehnder/imagehoarder/pkg/finder"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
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
	// db  *gorm.DB
	// scanPassService       *core.ScanPassService
	// potentialMatchService *core.PotentialMatchService
	// imageFileService      *core.ImageFileService
	config                   *config.AppConfig
	imageFileDAO             interfaces.ImageFileDAO
	scanPassDAO              interfaces.ScanPassDAO
	potentialMatchDAO        interfaces.PotentialMatchDAO
	potentialMatchDetailsDAO interfaces.PotentialMatchDetailsDAO
}

// NewApp creates a new App application struct
func NewApp(injector *do.Injector) *App {
	return &App{
		config:                   do.MustInvoke[*config.AppConfig](injector),
		imageFileDAO:             do.MustInvoke[interfaces.ImageFileDAO](injector),
		scanPassDAO:              do.MustInvoke[interfaces.ScanPassDAO](injector),
		potentialMatchDAO:        do.MustInvoke[interfaces.PotentialMatchDAO](injector),
		potentialMatchDetailsDAO: do.MustInvoke[interfaces.PotentialMatchDetailsDAO](injector),
	}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	log.Println("ImageHoarder Wails app started")
}

// GetScanPasses returns all scan passes
func (a *App) GetScanPasses() ([]models.ScanPass, error) {
	dao := a.scanPassDAO
	scanPasses, err := dao.FindAll(false)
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
	dao := a.scanPassDAO
	sp, err := dao.Find(uint(id))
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
	dao := a.scanPassDAO
	return dao.Archive(uint(id))
}

// GetPotentialMatches returns all potential matches for a scan pass
func (a *App) GetPotentialMatches(scanPassID uint) ([]models.PotentialMatchDetails, error) {
	return a.GetPotentialMatchesWithFilter(scanPassID, false)
}

// GetPotentialMatchesWithFilter returns potential matches for a scan pass with optional filter for resolved matches
func (a *App) GetPotentialMatchesWithFilter(scanPassID uint, includeResolved bool) ([]models.PotentialMatchDetails, error) {
	// Use direct database query to ensure we get fresh data from the view
	db := do.MustInvoke[*gorm.DB](do.DefaultInjector)

	var matches []models.PotentialMatchDetails
	query := db.Raw("SELECT * FROM potential_match_details WHERE target_scan_pass_id = ? OR match_scan_pass_id = ?", scanPassID, scanPassID)
	if err := query.Scan(&matches).Error; err != nil {
		return nil, err
	}

	// Load image thumbnails for the matches
	for i := range matches {
		// Load target image thumbnail
		if targetThumb, err := core.LoadImageThumbnail(matches[i].TargetFilepath); err == nil {
			matches[i].TargetBase64 = targetThumb
		}
		// Load match image thumbnail
		if matchThumb, err := core.LoadImageThumbnail(matches[i].MatchFilepath); err == nil {
			matches[i].MatchBase64 = matchThumb
		}
	}

	result := make([]models.PotentialMatchDetails, 0, len(matches))
	fmt.Printf("Filtering matches: includeResolved=%v, total matches=%d\n", includeResolved, len(matches))
	for _, m := range matches {
		// Filter out resolved matches if includeResolved is false
		if !includeResolved && m.DecisionType != nil {
			fmt.Printf("Filtering out resolved match: TargetID=%d, MatchID=%d, DecisionType=%s\n",
				m.TargetID, m.MatchID, *m.DecisionType)
			continue
		}

		fmt.Printf("Including match: TargetID=%d, MatchID=%d, DecisionType=%v\n",
			m.TargetID, m.MatchID, m.DecisionType)

		result = append(result, m)
	}
	return result, nil
}

// IgnorePotentialMatch marks a potential match as ignored
func (a *App) IgnorePotentialMatch(matchID uint) error {
	dao := a.potentialMatchDAO
	return dao.Ignore(int64(matchID))
}

// ArchivePotentialMatch marks a potential match as archived
func (a *App) ArchivePotentialMatch(matchID uint) error {
	dao := a.potentialMatchDAO
	return dao.Archive(int64(matchID))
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
func (a *App) StartScan(folderPath string, sizeThreshold *int) error {
	go func() {
		if err := finder.Run(folderPath, sizeThreshold); err != nil {
			log.Printf("Error running scan: %v", err)
		}
	}()
	return nil
}

// OpenDirectoryDialog opens a native directory picker dialog and returns the selected path
func (a *App) OpenDirectoryDialog() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Folder to Scan",
	})
}

// GetScanImages returns paginated images for a scan pass
func (a *App) GetScanImages(scanPassID uint, page int, pageSize int, sortBy string, sortOrder string) (models.GetScanImagesResponse, error) {
	dao := a.imageFileDAO
	images, total, err := dao.FindByScanPassId(scanPassID, page, pageSize, sortBy, sortOrder)
	return models.GetScanImagesResponse{Images: images, Total: total}, err
}

// HandleDuplicateDecision handles the user's decision about a duplicate pair and moves files accordingly
func (a *App) HandleDuplicateDecision(matchID uint, decision string) error {
	// Get the match details from the database
	// We need to find the specific match by its ID in the potential_matches table
	// For now, let's implement a workaround by getting the match from the database directly

	// Get the database connection
	db := do.MustInvoke[*gorm.DB](do.DefaultInjector)

	// Find the potential match by looking for a record where either Target or Match equals the image ID
	var potentialMatch models.PotentialMatch
	if err := db.Where("target = ? OR match = ?", matchID, matchID).First(&potentialMatch).Error; err != nil {
		return fmt.Errorf("match not found: %w", err)
	}

	// Get the image files for both target and match
	var targetImage, matchImage models.ImageFile
	if err := db.First(&targetImage, potentialMatch.Target).Error; err != nil {
		return fmt.Errorf("target image not found: %w", err)
	}
	if err := db.First(&matchImage, potentialMatch.Match).Error; err != nil {
		return fmt.Errorf("match image not found: %w", err)
	}

	// Verify that the matchID corresponds to one of the images in this match
	if uint(matchID) != uint(potentialMatch.Target) && uint(matchID) != uint(potentialMatch.Match) {
		return fmt.Errorf("invalid match ID: %d", matchID)
	}

	// Determine which file to move based on decision and which image was clicked
	var fileToMove string
	var fileToKeep string
	var selectedImageID int64
	var movedImageID *int64

	switch decision {
	case "keep-original":
		// Keep the target image, move the match image
		fileToMove = matchImage.FilePath
		fileToKeep = targetImage.FilePath
		selectedImageID = int64(targetImage.ID)
		movedImageID = func() *int64 { id := int64(matchImage.ID); return &id }()
	case "keep-match":
		// Keep the match image, move the target image
		fileToMove = targetImage.FilePath
		fileToKeep = matchImage.FilePath
		selectedImageID = int64(matchImage.ID)
		movedImageID = func() *int64 { id := int64(targetImage.ID); return &id }()
	case "keep-both":
		// No files to move, just archive the match
		selectedImageID = 0 // No specific selection for keep-both
		movedImageID = nil
		// Record the decision and archive
		potentialMatch.SelectedImageID = nil
		potentialMatch.MovedImageID = nil
		potentialMatch.DecisionType = &decision
		now := time.Now()
		potentialMatch.DecisionMadeAt = &now
		potentialMatch.ArchivedAt = &now

		if err := db.Save(&potentialMatch).Error; err != nil {
			return fmt.Errorf("failed to save decision: %w", err)
		}

		return nil
	default:
		return fmt.Errorf("invalid decision: %s", decision)
	}

	// Create PhotoSquirrel-Duplicates folder in the source directory
	sourceDir := filepath.Dir(fileToKeep)
	duplicatesDir := filepath.Join(sourceDir, "PhotoSquirrel-Duplicates")

	// Create the PhotoSquirrel-Duplicates directory if it doesn't exist
	if err := os.MkdirAll(duplicatesDir, 0755); err != nil {
		return fmt.Errorf("failed to create PhotoSquirrel-Duplicates directory: %w", err)
	}

	// Generate new filename for the moved file
	originalName := filepath.Base(fileToMove)
	nameWithoutExt := strings.TrimSuffix(originalName, filepath.Ext(originalName))
	ext := filepath.Ext(fileToMove)

	// Create a unique filename to avoid conflicts
	newPath := filepath.Join(duplicatesDir, originalName)
	counter := 1
	for {
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			break
		}
		newPath = filepath.Join(duplicatesDir, fmt.Sprintf("%s_%d%s", nameWithoutExt, counter, ext))
		counter++
	}

	// Move the file
	if err := os.Rename(fileToMove, newPath); err != nil {
		return fmt.Errorf("failed to move file: %w", err)
	}

	// Update the moved image's file path and status in the database
	var movedImage models.ImageFile
	if err := db.First(&movedImage, *movedImageID).Error; err != nil {
		return fmt.Errorf("failed to find moved image: %w", err)
	}
	movedImage.FilePath = newPath
	movedImage.Status = "resolved"
	if err := db.Save(&movedImage).Error; err != nil {
		return fmt.Errorf("failed to update moved image: %w", err)
	}

	// Record the decision in the database
	potentialMatch.SelectedImageID = &selectedImageID
	potentialMatch.MovedImageID = movedImageID
	potentialMatch.DecisionType = &decision
	now := time.Now()
	potentialMatch.DecisionMadeAt = &now
	potentialMatch.ArchivedAt = &now

	fmt.Printf("Saving decision: ID=%d, Decision=%s, SelectedImageID=%d, MovedImageID=%d\n",
		potentialMatch.ID, decision, selectedImageID, *movedImageID)

	if err := db.Save(&potentialMatch).Error; err != nil {
		return fmt.Errorf("failed to save decision: %w", err)
	}

	fmt.Printf("Decision saved successfully\n")

	return nil
}
