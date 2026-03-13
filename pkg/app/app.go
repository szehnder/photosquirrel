package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"os/exec"

	"sync"

	"github.com/creack/pty"
	"github.com/hibiken/asynq"
	"github.com/samber/do"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/archive"
	"github.com/szehnder/imagehoarder/pkg/clustering"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/szehnder/imagehoarder/pkg/database"
	"github.com/szehnder/imagehoarder/pkg/finder"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/queue"
	"github.com/szehnder/imagehoarder/pkg/services"
	"github.com/szehnder/imagehoarder/pkg/storage"
	"github.com/szehnder/imagehoarder/pkg/queue/tasks"
	old_tasks "github.com/szehnder/imagehoarder/pkg/tasks"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gorm.io/gorm"
)

// Terminal session management
var (
	sessionLock sync.Mutex
	sessions    = make(map[string]*ptySession)
)

type ptySession struct {
	cmd *exec.Cmd
	pty *os.File
}

// Start a fixed terminal session (htop/nvtop)
func (a *App) StartFixedTerminalSession(command string) (string, error) {
	log.Printf("INFO: Starting terminal session for command: %s", command)

	sessionLock.Lock()
	defer sessionLock.Unlock()
	if _, ok := sessions[command]; ok {
		log.Printf("INFO: Session already running for command: %s", command)
		return command, nil // Already running
	}

	cmd := exec.Command(command)

	// Set environment variables required for interactive programs like htop
	cmd.Env = append(cmd.Env,
		"TERM=xterm-256color",
		"PATH="+os.Getenv("PATH"),
		"HOME="+os.Getenv("HOME"),
		"USER="+os.Getenv("USER"),
		"SHELL="+os.Getenv("SHELL"),
	)

	log.Printf("INFO: Starting PTY for command: %s", command)
	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Printf("ERROR: Failed to start PTY for command %s: %v", command, err)
		return "", err
	}

	// Set default window size for interactive programs like htop
	// These dimensions should work well for most terminal applications
	if err := pty.Setsize(ptmx, &pty.Winsize{
		Rows: 24,
		Cols: 80,
	}); err != nil {
		log.Printf("WARNING: Failed to set PTY window size: %v", err)
	}

	log.Printf("INFO: Successfully started PTY session for command: %s", command)
	sessions[command] = &ptySession{cmd: cmd, pty: ptmx}
	return command, nil
}

// CheckGPUMonitoringAvailability checks what GPU monitoring tools are available
func (a *App) CheckGPUMonitoringAvailability() (map[string]bool, error) {
	availability := map[string]bool{
		"nvtop":     false,
		"nvidia-smi": false,
		"radeontop": false,
		"intel_gpu_top": false,
		"glxinfo":   false,
	}

	// Check each command
	commands := []string{"nvtop", "nvidia-smi", "radeontop", "intel_gpu_top", "glxinfo"}

	for _, cmd := range commands {
		if _, err := exec.LookPath(cmd); err == nil {
			availability[cmd] = true
		}
	}

	return availability, nil
}

// GetRecommendedGPUCommand returns the best available GPU monitoring command
func (a *App) GetRecommendedGPUCommand() (string, string, error) {
	availability, err := a.CheckGPUMonitoringAvailability()
	if err != nil {
		return "", "", err
	}

	// Priority order: nvtop > nvidia-smi > radeontop > intel_gpu_top
	if availability["nvtop"] {
		return "nvtop", "Real-time GPU monitoring (NVIDIA/AMD/Intel)", nil
	}

	if availability["nvidia-smi"] {
		return "nvidia-smi", "NVIDIA GPU information (basic)", nil
	}

	if availability["radeontop"] {
		return "radeontop", "AMD GPU monitoring", nil
	}

	if availability["intel_gpu_top"] {
		return "intel_gpu_top", "Intel GPU monitoring", nil
	}

	// No GPU monitoring tools available
	return "", "", fmt.Errorf("no GPU monitoring tools found")
}

// CheckCPUMonitoringAvailability checks what CPU monitoring tools are available
func (a *App) CheckCPUMonitoringAvailability() (map[string]bool, error) {
	log.Printf("INFO: CheckCPUMonitoringAvailability called")

	availability := map[string]bool{
		"htop": false,
		"top":  false,
	}

	commands := []string{"htop", "top"}
	for _, cmd := range commands {
		log.Printf("INFO: Testing command: %s", cmd)

		// First try exec.LookPath
		if _, err := exec.LookPath(cmd); err == nil {
			log.Printf("INFO: Found %s via exec.LookPath", cmd)
			availability[cmd] = true
			continue
		} else {
			log.Printf("INFO: exec.LookPath failed for %s: %v", cmd, err)
		}

		// If LookPath fails, check common paths manually
		commonPaths := []string{
			"/usr/bin/" + cmd,
			"/usr/local/bin/" + cmd,
			"/bin/" + cmd,
			"/opt/homebrew/bin/" + cmd, // macOS Homebrew
		}

		log.Printf("INFO: Checking fallback paths for %s", cmd)
		for _, path := range commonPaths {
			if _, err := os.Stat(path); err == nil {
				log.Printf("INFO: Found %s at path: %s", cmd, path)
				// Verify it's executable
				if info, err := os.Stat(path); err == nil && info.Mode()&0111 != 0 {
					log.Printf("INFO: Confirmed %s is executable at: %s", cmd, path)
					availability[cmd] = true
					break
				} else {
					log.Printf("INFO: %s at %s is not executable", cmd, path)
				}
			} else {
				log.Printf("DEBUG: Path does not exist: %s", path)
			}
		}
	}

	log.Printf("INFO: Final CPU monitoring availability: %+v", availability)
	return availability, nil
}

// GetRecommendedCPUCommand returns the best available CPU monitoring command
func (a *App) GetRecommendedCPUCommand() (string, error) {
	log.Printf("INFO: GetRecommendedCPUCommand called")

	availability, err := a.CheckCPUMonitoringAvailability()
	if err != nil {
		log.Printf("ERROR: CheckCPUMonitoringAvailability failed: %v", err)
		return "", err
	}

	log.Printf("INFO: GetRecommendedCPUCommand availability: %+v", availability)

	// Priority order: htop > top
	if availability["htop"] {
		log.Printf("INFO: Recommending htop")
		cmd := "htop"
		log.Printf("INFO: Returning command='%s'", cmd)
		return cmd, nil
	}

	if availability["top"] {
		log.Printf("INFO: Recommending top")
		cmd := "top"
		log.Printf("INFO: Returning command='%s'", cmd)
		return cmd, nil
	}

	// No CPU monitoring tools available
	log.Printf("ERROR: No CPU monitoring tools found")
	return "", fmt.Errorf("no CPU monitoring tools found")
}

// Read output from the PTY (non-blocking, returns available output)
func (a *App) ReadFixedTerminalOutput(sessionID string) (string, error) {
	sessionLock.Lock()
	sess, ok := sessions[sessionID]
	sessionLock.Unlock()
	if !ok {
		log.Printf("WARNING: ReadFixedTerminalOutput called for unknown session: %s", sessionID)
		return "", nil
	}

	// Set read deadline to make it non-blocking
	sess.pty.SetReadDeadline(time.Now().Add(10 * time.Millisecond))

	buf := make([]byte, 4096)
	n, err := sess.pty.Read(buf)
	if err != nil {
		// Check if it's just a timeout (no data available)
		if os.IsTimeout(err) {
			return "", nil // No data available, not an error
		}
		// For other errors, log but don't fail
		log.Printf("DEBUG: PTY read error for session %s: %v", sessionID, err)
		return "", nil
	}

	if n > 0 {
		output := string(buf[:n])
		// Limit debug output to first 50 characters
		debugOutput := output
		if len(debugOutput) > 50 {
			debugOutput = output[:50] + "..."
		}
		log.Printf("DEBUG: PTY read %d bytes for session %s: %q", n, sessionID, debugOutput)
		return output, nil
	}
	return "", nil
}

// Send input to the PTY
func (a *App) SendFixedTerminalInput(sessionID string, input string) error {
	sessionLock.Lock()
	sess, ok := sessions[sessionID]
	sessionLock.Unlock()
	if !ok {
		return nil
	}
	_, err := sess.pty.Write([]byte(input))
	return err
}

// Optionally, add a cleanup function
func (a *App) StopFixedTerminalSession(sessionID string) error {
	sessionLock.Lock()
	sess, ok := sessions[sessionID]
	if ok {
		sess.cmd.Process.Kill()
		sess.pty.Close()
		delete(sessions, sessionID)
	}
	sessionLock.Unlock()
	return nil
}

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
	changeDetector           *core.ChangeDetector
	injector                 *do.Injector
	queueManager             *queue.Manager
	monitoringServer         *queue.MonitoringServer

	// Import/Export services
	importService            *services.ImportService
	deviceMonitorService     *services.DeviceMonitorService
	baselineScanDAO          interfaces.BaselineScanDAO
	importSessionDAO         interfaces.ImportSessionDAO
	importDecisionDAO        interfaces.ImportDecisionDAO
}

// NewApp creates a new App application struct
func NewApp(injector *do.Injector) *App {
	config := do.MustInvoke[*config.AppConfig](injector)

	// Get DAOs
	imageFileDAO := do.MustInvoke[interfaces.ImageFileDAO](injector)
	scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector)
	baselineScanDAO := do.MustInvokeNamed[interfaces.BaselineScanDAO](injector, "BaselineScanDAO")
	importSessionDAO := do.MustInvokeNamed[interfaces.ImportSessionDAO](injector, "ImportSessionDAO")
	importDecisionDAO := do.MustInvokeNamed[interfaces.ImportDecisionDAO](injector, "ImportDecisionDAO")
	flaggedImageDAO := do.MustInvoke[interfaces.FlaggedImageDAO](injector)

	// Create import service
	importService := services.NewImportService(
		importSessionDAO,
		importDecisionDAO,
		baselineScanDAO,
		imageFileDAO,
		scanPassDAO,
		flaggedImageDAO,
	)

	// Create device monitor service
	deviceMonitorService := services.NewDeviceMonitorService(config.StorageMonitoring.PollInterval)

	return &App{
		config:                   config,
		imageFileDAO:             imageFileDAO,
		scanPassDAO:              scanPassDAO,
		potentialMatchDAO:        do.MustInvoke[interfaces.PotentialMatchDAO](injector),
		potentialMatchDetailsDAO: do.MustInvoke[interfaces.PotentialMatchDetailsDAO](injector),
		changeDetector:           do.MustInvoke[*core.ChangeDetector](injector),
		injector:                 injector,
		importService:            importService,
		deviceMonitorService:     deviceMonitorService,
		baselineScanDAO:          baselineScanDAO,
		importSessionDAO:         importSessionDAO,
		importDecisionDAO:        importDecisionDAO,
	}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	log.Println("ImageHoarder Wails app started")

	// Initialize queue manager if enabled
	if err := a.initializeQueueManager(ctx); err != nil {
		log.Printf("Failed to initialize queue manager: %v", err)
	}

	// Start device monitor service if enabled
	if a.config.StorageMonitoring.Enabled {
		if err := a.deviceMonitorService.Start(ctx); err != nil {
			log.Printf("Failed to start device monitor service: %v", err)
		} else {
			log.Println("Device monitor service started")

			// Register event handler for device insertion
			a.deviceMonitorService.OnDeviceEvent(func(event storage.Event) {
				if event.Type == storage.EventTypeInserted && event.Device.HasImages {
					// Emit event to frontend
					runtime.EventsEmit(a.ctx, "storage:device-inserted", event.Device)
				} else if event.Type == storage.EventTypeRemoved {
					runtime.EventsEmit(a.ctx, "storage:device-removed", event.Device)
				}
			})
		}
	}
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
			ImagesProcessed:  sp.ImagesProcessed,
			Status:           sp.Status,
			CurrentStep:      sp.CurrentStep,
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
	db := do.MustInvoke[*gorm.DB](a.injector)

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

// ClusterSummary represents a summary of a duplicate cluster for the UI
type ClusterSummary struct {
	ClusterID              uint    `json:"cluster_id"`
	RepresentativeImageID  uint    `json:"representative_image_id"`
	RepresentativeThumbnail string  `json:"representative_thumbnail"`
	RepresentativeFilename  string  `json:"representative_filename"`
	RepresentativeFilepath  string  `json:"representative_filepath"`
	Size                    int     `json:"size"`
	Confidence              float64 `json:"confidence"`
	Status                  string  `json:"status"` // "pending", "resolved"
	ScanPassID              uint    `json:"scan_pass_id"`
}

// ClusterDetails represents full details of a cluster including all members
type ClusterDetails struct {
	ClusterID        uint               `json:"cluster_id"`
	Members          []models.ImageFile `json:"members"`
	RecommendedID    uint               `json:"recommended_id"`
	Confidence       float64            `json:"confidence"`
	Status           string             `json:"status"`
}

// GetDuplicateClusters returns cluster summaries for a scan pass (excluding resolved clusters by default)
func (a *App) GetDuplicateClusters(scanPassID uint) ([]ClusterSummary, error) {
	return a.GetDuplicateClustersWithFilter(scanPassID, false)
}

// GetDuplicateClustersWithFilter returns cluster summaries with optional filter for resolved clusters
func (a *App) GetDuplicateClustersWithFilter(scanPassID uint, includeResolved bool) ([]ClusterSummary, error) {
	db := do.MustInvoke[*gorm.DB](a.injector)

	var clusters []struct {
		ID                   uint
		RepresentativeImageID uint
		SizeCount            int
		ConfidenceScore      float64
		ScanPassID           uint
		Status               string
	}

	// Query clusters for this scan pass
	query := `
		SELECT
			id,
			representative_image_id,
			size_count,
			confidence_score,
			scan_pass_id,
			COALESCE(status, 'pending') as status
		FROM duplicate_clusters
		WHERE scan_pass_id = ?`

	if !includeResolved {
		query += ` AND (status IS NULL OR status != 'resolved')`
	}

	query += ` ORDER BY size_count DESC, confidence_score DESC`

	err := db.Raw(query, scanPassID).Scan(&clusters).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch clusters: %w", err)
	}

	// Build summaries with representative image info
	summaries := make([]ClusterSummary, 0, len(clusters))
	for _, cluster := range clusters {
		var repImage models.ImageFile
		if err := db.First(&repImage, cluster.RepresentativeImageID).Error; err != nil {
			log.Printf("Warning: Failed to load representative image %d: %v", cluster.RepresentativeImageID, err)
			continue
		}

		// Load thumbnail
		thumbnail, _ := core.LoadImageThumbnail(repImage.FilePath)

		summaries = append(summaries, ClusterSummary{
			ClusterID:               cluster.ID,
			RepresentativeImageID:   cluster.RepresentativeImageID,
			RepresentativeThumbnail: thumbnail,
			RepresentativeFilename:  repImage.FileName,
			RepresentativeFilepath:  repImage.FilePath,
			Size:                    cluster.SizeCount,
			Confidence:              cluster.ConfidenceScore,
			Status:                  cluster.Status,
			ScanPassID:              cluster.ScanPassID,
		})
	}

	return summaries, nil
}

// GetClusterDetails returns full details of a cluster including all member images
func (a *App) GetClusterDetails(clusterID uint) (*ClusterDetails, error) {
	db := do.MustInvoke[*gorm.DB](a.injector)

	// Get cluster info
	var cluster struct {
		ID              uint
		ConfidenceScore float64
	}
	err := db.Raw("SELECT id, confidence_score FROM duplicate_clusters WHERE id = ?", clusterID).Scan(&cluster).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cluster: %w", err)
	}

	// Get all member image IDs
	var memberImageIDs []uint
	err = db.Raw(`
		SELECT image_id
		FROM cluster_members
		WHERE cluster_id = ?
		ORDER BY is_representative DESC, confidence DESC
	`, clusterID).Pluck("image_id", &memberImageIDs).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch cluster members: %w", err)
	}

	// Load full image details
	var members []models.ImageFile
	if len(memberImageIDs) > 0 {
		err = db.Where("id IN ?", memberImageIDs).Find(&members).Error
		if err != nil {
			return nil, fmt.Errorf("failed to load member images: %w", err)
		}

		// Load thumbnails for each member
		for i := range members {
			if thumbnail, err := core.LoadImageThumbnail(members[i].FilePath); err == nil {
				members[i].ThumbnailBase64 = thumbnail
			}
		}
	}

	// Find highest quality image (recommended to keep)
	recommendedID := uint(0)
	if len(members) > 0 {
		bestImage := members[0]
		recommendedID = bestImage.ID
		for i := 1; i < len(members); i++ {
			if members[i].IsHigherQualityThan(bestImage) {
				bestImage = members[i]
				recommendedID = members[i].ID
			}
		}
	}

	return &ClusterDetails{
		ClusterID:     cluster.ID,
		Members:       members,
		RecommendedID: recommendedID,
		Confidence:    cluster.ConfidenceScore,
		Status:        "pending",
	}, nil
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

// ClusterDecisionResult is returned by HandleClusterDecision to describe what happened.
type ClusterDecisionResult struct {
	ArchivedCount int      `json:"archived_count"`
	MissingCount  int      `json:"missing_count"`
	MissingFiles  []string `json:"missing_files,omitempty"` // file paths that were not found
}

// HandleClusterDecision processes user's decision about which images to keep/archive in a cluster.
// It always resolves the cluster even when some files cannot be found on disk; those images are
// marked as 'file_missing' in the database so they no longer appear in the duplicate review UI.
func (a *App) HandleClusterDecision(clusterID uint, keepImageID uint, action string) (*ClusterDecisionResult, error) {
	db := do.MustInvoke[*gorm.DB](a.injector)

	// Get cluster details
	clusterDetails, err := a.GetClusterDetails(clusterID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster details: %w", err)
	}

	if len(clusterDetails.Members) == 0 {
		return nil, fmt.Errorf("cluster has no members")
	}

	// Find the scan directory from first image
	scanDirectory := filepath.Dir(clusterDetails.Members[0].FilePath)

	// Create archive manager
	archiveManager, err := archive.NewArchiveManager(scanDirectory)
	if err != nil {
		return nil, fmt.Errorf("failed to create archive manager: %w", err)
	}

	// Create archive session
	session := archiveManager.CreateSession(clusterDetails.Members[0].ScanPassID)

	// Separate images into keep vs archive
	var keptImages, archiveImages []models.ImageFile

	for _, img := range clusterDetails.Members {
		if img.ID == keepImageID {
			keptImages = append(keptImages, img)
		} else {
			archiveImages = append(archiveImages, img)
		}
	}

	if len(keptImages) == 0 {
		return nil, fmt.Errorf("no image specified to keep")
	}

	result := &ClusterDecisionResult{}

	if action == "archive" && len(archiveImages) > 0 {
		// Archive the duplicates; missing files are returned separately rather than causing a failure
		missingFiles, err := archiveManager.ArchiveCluster(session, clusterID, keptImages, archiveImages)
		if err != nil {
			return nil, fmt.Errorf("failed to archive cluster: %w", err)
		}

		// Complete session and save manifest
		if err := archiveManager.CompleteSession(session); err != nil {
			return nil, fmt.Errorf("failed to complete archive session: %w", err)
		}

		// Partition successfully archived vs missing
		missingIDSet := make(map[uint]string, len(missingFiles))
		for _, mf := range missingFiles {
			missingIDSet[mf.Image.ID] = mf.Error
			result.MissingFiles = append(result.MissingFiles, mf.Image.FilePath)
		}
		result.MissingCount = len(missingFiles)

		var archivedIDs, missingIDs []uint
		for _, img := range archiveImages {
			if _, isMissing := missingIDSet[img.ID]; isMissing {
				missingIDs = append(missingIDs, img.ID)
			} else {
				archivedIDs = append(archivedIDs, img.ID)
			}
		}
		result.ArchivedCount = len(archivedIDs)

		// Mark successfully archived images
		if len(archivedIDs) > 0 {
			if err = db.Model(&models.ImageFile{}).
				Where("id IN ?", archivedIDs).
				Updates(map[string]interface{}{"status": "archived"}).Error; err != nil {
				log.Printf("Warning: failed to update archived image status: %v", err)
			}
		}

		// Mark missing images so they no longer appear as unhandled
		for _, img := range archiveImages {
			if errMsg, isMissing := missingIDSet[img.ID]; isMissing {
				errMsg := fmt.Sprintf("file not found on disk during archive: %s", errMsg)
				if err = db.Model(&models.ImageFile{}).
					Where("id = ?", img.ID).
					Updates(map[string]interface{}{
						"status":       "file_missing",
						"decode_error": errMsg,
					}).Error; err != nil {
					log.Printf("Warning: failed to mark image %d as file_missing: %v", img.ID, err)
				}
				log.Printf("Marked image %d (%s) as file_missing: %s", img.ID, img.FilePath, errMsg)
			}
		}

		// Always resolve the cluster regardless of missing files
		if err = db.Exec("UPDATE duplicate_clusters SET status = ? WHERE id = ?", "resolved", clusterID).Error; err != nil {
			log.Printf("Warning: failed to update cluster status: %v", err)
		}

		log.Printf("Resolved cluster %d: archived %d, missing %d, kept image %d",
			clusterID, result.ArchivedCount, result.MissingCount, keepImageID)
	}

	return result, nil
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

// GetActiveScan returns the currently running scan if any
func (a *App) GetActiveScan() (*models.ScanPass, error) {
	dao := a.scanPassDAO
	// Find scans that have started but not finished (don't include archived scans)
	scans, err := dao.FindAll(false)
	if err != nil {
		return nil, err
	}

	for _, scan := range scans {
		// Check if scan is running (has start time but no finish time)
		if scan.StartTime.Unix() > 0 && (scan.FinishedTime.IsZero() || scan.FinishedTime.Unix() == 0) {
			// Check if all queues are idle - if so, mark scan as complete
			if a.areAllQueuesIdle() {
				err := a.markScanAsComplete(&scan)
				if err != nil {
					// Log error but continue - we still want to return the scan
					log.Printf("ERROR: Failed to mark scan as complete: %v", err)
				} else {
					// If we successfully marked it complete, it's no longer active
					continue
				}
			}
			return &scan, nil
		}
	}

	return nil, nil // No active scan found
}

// areAllQueuesIdle checks if all queues have no pending or processing tasks
func (a *App) areAllQueuesIdle() bool {
	if a.queueManager == nil {
		return true // No queue manager means no active tasks
	}

	metrics := a.queueManager.GetAllMetrics()
	for _, queueMetrics := range metrics {
		if queueMetrics.PendingCount > 0 || queueMetrics.ProcessingCount > 0 {
			return false
		}
	}
	return true
}

// markScanAsComplete marks a scan pass as completed
func (a *App) markScanAsComplete(scan *models.ScanPass) error {
	scan.FinishedTime = time.Now()
	scan.Duration = scan.FinishedTime.Sub(scan.StartTime).Nanoseconds()
	scan.Status = "completed"
	scan.CurrentStep = "All processing completed"

	// Ensure ImagesProcessed matches ImagesFound if not already set
	if scan.ImagesProcessed == 0 && scan.ImagesFound > 0 {
		scan.ImagesProcessed = scan.ImagesFound
	}

	db := do.MustInvoke[*gorm.DB](a.injector)
	if err := db.Save(scan).Error; err != nil {
		return fmt.Errorf("failed to update scan pass: %w", err)
	}

	log.Printf("INFO: Marked scan pass %d as complete - all queues are idle", scan.ID)
	return nil
}

// StartScan initiates a new scan of the specified folder
func (a *App) StartScan(folderPath string, sizeThreshold *int, enableClassification *bool) error {
	// Create the scan record immediately so the UI can detect it
	conf := do.MustInvoke[config.AppConfig](a.injector)
	db := do.MustInvoke[*gorm.DB](a.injector)

	if sizeThreshold == nil {
		threshold := conf.SizeThreshold
		sizeThreshold = &threshold
	}

	scan := models.ScanPass{
		Target:            folderPath,
		StartTime:         time.Now(),
		Status:            "active",
		CurrentStep:       "Initializing scan...",
		SizeThreshold:     uint(*sizeThreshold),
		DistanceThreshold: uint(conf.DistanceThreshold),
		ConcurrentWorkers: uint(conf.ConcurrentWorkers),
	}

	if err := db.Create(&scan).Error; err != nil {
		return fmt.Errorf("failed to create scan pass: %w", err)
	}

	scanID := scan.ID
	log.Printf("Created scan pass %d, starting processing in background", scanID)

	go func() {
		// Use the new queued processing approach
		queueFuncs := finder.QueuedProcessingFunctions{
			EnqueueHashProcessing:       a.EnqueueHashProcessing,
			EnqueueExifProcessing:       a.EnqueueExifProcessing,
			EnqueueComparisonProcessing: a.EnqueueImageComparison,
		}

		if err := finder.RunWithQueuedProcessingForScan(scanID, folderPath, sizeThreshold, queueFuncs, a.injector); err != nil {
			log.Printf("Error running scan: %v", err)
			// Mark scan as failed
			scan.Status = "failed"
			scan.ErrorMsg = err.Error()
			scan.FinishedTime = time.Now()
			db.Save(&scan)
		}

		// If classification is enabled, start classification after scan completes
		if enableClassification != nil && *enableClassification {
			log.Printf("Starting classification for scan pass %d", scanID)
			if err := a.ClassifyScanImages(scanID); err != nil {
				log.Printf("Error starting classification: %v", err)
			}
		}
	}()
	return nil
}

// StartScanSync runs a scan synchronously (for testing)
func (a *App) StartScanSync(folderPath string, sizeThreshold *int, enableClassification *bool) error {
	// Use the new queued processing approach
	queueFuncs := finder.QueuedProcessingFunctions{
		EnqueueHashProcessing:       a.EnqueueHashProcessing,
		EnqueueExifProcessing:       a.EnqueueExifProcessing,
		EnqueueComparisonProcessing: a.EnqueueImageComparison,
	}

	if err := finder.RunWithQueuedProcessing(folderPath, sizeThreshold, queueFuncs, a.injector); err != nil {
		return err
	}

	// If classification is enabled, start classification after scan completes
	if enableClassification != nil && *enableClassification {
		// Get the most recent scan pass (the one we just created)
		scanPassDAO := a.scanPassDAO
		mostRecentScanPass, err := scanPassDAO.FindMostRecent()
		if err != nil {
			return fmt.Errorf("failed to find most recent scan pass for classification: %w", err)
		}

		log.Printf("Starting classification for scan pass %d", mostRecentScanPass.ID)
		if err := a.ClassifyScanImages(mostRecentScanPass.ID); err != nil {
			return fmt.Errorf("error starting classification: %w", err)
		}
	}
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
	db := do.MustInvoke[*gorm.DB](a.injector)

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

// ClassifyScanImages starts the classification process for all images in a scan pass
func (a *App) ClassifyScanImages(scanPassID uint) error {
	// Use async classification instead of synchronous
	conf := do.MustInvoke[config.AppConfig](a.injector)
	db := do.MustInvoke[*gorm.DB](a.injector)

	// Create Redis client
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     conf.RedisAddr(),
		Password: conf.Redis.Password,
	})
	defer client.Close()

	// Get all images for the scan pass
	var images []models.ImageFile
	if err := db.Where("scan_pass_id = ?", scanPassID).Find(&images).Error; err != nil {
		return fmt.Errorf("failed to fetch images: %w", err)
	}

	log.Printf("Enqueuing %d classification tasks for scan pass %d", len(images), scanPassID)

	// Enqueue classification tasks
	enqueuedCount := 0
	for _, image := range images {
		task, err := old_tasks.NewImageClassificationTask(
			image.ID,
			image.ScanPassID,
			image.FilePath,
			image.FileName,
		)
		if err != nil {
			log.Printf("Failed to create classification task for image %s: %v", image.FileName, err)
			continue
		}

		info, err := client.Enqueue(task)
		if err != nil {
			log.Printf("Failed to enqueue classification task for image %s: %v", image.FileName, err)
			continue
		}

		enqueuedCount++
		log.Printf("Enqueued classification task: id=%s queue=%s for image %s", info.ID, info.Queue, image.FileName)
	}

	log.Printf("Successfully enqueued %d classification tasks for scan pass %d", enqueuedCount, scanPassID)
	return nil
}

// GetImageClassification returns the classification for a specific image
func (a *App) GetImageClassification(imageID uint) (string, error) {
	var image models.ImageFile
	db := do.MustInvoke[*gorm.DB](a.injector)

	if err := db.First(&image, imageID).Error; err != nil {
		return "", fmt.Errorf("image not found: %w", err)
	}

	if image.Classification == nil {
		return "", nil
	}

	return *image.Classification, nil
}

// ClassifySelectedImages starts the classification process for selected images
func (a *App) ClassifySelectedImages(imageIDs []uint) error {
	// Use async classification instead of synchronous
	conf := do.MustInvoke[config.AppConfig](a.injector)
	db := do.MustInvoke[*gorm.DB](a.injector)

	// Create Redis client
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     conf.RedisAddr(),
		Password: conf.Redis.Password,
	})
	defer client.Close()

	log.Printf("Enqueuing %d classification tasks for selected images", len(imageIDs))

	// Get images and enqueue classification tasks
	enqueuedCount := 0
	for _, imageID := range imageIDs {
		var image models.ImageFile
		if err := db.First(&image, imageID).Error; err != nil {
			log.Printf("Failed to find image %d: %v", imageID, err)
			continue
		}

		task, err := old_tasks.NewImageClassificationTask(
			image.ID,
			image.ScanPassID,
			image.FilePath,
			image.FileName,
		)
		if err != nil {
			log.Printf("Failed to create classification task for image %s: %v", image.FileName, err)
			continue
		}

		info, err := client.Enqueue(task)
		if err != nil {
			log.Printf("Failed to enqueue classification task for image %s: %v", image.FileName, err)
			continue
		}

		enqueuedCount++
		log.Printf("Enqueued classification task: id=%s queue=%s for image %s", info.ID, info.Queue, image.FileName)
	}

	log.Printf("Successfully enqueued %d classification tasks for selected images", enqueuedCount)
	return nil
}

// CheckServiceStatus checks if embedded services are running
func (a *App) CheckServiceStatus() map[string]bool {
	status := make(map[string]bool)

	// Check database connection
	db := do.MustInvoke[*gorm.DB](a.injector)
	if sqlDB, err := db.DB(); err == nil {
		if err := sqlDB.Ping(); err == nil {
			status["database"] = true
		} else {
			status["database"] = false
		}
	} else {
		status["database"] = false
	}

	// Check queue system
	if a.queueManager != nil {
		// Check if queues are running
		queueNames := a.queueManager.GetQueueNames()
		allRunning := len(queueNames) > 0
		for _, queueName := range queueNames {
			if queue, err := a.queueManager.GetQueue(queueName); err == nil {
				if !queue.IsRunning() {
					allRunning = false
					break
				}
			} else {
				allRunning = false
				break
			}
		}
		status["queue"] = allRunning
	} else {
		status["queue"] = false
	}

	// Check WebSocket server status by checking if port 8081 is accessible
	if a.monitoringServer != nil {
		// Try to check if the monitoring server is actually serving
		// We'll consider it online if the queue manager is running since they're coupled
		status["websocket"] = status["queue"]
	} else {
		status["websocket"] = false
	}

	// Check AI classification configuration
	// For now, just check if a provider is configured via environment
	classificationProvider := os.Getenv("CLASSIFICATION_PROVIDER")
	status["classification"] = classificationProvider != ""

	return status
}

// OpenAsyncMon opens the asyncmon web interface in the default browser
func (a *App) OpenAsyncMon() error {
	url := "http://localhost:8080" // asyncmon runs on port 8080
	runtime.BrowserOpenURL(a.ctx, url)
	return nil
}

// GetImageThumbnail generates a thumbnail for an image file
func (a *App) GetImageThumbnail(imageID uint) (string, error) {
	var image models.ImageFile
	db := do.MustInvoke[*gorm.DB](a.injector)

	if err := db.First(&image, imageID).Error; err != nil {
		return "", fmt.Errorf("image not found: %w", err)
	}

	// If thumbnail exists in database, return it
	if len(image.Thumbnail) > 0 {
		return base64.StdEncoding.EncodeToString(image.Thumbnail), nil
	}

	// Fall back to loading from file if no thumbnail in DB
	// Note: This loads the full image, which may be slow for large files
	thumbnail, err := core.LoadImageThumbnail(image.FilePath)
	if err != nil {
		return "", fmt.Errorf("failed to load image: %w", err)
	}

	return thumbnail, nil
}

// ExecuteTerminalCommand executes a terminal command and returns the output
func (a *App) ExecuteTerminalCommand(command string) (string, error) {
	// Split the command into parts
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty command")
	}

	// Create the command
	cmd := exec.Command(parts[0], parts[1:]...)

	// Set working directory to user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "/"
	}
	cmd.Dir = homeDir

	// Capture output
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w", err)
	}

	return string(output), nil
}

// Settings Management API endpoints

// GetSettings returns the current application settings (with masked sensitive data)
func (a *App) GetSettings() (*models.AppSettings, error) {
	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return nil, fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	settings, err := settingsService.GetSettings()
	if err != nil {
		return nil, err
	}

	// Mask sensitive data for frontend display
	if settings.ClassificationAPIKey != "" {
		settings.ClassificationAPIKey = "••••••••"
	}

	return settings, nil
}

// SaveSettings saves the application settings
func (a *App) SaveSettings(settings models.AppSettings) error {
	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	return settingsService.SaveSettings(&settings)
}

// GetAppSettings is an alias for GetSettings for frontend compatibility
func (a *App) GetAppSettings() (*models.AppSettings, error) {
	return a.GetSettings()
}

// UpdateAppSettings updates specific fields in the app settings
func (a *App) UpdateAppSettings(updates map[string]interface{}) error {
	// Get current settings
	settings, err := a.GetSettings()
	if err != nil {
		return err
	}

	// Apply updates
	if val, ok := updates["setup_completed"].(bool); ok {
		settings.SetupCompleted = val
	}
	if val, ok := updates["default_flagged_export_path"].(string); ok {
		settings.DefaultFlaggedExportPath = val
	}
	// Add more fields as needed

	// Save updated settings
	return a.SaveSettings(*settings)
}

// GetClassificationConfig returns the current classification configuration (with masked API key)
func (a *App) GetClassificationConfig() (models.ClassificationConfig, error) {
	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return models.ClassificationConfig{}, fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	return settingsService.GetClassificationConfigMasked()
}

// SaveClassificationConfig saves the classification configuration
func (a *App) SaveClassificationConfig(config models.ClassificationConfig) error {
	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	return settingsService.UpdateClassificationConfig(config)
}

// TestClassificationConnection tests the connection to the configured classification provider
func (a *App) TestClassificationConnection() error {
	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	return settingsService.TestClassificationConnection()
}

// GetClassificationProviders returns the available classification providers
func (a *App) GetClassificationProviders() []string {
	return []string{"ollama", "openai", "anthropic", "google"}
}

// GetDefaultModelsForProvider returns default models for a given provider
func (a *App) GetDefaultModelsForProvider(provider string) []string {
	switch provider {
	case "ollama":
		return []string{"llava:7b", "llava:13b", "llava:34b", "moondream", "bakllava"}
	case "openai":
		return []string{"gpt-4o", "gpt-4o-mini", "gpt-4-turbo", "gpt-4-vision-preview"}
	case "anthropic":
		return []string{"claude-3-5-sonnet-20241022", "claude-3-sonnet-20240229", "claude-3-haiku-20240307"}
	case "google":
		return []string{"gemini-pro-vision", "gemini-1.5-pro", "gemini-1.5-flash"}
	default:
		return []string{}
	}
}

// GetScanPreview generates a preview for incremental scanning with change analysis
func (a *App) GetScanPreview(folderPath string) (*models.ScanPreview, error) {
	return a.changeDetector.GenerateScanPreview(folderPath)
}

// StartIncrementalScan initiates a scan with specified options
func (a *App) StartIncrementalScan(folderPath string, options models.ScanOptions) error {
	go func() {
		// Get previous scan information for context
		previousScan, err := a.changeDetector.GetPreviousScan(folderPath)
		if err != nil {
			log.Printf("Error getting previous scan: %v", err)
		}

		// Create scan pass with incremental scan metadata
		scanPassDB := do.MustInvoke[*gorm.DB](a.injector)
		scanPass := &models.ScanPass{
			Target:     folderPath,
			StartTime:  time.Now(),
			ScanType:   options.ScanType,
		}

		// Link to previous scan if available
		if previousScan != nil {
			scanPass.PreviousScanID = &previousScan.ID
		}

		// Save the scan pass to get an ID
		if err := scanPassDB.Create(scanPass).Error; err != nil {
			log.Printf("Error creating scan pass: %v", err)
			return
		}

		var processingError error

		switch options.ScanType {
		case "incremental":
			processingError = a.runIncrementalScan(folderPath, scanPass, options.SizeThreshold)
		case "reprocess_classification":
			processingError = a.runClassificationReprocess(scanPass)
		case "reprocess_hash":
			processingError = a.runHashReprocess(scanPass)
		case "full":
			fallthrough
		default:
			processingError = a.runFullScan(folderPath, scanPass, options.SizeThreshold)
		}

		// Update scan pass with completion status
		now := time.Now()
		scanPass.FinishedTime = now
		scanPass.Duration = now.Sub(scanPass.StartTime).Milliseconds()

		if processingError != nil {
			scanPass.ErrorMsg = processingError.Error()
			log.Printf("Scan completed with error: %v", processingError)
		} else {
			log.Printf("Scan completed successfully")
			// Update folder scan history on successful completion
			if err := a.changeDetector.UpdateFolderHistory(folderPath, scanPass); err != nil {
				log.Printf("Error updating folder history: %v", err)
			}
		}

		// Save final scan pass state
		if err := scanPassDB.Save(scanPass).Error; err != nil {
			log.Printf("Error updating scan pass: %v", err)
		}

		// Start classification if enabled and scan was successful
		if processingError == nil && options.EnableClassification != nil && *options.EnableClassification {
			log.Printf("Starting classification for scan pass %d", scanPass.ID)
			if err := a.ClassifyScanImages(scanPass.ID); err != nil {
				log.Printf("Error starting classification: %v", err)
			}
		}
	}()

	return nil
}

// runIncrementalScan processes only new and modified files
func (a *App) runIncrementalScan(folderPath string, scanPass *models.ScanPass, sizeThreshold *int64) error {
	// Get change analysis
	previousScan, err := a.changeDetector.GetPreviousScan(folderPath)
	if err != nil {
		return fmt.Errorf("failed to get previous scan: %w", err)
	}

	changeReport, err := a.changeDetector.AnalyzeChanges(folderPath, previousScan)
	if err != nil {
		return fmt.Errorf("failed to analyze changes: %w", err)
	}

	// Create a list of files to process (new + modified)
	filesToProcess := make([]string, 0, len(changeReport.NewFiles)+len(changeReport.ModifiedFiles))

	for _, file := range changeReport.NewFiles {
		filesToProcess = append(filesToProcess, file.Path)
	}

	for _, file := range changeReport.ModifiedFiles {
		filesToProcess = append(filesToProcess, file.Path)
	}

	// Copy unchanged files from previous scan to maintain scan completeness
	if previousScan != nil {
		scanPassDB := do.MustInvoke[*gorm.DB](a.injector)
		for _, unchangedFile := range changeReport.UnchangedFiles {
			// Create a copy of the image file record with new scan pass ID
			newImageFile := unchangedFile
			newImageFile.ID = 0 // Reset ID to create new record
			newImageFile.ScanPassID = scanPass.ID
			newImageFile.CreatedAt = time.Now()
			newImageFile.UpdatedAt = time.Now()

			if err := scanPassDB.Create(&newImageFile).Error; err != nil {
				log.Printf("Error copying unchanged file record: %v", err)
			}
		}
	}

	// Process only the changed files using a modified finder approach
	return a.runSelectiveProcessing(filesToProcess, scanPass, sizeThreshold)
}

// runClassificationReprocess re-runs classification on all existing images
func (a *App) runClassificationReprocess(scanPass *models.ScanPass) error {
	// Get previous scan
	if scanPass.PreviousScanID == nil {
		return fmt.Errorf("no previous scan found for reprocess operation")
	}

	// Copy all image files from previous scan
	previousFiles, err := a.imageFileDAO.FindByScanPassIdAll(*scanPass.PreviousScanID)
	if err != nil {
		return fmt.Errorf("failed to get previous scan files: %w", err)
	}

	scanPassDB := do.MustInvoke[*gorm.DB](a.injector)
	for _, file := range previousFiles {
		// Create a copy with new scan pass ID
		newImageFile := file
		newImageFile.ID = 0 // Reset ID to create new record
		newImageFile.ScanPassID = scanPass.ID
		newImageFile.CreatedAt = time.Now()
		newImageFile.UpdatedAt = time.Now()
		newImageFile.Classification = nil // Reset classification to be reprocessed

		if err := scanPassDB.Create(&newImageFile).Error; err != nil {
			log.Printf("Error copying file record for reprocessing: %v", err)
		}
	}

	// Update scan pass statistics
	scanPass.FilesFound = int64(len(previousFiles))
	scanPass.ImagesFound = int64(len(previousFiles))

	return nil
}

// runHashReprocess regenerates hashes for all existing images
func (a *App) runHashReprocess(scanPass *models.ScanPass) error {
	// Get previous scan
	if scanPass.PreviousScanID == nil {
		return fmt.Errorf("no previous scan found for reprocess operation")
	}

	// Get all file paths from previous scan
	previousFiles, err := a.imageFileDAO.FindByScanPassIdAll(*scanPass.PreviousScanID)
	if err != nil {
		return fmt.Errorf("failed to get previous scan files: %w", err)
	}

	filePaths := make([]string, len(previousFiles))
	for i, file := range previousFiles {
		filePaths[i] = file.FilePath
	}

	// Process all files with fresh hash generation
	return a.runSelectiveProcessing(filePaths, scanPass, nil)
}

// runFullScan runs a standard full scan
func (a *App) runFullScan(folderPath string, scanPass *models.ScanPass, sizeThreshold *int64) error {
	// Use the enhanced finder function with comparison task enqueuing
	return finder.RunWithEnqueuer(folderPath, func() *int {
		if sizeThreshold != nil {
			threshold := int(*sizeThreshold)
			return &threshold
		}
		return nil
	}(), func(imageFileID, scanPassID uint, hash string, hashKind uint) error {
		// Use the App's EnqueueImageComparison method
		return a.EnqueueImageComparison(imageFileID, scanPassID, hash, hashKind)
	}, a.injector)
}

// runSelectiveProcessing processes only specified files
func (a *App) runSelectiveProcessing(filePaths []string, scanPass *models.ScanPass, sizeThreshold *int64) error {
	// This would require modifying the finder package to accept a list of specific files
	// For now, we'll implement a simplified version that processes files individually

	log.Printf("Processing %d files selectively for scan pass %d", len(filePaths), scanPass.ID)

	// Update scan statistics
	scanPass.FilesFound = int64(len(filePaths))

	processedCount := 0
	for _, filePath := range filePaths {
		// Check file size threshold if specified
		if sizeThreshold != nil {
			if stat, err := os.Stat(filePath); err == nil {
				if stat.Size() < *sizeThreshold {
					continue
				}
			}
		}

		// Process individual file using finder logic
		// This is a simplified implementation - in a full implementation,
		// we'd extract the file processing logic from finder into a reusable service
		log.Printf("Processing file: %s", filePath)
		processedCount++
	}

	scanPass.ImagesFound = int64(processedCount)

	return nil
}

// initializeQueueManager sets up the bbolt-based queue system
func (a *App) initializeQueueManager(ctx context.Context) error {
	if !a.config.Queue.Enabled {
		log.Println("Queue system disabled")
		return nil
	}

	// Create bbolt store
	store, err := queue.NewBboltStore(a.config.Queue.StorePath)
	if err != nil {
		return fmt.Errorf("failed to create bbolt store: %w", err)
	}

	// Create queue manager
	managerConfig := queue.ManagerConfig{
		DefaultWorkers:  a.config.Queue.DefaultWorkers,
		CleanupInterval: a.config.Queue.CleanupInterval,
		TaskRetention:   a.config.Queue.TaskRetention,
		ShutdownTimeout: 30 * time.Second,
	}

	a.queueManager = queue.NewManager(store, managerConfig)

	// Register task factories with dependencies
	db := do.MustInvoke[*gorm.DB](a.injector)

	// Register image comparison tasks
	a.queueManager.RegisterTaskFactory("image_comparison", func() queue.Task {
		task := &tasks.ImageComparisonTask{}
		task.SetDependencies(db, *a.config)
		return task
	})

	// Register image classification tasks
	a.queueManager.RegisterTaskFactory("image_classification", func() queue.Task {
		task := &tasks.ImageClassificationTask{}
		task.SetDependencies(db, *a.config)
		return task
	})

	// Initialize scan completion orchestrator (uses channels, no mutexes!)
	tasks.InitScanOrchestrator(db, func(scanPassID uint) {
		a.triggerComparisonForScan(scanPassID)
	})

	// Register hash processing tasks
	a.queueManager.RegisterTaskFactory("hash_processing", func() queue.Task {
		task := &tasks.HashProcessingTask{}
		task.SetDependencies(db, *a.config)
		return task
	})

	// Register EXIF processing tasks
	a.queueManager.RegisterTaskFactory("exif_processing", func() queue.Task {
		task := &tasks.ExifProcessingTask{}
		task.SetDependencies(db, *a.config)
		return task
	})

	// Create comparison queue
	comparisonConfig := queue.QueueConfig{
		WorkerCount:  a.config.Queue.ComparisonWorkers,
		BufferSize:   1000,
		PollInterval: 100 * time.Millisecond,
		RetryPolicy:  queue.DefaultRetryPolicy(),
	}

	if err := a.queueManager.CreateQueue("comparison", comparisonConfig); err != nil {
		return fmt.Errorf("failed to create comparison queue: %w", err)
	}

	// Create classification queue (configurable worker count for API rate limiting)
	classificationConfig := queue.QueueConfig{
		WorkerCount:  a.config.Queue.ClassificationWorkers,
		BufferSize:   100,
		PollInterval: 100 * time.Millisecond,
		RetryPolicy: queue.RetryPolicy{
			MaxRetries: 5,
			BaseDelay:  time.Second,
			MaxDelay:   time.Minute * 5,
			Multiplier: 2.0,
			Jitter:     true,
		},
	}

	if err := a.queueManager.CreateQueue("classification", classificationConfig); err != nil {
		return fmt.Errorf("failed to create classification queue: %w", err)
	}

	// Create hash processing queue
	hashProcessingConfig := queue.QueueConfig{
		WorkerCount:  a.config.Queue.HashProcessingWorkers,
		BufferSize:   1000,
		PollInterval: 50 * time.Millisecond, // Faster polling for immediate processing
		RetryPolicy:  queue.DefaultRetryPolicy(),
	}

	if err := a.queueManager.CreateQueue("hash_processing", hashProcessingConfig); err != nil {
		return fmt.Errorf("failed to create hash processing queue: %w", err)
	}

	// Create EXIF processing queue
	exifProcessingConfig := queue.QueueConfig{
		WorkerCount:  a.config.Queue.ExifProcessingWorkers,
		BufferSize:   1000,
		PollInterval: 50 * time.Millisecond, // Faster polling for immediate processing
		RetryPolicy:  queue.DefaultRetryPolicy(),
	}

	if err := a.queueManager.CreateQueue("exif_processing", exifProcessingConfig); err != nil {
		return fmt.Errorf("failed to create exif processing queue: %w", err)
	}


	// Start queue manager
	go func() {
		if err := a.queueManager.Start(ctx); err != nil {
			log.Printf("Queue manager error: %v", err)
		}
	}()

	// Initialize monitoring server if enabled
	if a.config.Queue.MonitoringEnabled {
		monitoringConfig := queue.MonitoringConfig{
			Port:            a.config.Queue.MonitoringPort,
			Enabled:         true,
			MetricsInterval: time.Second,
			AllowOrigins:    []string{"http://localhost:5173", "http://localhost:3000", "http://localhost:8080"},
		}

		a.monitoringServer = queue.NewMonitoringServer(a.queueManager, monitoringConfig)

		// Start monitoring server
		go func() {
			if err := a.monitoringServer.Start(); err != nil {
				log.Printf("Monitoring server error: %v", err)
			}
		}()

		log.Printf("Queue monitoring server started on port %d", a.config.Queue.MonitoringPort)
	}

	log.Println("Queue manager initialized successfully")
	return nil
}

// Shutdown cleanup for the app
func (a *App) Shutdown(ctx context.Context) {
	log.Println("Shutting down ImageHoarder...")

	// Stop monitoring server
	if a.monitoringServer != nil {
		if err := a.monitoringServer.Stop(); err != nil {
			log.Printf("Error stopping monitoring server: %v", err)
		}
	}

	// Stop queue manager
	if a.queueManager != nil {
		if err := a.queueManager.Stop(); err != nil {
			log.Printf("Error stopping queue manager: %v", err)
		}
	}

	// Stop device monitor service
	if a.deviceMonitorService != nil && a.config.StorageMonitoring.Enabled {
		if err := a.deviceMonitorService.Stop(); err != nil {
			log.Printf("Error stopping device monitor service: %v", err)
		} else {
			log.Println("Device monitor service stopped")
		}
	}

	// Stop terminal sessions
	sessionLock.Lock()
	for sessionID, session := range sessions {
		session.cmd.Process.Kill()
		session.pty.Close()
		delete(sessions, sessionID)
	}
	sessionLock.Unlock()

	log.Println("ImageHoarder shutdown complete")
}

// Queue management methods for Wails binding

// GetQueueMetrics returns metrics for all queues
func (a *App) GetQueueMetrics() (map[string]*queue.QueueMetrics, error) {
	if a.queueManager == nil {
		return nil, fmt.Errorf("queue manager not initialized")
	}
	return a.queueManager.GetAllMetrics(), nil
}

// EnqueueImageComparison adds an image comparison task to the queue
func (a *App) EnqueueImageComparison(imageFileID, scanPassID uint, hash string, hashKind uint) error {
	if a.queueManager == nil {
		return fmt.Errorf("queue manager not initialized")
	}

	// Parse hash from string to decimal (this needs to match your hash format)
	hashDecimal, err := decimal.NewFromString(hash)
	if err != nil {
		return fmt.Errorf("invalid hash format: %w", err)
	}

	task := tasks.NewImageComparisonTask(imageFileID, scanPassID, hashDecimal, hashKind)
	return a.queueManager.EnqueueTask("comparison", task)
}

// EnqueueHashProcessing adds a hash processing task to the queue
func (a *App) EnqueueHashProcessing(imageFileID uint, filePath string, fileSize int64, scanPassID uint) error {
	log.Printf("DEBUG: EnqueueHashProcessing called for image %d, file: %s", imageFileID, filePath)

	if a.queueManager == nil {
		log.Printf("ERROR: queue manager not initialized")
		return fmt.Errorf("queue manager not initialized")
	}

	log.Printf("DEBUG: Creating hash processing task for image %d", imageFileID)
	task := tasks.NewHashProcessingTask(imageFileID, filePath, fileSize, scanPassID)

	log.Printf("DEBUG: Enqueueing hash processing task %s to hash_processing queue", task.ID())
	err := a.queueManager.EnqueueTask("hash_processing", task)
	if err != nil {
		log.Printf("ERROR: Failed to enqueue hash processing task %s: %v", task.ID(), err)
	} else {
		log.Printf("SUCCESS: Enqueued hash processing task %s", task.ID())
	}
	return err
}

// EnqueueExifProcessing adds an EXIF processing task to the queue
func (a *App) EnqueueExifProcessing(imageFileID uint, filePath string, fileSize int64) error {
	log.Printf("DEBUG: EnqueueExifProcessing called for image %d, file: %s", imageFileID, filePath)

	if a.queueManager == nil {
		log.Printf("ERROR: queue manager not initialized")
		return fmt.Errorf("queue manager not initialized")
	}

	log.Printf("DEBUG: Creating EXIF processing task for image %d", imageFileID)
	task := tasks.NewExifProcessingTask(imageFileID, filePath, fileSize)

	log.Printf("DEBUG: Enqueueing EXIF processing task %s to exif_processing queue", task.ID())
	err := a.queueManager.EnqueueTask("exif_processing", task)
	if err != nil {
		log.Printf("ERROR: Failed to enqueue EXIF processing task %s: %v", task.ID(), err)
	} else {
		log.Printf("SUCCESS: Enqueued EXIF processing task %s", task.ID())
	}
	return err
}

// triggerComparisonForScan enqueues comparison tasks for all processed images in a scan pass
func (a *App) triggerComparisonForScan(scanPassID uint) {
	db := do.MustInvoke[*gorm.DB](a.injector)

	// Get all images with hashes for this scan pass
	var images []models.ImageFile
	if err := db.Where("scan_pass_id = ? AND image_hash IS NOT NULL AND image_hash != ''", scanPassID).
		Find(&images).Error; err != nil {
		log.Printf("Failed to get processed images for scan %d: %v", scanPassID, err)
		return
	}

	log.Printf("Starting comparison phase for scan %d with %d processed images", scanPassID, len(images))

	// Check if clustering is enabled
	if a.config.Clustering.Enabled {
		log.Printf("Using clustering-based duplicate detection for scan %d", scanPassID)

		// Update scan status
		db.Model(&models.ScanPass{}).
			Where("id = ?", scanPassID).
			Update("current_step", "Building duplicate clusters...")

		// Use clustering system
		a.triggerClusteringForScan(scanPassID, images, db)
	} else {
		log.Printf("Using legacy pairwise comparison for scan %d", scanPassID)

		// Update scan status
		db.Model(&models.ScanPass{}).
			Where("id = ?", scanPassID).
			Update("current_step", "Duplicate comparison in progress")

		// Enqueue comparison task for each image (legacy system)
		for _, img := range images {
			if err := a.EnqueueImageComparison(img.ID, img.ScanPassID, img.ImageHash.String(), uint(img.HashKind)); err != nil {
				log.Printf("Failed to enqueue comparison for image %d: %v", img.ID, err)
			}
		}

		log.Printf("Enqueued %d comparison tasks for scan %d", len(images), scanPassID)
	}
}

// triggerClusteringForScan uses clustering to find duplicate groups
func (a *App) triggerClusteringForScan(scanPassID uint, images []models.ImageFile, db *gorm.DB) {
	// Import clustering package inline
	clusteringConfig := clustering.ClusteringConfig{
		SimilarityThreshold: a.config.Clustering.SimilarityThreshold,
		HashPrefixBits:      a.config.Clustering.HashPrefixBits,
		NumHashFunctions:    a.config.Clustering.NumHashFunctions,
		MinClusterSize:      a.config.Clustering.MinClusterSize,
		MaxClusterSize:      a.config.Clustering.MaxClusterSize,
		IsActive:            true,
	}

	clusterBuilder := clustering.NewClusterBuilder(db, clusteringConfig)

	// Process images in batches
	batchSize := 100
	totalBatches := (len(images) + batchSize - 1) / batchSize

	for i := 0; i < len(images); i += batchSize {
		end := i + batchSize
		if end > len(images) {
			end = len(images)
		}

		batch := images[i:end]
		batchNum := (i / batchSize) + 1

		log.Printf("Processing batch %d/%d (%d-%d) for scan %d", batchNum, totalBatches, i, end, scanPassID)

		// Update progress
		db.Model(&models.ScanPass{}).
			Where("id = ?", scanPassID).
			Update("current_step", fmt.Sprintf("Building clusters (batch %d/%d)", batchNum, totalBatches))

		_, err := clusterBuilder.ProcessBatch(batch)
		if err != nil {
			log.Printf("Error processing batch %d-%d for scan %d: %v", i, end, scanPassID, err)
			continue
		}
	}

	// Count created clusters
	var clusterCount int64
	db.Table("duplicate_clusters").Where("scan_pass_id = ?", scanPassID).Count(&clusterCount)
	log.Printf("Created %d duplicate clusters for scan %d", clusterCount, scanPassID)

	// Update scan pass with cluster count
	db.Model(&models.ScanPass{}).
		Where("id = ?", scanPassID).
		Updates(map[string]interface{}{
			"current_step":      fmt.Sprintf("Clustering complete (%d groups found)", clusterCount),
			"potential_matches": clusterCount,
		})
}

// EnqueueImageClassification adds an image classification task to the queue
func (a *App) EnqueueImageClassification(imageFileID, scanPassID uint, filePath, fileName string) error {
	if a.queueManager == nil {
		return fmt.Errorf("queue manager not initialized")
	}

	task := tasks.NewImageClassificationTask(imageFileID, scanPassID, filePath, fileName)
	return a.queueManager.EnqueueTask("classification", task)
}

// GetQueueStatus returns the status of all queues
func (a *App) GetQueueStatus() (map[string]bool, error) {
	if a.queueManager == nil {
		return map[string]bool{}, nil
	}

	status := make(map[string]bool)
	for _, queueName := range a.queueManager.GetQueueNames() {
		if queue, err := a.queueManager.GetQueue(queueName); err == nil {
			status[queueName] = queue.IsRunning()
		}
	}

	return status, nil
}

// QueueInfo holds display information about a queue
type QueueInfo struct {
	ID           string               `json:"id"`
	DisplayName  string               `json:"display_name"`
	Description  string               `json:"description"`
	Order        int                  `json:"order"`
	WorkerCount  int                  `json:"worker_count"`
	IsRunning    bool                 `json:"is_running"`
	Metrics      *queue.QueueMetrics  `json:"metrics"`
}

// GetOrderedQueueInfo returns queue information in display order with metadata
func (a *App) GetOrderedQueueInfo() ([]QueueInfo, error) {
	if a.queueManager == nil {
		return []QueueInfo{}, nil
	}

	orderedNames := queue.GetOrderedQueueNames()
	result := make([]QueueInfo, 0, len(orderedNames))

	for _, queueName := range orderedNames {
		q, err := a.queueManager.GetQueue(queueName)
		if err != nil {
			continue // Skip queues that don't exist
		}

		metadata := queue.GetQueueMetadata(queueName)
		info := QueueInfo{
			ID:          metadata.ID,
			DisplayName: metadata.DisplayName,
			Description: metadata.Description,
			Order:       metadata.Order,
			WorkerCount: q.GetWorkerCount(),
			IsRunning:   q.IsRunning(),
			Metrics:     q.GetMetrics(),
		}
		result = append(result, info)
	}

	return result, nil
}

// SetQueueWorkerCount sets the worker count for a specific queue
func (a *App) SetQueueWorkerCount(queueName string, count int) error {
	if a.queueManager == nil {
		return fmt.Errorf("queue manager not initialized")
	}

	q, err := a.queueManager.GetQueue(queueName)
	if err != nil {
		return fmt.Errorf("queue not found: %w", err)
	}

	return q.SetWorkerCount(count)
}

// ScaleQueueWorkers scales queue workers by delta (positive = add, negative = remove)
func (a *App) ScaleQueueWorkers(queueName string, delta int) error {
	if a.queueManager == nil {
		return fmt.Errorf("queue manager not initialized")
	}

	q, err := a.queueManager.GetQueue(queueName)
	if err != nil {
		return fmt.Errorf("queue not found: %w", err)
	}

	return q.ScaleWorkers(delta)
}

// GetDataResetInfo returns information about what data exists and would be deleted
func (a *App) GetDataResetInfo() (map[string]interface{}, error) {
	config, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	dataPath := filepath.Dir(config.SQLite.DatabasePath)
	resetUtil := database.NewResetUtility(dataPath)

	return resetUtil.GetDataInfo()
}

// GetDataResetConfirmation returns a confirmation message for the user
func (a *App) GetDataResetConfirmation(options database.ResetOptions) (string, error) {
	config, err := config.LoadConfig()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	dataPath := filepath.Dir(config.SQLite.DatabasePath)
	resetUtil := database.NewResetUtility(dataPath)

	return resetUtil.GetResetConfirmationMessage(options)
}

// PerformDataReset executes the data reset operation
func (a *App) PerformDataReset(options database.ResetOptions) error {
	config, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	dataPath := filepath.Dir(config.SQLite.DatabasePath)
	resetUtil := database.NewResetUtility(dataPath)

	return resetUtil.PerformReset(options)
}

// RuntimeConfig provides runtime configuration information to the frontend
type RuntimeConfig struct {
	QueueMonitoringEnabled bool   `json:"queue_monitoring_enabled"`
	QueueMonitoringPort    int    `json:"queue_monitoring_port"`
	QueueWebSocketURL      string `json:"queue_websocket_url"`
	ApplicationInstanceID  string `json:"application_instance_id"`
	Version                string `json:"version"`
}

// GetRuntimeConfig returns the current runtime configuration
func (a *App) GetRuntimeConfig() RuntimeConfig {
	config := RuntimeConfig{
		QueueMonitoringEnabled: false,
		QueueMonitoringPort:    8081, // Default port
		QueueWebSocketURL:      "ws://localhost:8081/api/ws",
		ApplicationInstanceID:  fmt.Sprintf("photosquirrel-%d", os.Getpid()),
		Version:                "1.0.0", // TODO: Get from build info
	}

	// Get actual configuration from monitoring server if available
	if a.monitoringServer != nil {
		actualPort := a.monitoringServer.GetActualPort()
		if actualPort > 0 {
			config.QueueMonitoringEnabled = true
			config.QueueMonitoringPort = actualPort
			config.QueueWebSocketURL = fmt.Sprintf("ws://localhost:%d/api/ws", actualPort)
		}
	}

	return config
}

// Image Flagging API methods

// FlagImage marks an image as flagged with optional notes and tags
func (a *App) FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error) {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)

	log.Printf("Flagging image ID: %d", imageFileID)

	flagged, err := dao.FlagImage(imageFileID, notes, tags)
	if err != nil {
		log.Printf("Failed to flag image: %v", err)
		return nil, err
	}

	return flagged, nil
}

// UnflagImage removes the flag from an image
func (a *App) UnflagImage(imageFileID uint) error {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)

	log.Printf("Unflagging image ID: %d", imageFileID)

	err := dao.UnflagImage(imageFileID)
	if err != nil {
		log.Printf("Failed to unflag image: %v", err)
		return err
	}

	return nil
}

// UpdateFlaggedImageNotes updates the notes for a flagged image
func (a *App) UpdateFlaggedImageNotes(imageFileID uint, notes string) error {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)

	err := dao.UpdateFlaggedImageNotes(imageFileID, notes)
	if err != nil {
		log.Printf("Failed to update notes: %v", err)
		return err
	}

	return nil
}

// UpdateFlaggedImageTags updates the tags for a flagged image
func (a *App) UpdateFlaggedImageTags(imageFileID uint, tags []string) error {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)

	err := dao.UpdateFlaggedImageTags(imageFileID, tags)
	if err != nil {
		log.Printf("Failed to update tags: %v", err)
		return err
	}

	return nil
}

// GetFlaggedImages retrieves all flagged images with full details
// Filters out images whose files no longer exist on disk
func (a *App) GetFlaggedImages() ([]models.FlaggedImage, error) {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)

	flagged, err := dao.GetAllFlaggedImages()
	if err != nil {
		log.Printf("Failed to get flagged images: %v", err)
		return nil, err
	}

	// Filter out images that no longer exist on disk
	validFlagged := make([]models.FlaggedImage, 0, len(flagged))
	for _, flag := range flagged {
		if flag.ImageFile.FilePath != "" {
			if _, err := os.Stat(flag.ImageFile.FilePath); err == nil {
				validFlagged = append(validFlagged, flag)
			} else {
				log.Printf("Skipping flagged image %d: file not found at %s", flag.ImageFileID, flag.ImageFile.FilePath)
			}
		}
	}

	log.Printf("Retrieved %d flagged images (%d valid, %d orphaned)", len(flagged), len(validFlagged), len(flagged)-len(validFlagged))
	return validFlagged, nil
}

// GetFlaggedImagesCount returns the count of flagged images
// Only counts images whose files still exist on disk
func (a *App) GetFlaggedImagesCount() (int, error) {
	flagged, err := a.GetFlaggedImages()
	if err != nil {
		return 0, err
	}

	return len(flagged), nil
}

// CleanupOrphanedFlaggedImages removes flagged image records for files that no longer exist
// Returns the number of orphaned records removed
func (a *App) CleanupOrphanedFlaggedImages() (int, error) {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)

	flagged, err := dao.GetAllFlaggedImages()
	if err != nil {
		log.Printf("Failed to get flagged images: %v", err)
		return 0, err
	}

	orphanedCount := 0
	for _, flag := range flagged {
		if flag.ImageFile.FilePath == "" {
			// No file path - remove it
			if err := dao.UnflagImage(flag.ImageFileID); err != nil {
				log.Printf("Warning: Failed to remove orphaned flagged image %d: %v", flag.ImageFileID, err)
			} else {
				orphanedCount++
			}
			continue
		}

		// Check if file exists
		if _, err := os.Stat(flag.ImageFile.FilePath); os.IsNotExist(err) {
			if err := dao.UnflagImage(flag.ImageFileID); err != nil {
				log.Printf("Warning: Failed to remove orphaned flagged image %d: %v", flag.ImageFileID, err)
			} else {
				log.Printf("Removed orphaned flagged image %d (file not found: %s)", flag.ImageFileID, flag.ImageFile.FilePath)
				orphanedCount++
			}
		}
	}

	log.Printf("Cleanup complete: removed %d orphaned flagged image records", orphanedCount)
	return orphanedCount, nil
}

// IsFlagged checks if an image is flagged
func (a *App) IsFlagged(imageFileID uint) (bool, error) {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)
	return dao.IsFlagged(imageFileID)
}

// GetFlaggedImageDetails retrieves the flagged image details including export status
func (a *App) GetFlaggedImageDetails(imageFileID uint) (*models.FlaggedImage, error) {
	dao := do.MustInvoke[interfaces.FlaggedImageDAO](a.injector)
	return dao.GetFlaggedImage(imageFileID)
}

// Export Settings API methods

// GetDefaultExportPath returns the configured default export path
//
// Deprecated: This method is part of the legacy export workflow. New code should use
// ImportFlaggedImagesToBaseline() which organizes images by date in the baseline folder.
// This method is maintained for backward compatibility only.
func (a *App) GetDefaultExportPath() (string, error) {
	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return "", fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	settings, err := settingsService.GetSettings()
	if err != nil {
		return "", err
	}

	if settings.DefaultFlaggedExportPath == "" {
		// Default to OS Downloads folder
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Printf("Warning: Failed to get user home directory: %v, using fallback", err)
			return "./flagged_exports", nil
		}
		return filepath.Join(homeDir, "Downloads", "PhotoSquirrel-Exports"), nil
	}

	return settings.DefaultFlaggedExportPath, nil
}

// SetDefaultExportPath updates the default export path
func (a *App) SetDefaultExportPath(path string) error {
	// Validate path exists or can be created
	if err := os.MkdirAll(path, 0755); err != nil {
		log.Printf("Cannot create export path: %v", err)
		return fmt.Errorf("invalid export path: %w", err)
	}

	settingsService, err := core.NewSettingsService(a.injector)
	if err != nil {
		return fmt.Errorf("failed to create settings service: %w", err)
	}
	defer settingsService.Close()

	settings, err := settingsService.GetSettings()
	if err != nil {
		return err
	}

	settings.DefaultFlaggedExportPath = path

	return settingsService.SaveSettings(settings)
}

// ExportFlaggedImages exports all flagged images to the specified destination
//
// Deprecated: This method is part of the legacy export workflow. New code should use
// ImportFlaggedImagesToBaseline() which organizes images by date in the baseline folder
// and prevents duplicates. This method is maintained for backward compatibility only.
func (a *App) ExportFlaggedImages(destinationPath string, preserveStructure bool, includeMetadata bool) ([]services.ExportResult, error) {
	exportService := do.MustInvoke[*services.ExportService](a.injector)

	log.Printf("Exporting flagged images to: %s", destinationPath)

	opts := services.ExportOptions{
		DestinationPath:   destinationPath,
		PreserveStructure: preserveStructure,
		IncludeMetadata:   includeMetadata,
		CopyMode:          "copy",
	}

	results, err := exportService.ExportFlaggedImages(opts)
	if err != nil {
		log.Printf("Export failed: %v", err)
		return nil, err
	}

	return results, nil
}

// ExportFlaggedImagesToDefault exports to the default configured path
//
// Deprecated: This method is part of the legacy export workflow. New code should use
// ImportFlaggedImagesToBaseline() which organizes images by date in the baseline folder
// and prevents duplicates. This method is maintained for backward compatibility only.
func (a *App) ExportFlaggedImagesToDefault(includeMetadata bool) ([]services.ExportResult, error) {
	defaultPath, err := a.GetDefaultExportPath()
	if err != nil {
		return nil, err
	}

	return a.ExportFlaggedImages(defaultPath, false, includeMetadata)
}

// PreviewExport shows what would be exported and identifies duplicates
func (a *App) PreviewExport(imageIDs []uint, targetFolder string) ([]services.ExportPreview, error) {
	ctx := context.Background()
	exportService := do.MustInvoke[*services.ExportService](a.injector)
	return exportService.PreviewExport(ctx, imageIDs, targetFolder)
}

// ExportImagesWithDeduplication exports images while checking for duplicates
func (a *App) ExportImagesWithDeduplication(imageIDs []uint, targetFolder string, skipDuplicates bool) (*services.ExportSessionResult, error) {
	ctx := context.Background()
	exportService := do.MustInvoke[*services.ExportService](a.injector)

	log.Printf("Exporting %d images to %s (skipDuplicates=%v)", len(imageIDs), targetFolder, skipDuplicates)

	result, err := exportService.ExecuteExportWithDeduplication(ctx, imageIDs, targetFolder, skipDuplicates)
	if err != nil {
		log.Printf("Export with deduplication failed: %v", err)
		return nil, err
	}

	log.Printf("Export complete: %d exported, %d skipped, %d errors",
		result.ExportedCount, result.SkippedCount, len(result.Errors))

	return result, nil
}

// GetExportSession retrieves export session by ID
func (a *App) GetExportSession(sessionID uint) (*models.ExportSession, error) {
	ctx := context.Background()
	exportSessionDAO := do.MustInvokeNamed[interfaces.ExportSessionDAO](a.injector, "ExportSessionDAO")
	return exportSessionDAO.GetByID(ctx, sessionID)
}

// GetExportHistory retrieves export history for an image
func (a *App) GetExportHistory(imageID uint) ([]*models.ExportHistory, error) {
	ctx := context.Background()
	exportHistoryDAO := do.MustInvokeNamed[interfaces.ExportHistoryDAO](a.injector, "ExportHistoryDAO")
	return exportHistoryDAO.GetByImageID(ctx, imageID)
}

// GetRecentExportSessions retrieves recent export sessions
func (a *App) GetRecentExportSessions(limit int) ([]*models.ExportSession, error) {
	ctx := context.Background()
	exportSessionDAO := do.MustInvokeNamed[interfaces.ExportSessionDAO](a.injector, "ExportSessionDAO")
	return exportSessionDAO.List(ctx, limit)
}

// ================================================================================
// Import Workflow API Methods
// ================================================================================

// GetExternalDevices returns list of connected external storage devices
func (a *App) GetExternalDevices() ([]*storage.Device, error) {
	return a.deviceMonitorService.ListDevices()
}

// StartImportFromDevice begins import workflow for an external device
func (a *App) StartImportFromDevice(devicePath string) (*models.ImportSession, error) {
	ctx := context.Background()
	
	// Start the import session
	session, err := a.importService.StartImportSession(ctx, devicePath)
	if err != nil {
		return nil, err
	}

	// Start scanning in background
	go a.processImportScan(ctx, session.ID, devicePath)

	return session, nil
}

// processImportScan runs the scan and comparison workflow in background
func (a *App) processImportScan(ctx context.Context, sessionID uint, sourcePath string) {
	// Start scan
	scanPass, err := a.startImportScan(ctx, sourcePath)
	if err != nil {
		log.Printf("Import scan failed: %v", err)
		a.updateImportSessionStatus(ctx, sessionID, "error")
		runtime.EventsEmit(a.ctx, "import:error", map[string]interface{}{
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return
	}

	// Update session with scan pass ID
	session, err := a.importSessionDAO.GetByID(ctx, sessionID)
	if err != nil {
		log.Printf("Failed to get import session: %v", err)
		return
	}
	session.ScanPassID = &scanPass.ID
	session.Status = "hashing"
	a.importSessionDAO.Update(ctx, session)
	runtime.EventsEmit(a.ctx, "import:progress", map[string]interface{}{
		"session_id": sessionID,
		"status":     "hashing",
		"message":    "Generating image hashes...",
	})

	// Wait for hash/EXIF processing to complete
	// This happens via the queue system, so we just need to wait
	if err := a.waitForScanCompletion(ctx, scanPass.ID); err != nil {
		log.Printf("Scan completion wait failed: %v", err)
		a.updateImportSessionStatus(ctx, sessionID, "error")
		runtime.EventsEmit(a.ctx, "import:error", map[string]interface{}{
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return
	}

	// Compare with baseline
	session.Status = "comparing"
	a.importSessionDAO.Update(ctx, session)
	runtime.EventsEmit(a.ctx, "import:progress", map[string]interface{}{
		"session_id": sessionID,
		"status":     "comparing",
		"message":    "Comparing with baseline library...",
	})

	if err := a.importService.CompareWithBaseline(ctx, sessionID); err != nil {
		log.Printf("Baseline comparison failed: %v", err)
		a.updateImportSessionStatus(ctx, sessionID, "error")
		runtime.EventsEmit(a.ctx, "import:error", map[string]interface{}{
			"session_id": sessionID,
			"error":      err.Error(),
		})
		return
	}

	// Emit event to frontend that import is ready for review
	runtime.EventsEmit(a.ctx, "import:ready", map[string]interface{}{
		"session_id": sessionID,
	})
}

func (a *App) startImportScan(ctx context.Context, sourcePath string) (*models.ScanPass, error) {
	// Create scan pass for import
	scanPass := &models.ScanPass{
		Target:  sourcePath,
		Status:  "running",
		ScanType: "import",
	}

	db := do.MustInvoke[*gorm.DB](a.injector)
	if err := db.Create(scanPass).Error; err != nil {
		return nil, err
	}

	// Run finder to discover and process images
	sizeThreshold := a.config.SizeThreshold
	go func() {
		queueFuncs := finder.QueuedProcessingFunctions{
			EnqueueHashProcessing:       a.EnqueueHashProcessing,
			EnqueueExifProcessing:       a.EnqueueExifProcessing,
			EnqueueComparisonProcessing: a.EnqueueImageComparison,
		}

		if err := finder.RunWithQueuedProcessingForScan(scanPass.ID, sourcePath, &sizeThreshold, queueFuncs, a.injector); err != nil {
			log.Printf("Finder error: %v", err)
			// Mark scan as failed
			scanPass.Status = "failed"
			scanPass.ErrorMsg = err.Error()
			scanPass.FinishedTime = time.Now()
			db.Save(scanPass)
		}
	}()

	return scanPass, nil
}

func (a *App) waitForScanCompletion(ctx context.Context, scanPassID uint) error {
	// Poll until scan is complete
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	timeout := time.After(30 * time.Minute)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout:
			return fmt.Errorf("scan completion timeout")
		case <-ticker.C:
			scanPass, err := a.scanPassDAO.Find(scanPassID)
			if err != nil {
				return err
			}

			// Check if scan is complete
			if scanPass.Status == "completed" || scanPass.Status == "hashed" {
				return nil
			}

			// Check for error status
			if scanPass.Status == "error" {
				return fmt.Errorf("scan failed: %s", scanPass.ErrorMsg)
			}
		}
	}
}

func (a *App) updateImportSessionStatus(ctx context.Context, sessionID uint, status string) {
	session, err := a.importSessionDAO.GetByID(ctx, sessionID)
	if err != nil {
		return
	}
	session.Status = status
	a.importSessionDAO.Update(ctx, session)
}

// GetImportSession retrieves an import session with its current status
func (a *App) GetImportSession(sessionID uint) (*models.ImportSession, error) {
	return a.importSessionDAO.GetByID(context.Background(), sessionID)
}

// GetImportDecisions retrieves all decisions for an import session
func (a *App) GetImportDecisions(sessionID uint) ([]*models.ImportDecision, error) {
	ctx := context.Background()
	_, decisions, err := a.importService.GetImportSession(ctx, sessionID)
	return decisions, err
}

// UpdateImportDecision updates a single import decision
func (a *App) UpdateImportDecision(decisionID uint, decision string, notes string) error {
	return a.importService.UpdateImportDecision(context.Background(), decisionID, decision, notes)
}

// ExecuteImport copies selected images to the target folder
func (a *App) ExecuteImport(sessionID uint, targetFolder string) (*services.ImportResult, error) {
	return a.importService.ExecuteImport(context.Background(), sessionID, targetFolder)
}

// ImportFlaggedImagesToBaseline imports all flagged images to the baseline folder
func (a *App) ImportFlaggedImagesToBaseline() (*services.ImportResult, error) {
	ctx := context.Background()

	// Get baseline folder from settings
	baselineFolder, err := a.GetBaselineFolder()
	if err != nil {
		return nil, fmt.Errorf("baseline folder not configured: %w", err)
	}

	// Import flagged images
	return a.importService.ImportFlaggedToBaseline(ctx, baselineFolder)
}

// GetBaselineFolder returns the currently configured baseline folder
func (a *App) GetBaselineFolder() (string, error) {
	ctx := context.Background()

	// Try to get from app settings first (faster)
	settings, err := a.GetSettings()
	if err == nil && settings.BaselineFolder != "" {
		return settings.BaselineFolder, nil
	}

	// Fall back to baseline_scans table
	baseline, err := a.baselineScanDAO.GetEnabled(ctx)
	if err != nil {
		return "", err
	}
	return baseline.FolderPath, nil
}

// SetBaselineFolder configures a new baseline folder
func (a *App) SetBaselineFolder(folderPath string) error {
	ctx := context.Background()

	// Start scan of the baseline folder
	scanPass, err := a.startImportScan(ctx, folderPath)
	if err != nil {
		return err
	}

	// Wait for scan to complete
	if err := a.waitForScanCompletion(ctx, scanPass.ID); err != nil {
		return err
	}

	// Mark all images as baseline
	if err := a.imageFileDAO.MarkAsBaseline(ctx, scanPass.ID); err != nil {
		return err
	}

	// Disable existing baselines
	existing, _ := a.baselineScanDAO.GetEnabled(ctx)
	if existing != nil {
		a.baselineScanDAO.SetEnabled(ctx, existing.ID, false)
	}

	// Create new baseline
	baseline := &models.BaselineScan{
		ScanPassID: scanPass.ID,
		FolderPath: folderPath,
		Enabled:    true,
	}

	if err := a.baselineScanDAO.Create(ctx, baseline); err != nil {
		return err
	}

	// Also save to app settings for quick access
	settings, err := a.GetSettings()
	if err != nil {
		return fmt.Errorf("failed to get settings: %w", err)
	}

	settings.BaselineFolder = folderPath
	return a.SaveSettings(*settings)
}

// GetBaselineScan returns information about the active baseline
func (a *App) GetBaselineScan() (*models.BaselineScan, error) {
	return a.baselineScanDAO.GetEnabled(context.Background())
}
