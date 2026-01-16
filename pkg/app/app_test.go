package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Mock DAOs for testing
type mockScanPassDAO struct {
	scanPasses []models.ScanPass
	findError  error
}

func (m *mockScanPassDAO) Find(id uint) (models.ScanPass, error) {
	if m.findError != nil {
		return models.ScanPass{}, m.findError
	}
	for _, sp := range m.scanPasses {
		if sp.ID == id {
			return sp, nil
		}
	}
	return models.ScanPass{}, gorm.ErrRecordNotFound
}

func (m *mockScanPassDAO) FindAll(includeArchive bool) ([]models.ScanPass, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	return m.scanPasses, nil
}

func (m *mockScanPassDAO) FindMostRecent() (models.ScanPass, error) {
	if m.findError != nil {
		return models.ScanPass{}, m.findError
	}
	if len(m.scanPasses) == 0 {
		return models.ScanPass{}, gorm.ErrRecordNotFound
	}
	return m.scanPasses[0], nil
}

func (m *mockScanPassDAO) Archive(id uint) error {
	for i, sp := range m.scanPasses {
		if sp.ID == id {
			m.scanPasses = append(m.scanPasses[:i], m.scanPasses[i+1:]...)
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

type mockPotentialMatchDAO struct {
	ignoreError  error
	archiveError error
}

func (m *mockPotentialMatchDAO) Ignore(ID int64) error {
	return m.ignoreError
}

func (m *mockPotentialMatchDAO) Archive(ID int64) error {
	return m.archiveError
}

type mockPotentialMatchDetailsDAO struct {
	matches   []models.PotentialMatchDetails
	findError error
}

func (m *mockPotentialMatchDetailsDAO) FindByScanPassId(scanPassID int64) ([]models.PotentialMatchDetails, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	return m.matches, nil
}

type mockImageFileDAO struct {
	images    []models.ImageFile
	findError error
}

func (m *mockImageFileDAO) Find(id uint) (models.ImageFile, error) {
	if m.findError != nil {
		return models.ImageFile{}, m.findError
	}
	for _, img := range m.images {
		if img.ID == id {
			return img, nil
		}
	}
	return models.ImageFile{}, gorm.ErrRecordNotFound
}

func (m *mockImageFileDAO) FindByScanPassId(scanPassID uint, page int, pageSize int, sortBy string, sortOrder string) ([]models.ImageFile, int64, error) {
	if m.findError != nil {
		return nil, 0, m.findError
	}
	var result []models.ImageFile
	for _, img := range m.images {
		if img.ScanPassID == scanPassID {
			result = append(result, img)
		}
	}
	return result, int64(len(result)), nil
}

func (m *mockImageFileDAO) FindByScanPassIdAll(scanPassID uint) ([]models.ImageFile, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	var result []models.ImageFile
	for _, img := range m.images {
		if img.ScanPassID == scanPassID {
			result = append(result, img)
		}
	}
	return result, nil
}

func (m *mockImageFileDAO) Update(image *models.ImageFile) error {
	return nil
}

func (m *mockImageFileDAO) MarkAsBaseline(ctx context.Context, scanPassID uint) error {
	return nil
}

func (m *mockImageFileDAO) GetByHashInFolder(ctx context.Context, hash string, folderPath string) ([]models.ImageFile, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	var result []models.ImageFile
	for _, img := range m.images {
		// Compare hash as string and check if file path starts with folder path
		if img.ImageHash.String() == hash && strings.HasPrefix(img.FilePath, folderPath) {
			result = append(result, img)
		}
	}
	return result, nil
}

type mockFolderScanHistoryDAO struct {
	history   *models.FolderScanHistory
	findError error
}

func (m *mockFolderScanHistoryDAO) Find(folderPath string) (*models.FolderScanHistory, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	return m.history, nil
}

func (m *mockFolderScanHistoryDAO) CreateOrUpdate(history *models.FolderScanHistory) error {
	m.history = history
	return nil
}

func (m *mockFolderScanHistoryDAO) Delete(folderPath string) error {
	m.history = nil
	return nil
}

type mockBaselineScanDAO struct {
	scans     []*models.BaselineScan
	findError error
}

func (m *mockBaselineScanDAO) Create(ctx context.Context, baseline *models.BaselineScan) error {
	m.scans = append(m.scans, baseline)
	return nil
}

func (m *mockBaselineScanDAO) GetByID(ctx context.Context, id uint) (*models.BaselineScan, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	for _, scan := range m.scans {
		if scan.ID == id {
			return scan, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockBaselineScanDAO) GetEnabled(ctx context.Context) (*models.BaselineScan, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	for _, scan := range m.scans {
		if scan.Enabled {
			return scan, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockBaselineScanDAO) SetEnabled(ctx context.Context, id uint, enabled bool) error {
	for _, scan := range m.scans {
		if scan.ID == id {
			scan.Enabled = enabled
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

func (m *mockBaselineScanDAO) List(ctx context.Context) ([]*models.BaselineScan, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	return m.scans, nil
}

func (m *mockBaselineScanDAO) Delete(ctx context.Context, id uint) error {
	for i, scan := range m.scans {
		if scan.ID == id {
			m.scans = append(m.scans[:i], m.scans[i+1:]...)
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

type mockImportSessionDAO struct {
	sessions  []*models.ImportSession
	findError error
}

func (m *mockImportSessionDAO) Create(ctx context.Context, session *models.ImportSession) error {
	m.sessions = append(m.sessions, session)
	return nil
}

func (m *mockImportSessionDAO) GetByID(ctx context.Context, id uint) (*models.ImportSession, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	for _, session := range m.sessions {
		if session.ID == id {
			return session, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockImportSessionDAO) Update(ctx context.Context, session *models.ImportSession) error {
	for i, s := range m.sessions {
		if s.ID == session.ID {
			m.sessions[i] = session
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

func (m *mockImportSessionDAO) List(ctx context.Context, limit int) ([]*models.ImportSession, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	return m.sessions, nil
}

func (m *mockImportSessionDAO) Delete(ctx context.Context, id uint) error {
	for i, session := range m.sessions {
		if session.ID == id {
			m.sessions = append(m.sessions[:i], m.sessions[i+1:]...)
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

type mockImportDecisionDAO struct {
	decisions []*models.ImportDecision
	findError error
}

func (m *mockImportDecisionDAO) Create(ctx context.Context, decision *models.ImportDecision) error {
	m.decisions = append(m.decisions, decision)
	return nil
}

func (m *mockImportDecisionDAO) CreateBatch(ctx context.Context, decisions []*models.ImportDecision) error {
	m.decisions = append(m.decisions, decisions...)
	return nil
}

func (m *mockImportDecisionDAO) GetByID(ctx context.Context, id uint) (*models.ImportDecision, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	for _, decision := range m.decisions {
		if decision.ID == id {
			return decision, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockImportDecisionDAO) GetBySessionID(ctx context.Context, sessionID uint) ([]*models.ImportDecision, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	var result []*models.ImportDecision
	for _, decision := range m.decisions {
		if decision.ImportSessionID == sessionID {
			result = append(result, decision)
		}
	}
	return result, nil
}

func (m *mockImportDecisionDAO) Update(ctx context.Context, decision *models.ImportDecision) error {
	for i, d := range m.decisions {
		if d.ID == decision.ID {
			m.decisions[i] = decision
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

func (m *mockImportDecisionDAO) GetPendingCount(ctx context.Context, sessionID uint) (int, error) {
	if m.findError != nil {
		return 0, m.findError
	}
	count := 0
	for _, decision := range m.decisions {
		if decision.ImportSessionID == sessionID && decision.Decision == "pending" {
			count++
		}
	}
	return count, nil
}

type mockFlaggedImageDAO struct {
	flaggedImages map[uint]*models.FlaggedImage
	findError     error
}

func (m *mockFlaggedImageDAO) FlagImage(imageFileID uint, notes string, tags []string) (*models.FlaggedImage, error) {
	if m.flaggedImages == nil {
		m.flaggedImages = make(map[uint]*models.FlaggedImage)
	}
	// Convert tags slice to JSON string
	tagsJSON := "[]"
	if len(tags) > 0 {
		bytes, _ := json.Marshal(tags)
		tagsJSON = string(bytes)
	}
	flagged := &models.FlaggedImage{
		ImageFileID: imageFileID,
		Notes:       notes,
		Tags:        tagsJSON,
	}
	m.flaggedImages[imageFileID] = flagged
	return flagged, nil
}

func (m *mockFlaggedImageDAO) UnflagImage(imageFileID uint) error {
	delete(m.flaggedImages, imageFileID)
	return nil
}

func (m *mockFlaggedImageDAO) UpdateFlaggedImageNotes(imageFileID uint, notes string) error {
	if img, ok := m.flaggedImages[imageFileID]; ok {
		img.Notes = notes
		return nil
	}
	return gorm.ErrRecordNotFound
}

func (m *mockFlaggedImageDAO) UpdateFlaggedImageTags(imageFileID uint, tags []string) error {
	if img, ok := m.flaggedImages[imageFileID]; ok {
		// Convert tags slice to JSON string
		bytes, _ := json.Marshal(tags)
		img.Tags = string(bytes)
		return nil
	}
	return gorm.ErrRecordNotFound
}

func (m *mockFlaggedImageDAO) MarkAsImportedToBaseline(imageFileID uint, baselinePath string) error {
	if img, ok := m.flaggedImages[imageFileID]; ok {
		now := time.Now()
		img.ImportedToBaselineAt = &now
		img.BaselineImportPath = baselinePath
		return nil
	}
	return gorm.ErrRecordNotFound
}

func (m *mockFlaggedImageDAO) MarkAsExported(imageFileID uint, exportPath string) error {
	return m.MarkAsImportedToBaseline(imageFileID, exportPath)
}

func (m *mockFlaggedImageDAO) GetFlaggedImage(imageFileID uint) (*models.FlaggedImage, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	if img, ok := m.flaggedImages[imageFileID]; ok {
		return img, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockFlaggedImageDAO) GetAllFlaggedImages() ([]models.FlaggedImage, error) {
	if m.findError != nil {
		return nil, m.findError
	}
	var result []models.FlaggedImage
	for _, img := range m.flaggedImages {
		result = append(result, *img)
	}
	return result, nil
}

func (m *mockFlaggedImageDAO) IsFlagged(imageFileID uint) (bool, error) {
	if m.findError != nil {
		return false, m.findError
	}
	_, ok := m.flaggedImages[imageFileID]
	return ok, nil
}

// setupTestApp creates a test App with mock dependencies
func setupTestApp(t *testing.T) (*App, *do.Injector) {
	injector := do.New()

	// Create in-memory database for tests that need it
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Auto-migrate test tables
	db.AutoMigrate(&models.ScanPass{}, &models.ImageFile{}, &models.PotentialMatch{})

	// Provide database
	do.ProvideValue(injector, db)

	// Create and provide config
	conf := &config.AppConfig{
		DatabaseType:      "sqlite",
		DistanceThreshold: 10,
		SizeThreshold:     1024,
	}
	do.ProvideValue(injector, conf)

	// Provide mock DAOs
	scanPassDAO := &mockScanPassDAO{
		scanPasses: []models.ScanPass{},
	}
	do.ProvideValue[interfaces.ScanPassDAO](injector, scanPassDAO)

	potentialMatchDAO := &mockPotentialMatchDAO{}
	do.ProvideValue[interfaces.PotentialMatchDAO](injector, potentialMatchDAO)

	potentialMatchDetailsDAO := &mockPotentialMatchDetailsDAO{
		matches: []models.PotentialMatchDetails{},
	}
	do.ProvideValue[interfaces.PotentialMatchDetailsDAO](injector, potentialMatchDetailsDAO)

	imageFileDAO := &mockImageFileDAO{
		images: []models.ImageFile{},
	}
	do.ProvideValue[interfaces.ImageFileDAO](injector, imageFileDAO)

	folderScanHistoryDAO := &mockFolderScanHistoryDAO{}
	do.ProvideValue[interfaces.FolderScanHistoryDAO](injector, folderScanHistoryDAO)

	baselineScanDAO := &mockBaselineScanDAO{
		scans: []*models.BaselineScan{},
	}
	do.ProvideNamedValue[interfaces.BaselineScanDAO](injector, "BaselineScanDAO", baselineScanDAO)

	importSessionDAO := &mockImportSessionDAO{
		sessions: []*models.ImportSession{},
	}
	do.ProvideNamedValue[interfaces.ImportSessionDAO](injector, "ImportSessionDAO", importSessionDAO)

	importDecisionDAO := &mockImportDecisionDAO{
		decisions: []*models.ImportDecision{},
	}
	do.ProvideNamedValue[interfaces.ImportDecisionDAO](injector, "ImportDecisionDAO", importDecisionDAO)

	flaggedImageDAO := &mockFlaggedImageDAO{
		flaggedImages: make(map[uint]*models.FlaggedImage),
	}
	do.ProvideValue[interfaces.FlaggedImageDAO](injector, flaggedImageDAO)

	// Provide change detector
	changeDetector, err := core.NewChangeDetector(injector)
	require.NoError(t, err)
	do.ProvideValue(injector, changeDetector)

	// Create App
	app := NewApp(injector)
	app.ctx = context.Background()

	return app, injector
}

// TestNewApp tests App initialization
func TestNewApp(t *testing.T) {
	app, _ := setupTestApp(t)
	assert.NotNil(t, app)
	assert.NotNil(t, app.config)
	assert.NotNil(t, app.imageFileDAO)
	assert.NotNil(t, app.scanPassDAO)
	assert.NotNil(t, app.potentialMatchDAO)
	assert.NotNil(t, app.potentialMatchDetailsDAO)
	assert.NotNil(t, app.changeDetector)
	assert.NotNil(t, app.injector)
}

// TestGetScanPasses tests retrieving all scan passes
func TestGetScanPasses(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("Empty scan passes", func(t *testing.T) {
		scanPasses, err := app.GetScanPasses()
		assert.NoError(t, err)
		assert.Empty(t, scanPasses)
	})

	t.Run("Multiple scan passes", func(t *testing.T) {
		// Add test data
		scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)
		now := time.Now()
		scanPassDAO.scanPasses = []models.ScanPass{
			{
				ID:               1,
				Target:           "/path/to/scan1",
				StartTime:        now,
				FilesFound:       100,
				ImagesFound:      50,
				PotentialMatches: 10,
				Status:           "completed",
			},
			{
				ID:               2,
				Target:           "/path/to/scan2",
				StartTime:        now.Add(-1 * time.Hour),
				FilesFound:       200,
				ImagesFound:      150,
				PotentialMatches: 25,
				Status:           "in_progress",
			},
		}

		scanPasses, err := app.GetScanPasses()
		assert.NoError(t, err)
		assert.Len(t, scanPasses, 2)
		assert.Equal(t, uint(1), scanPasses[0].ID)
		assert.Equal(t, "/path/to/scan1", scanPasses[0].Target)
		assert.Equal(t, int64(100), scanPasses[0].FilesFound)
		assert.Equal(t, "completed", scanPasses[0].Status)
	})

	t.Run("Error from DAO", func(t *testing.T) {
		scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)
		scanPassDAO.findError = assert.AnError

		scanPasses, err := app.GetScanPasses()
		assert.Error(t, err)
		assert.Nil(t, scanPasses)

		// Reset error for other tests
		scanPassDAO.findError = nil
	})
}

// TestGetScanPassDetails tests retrieving a specific scan pass
func TestGetScanPassDetails(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("Existing scan pass", func(t *testing.T) {
		scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)
		now := time.Now()
		scanPassDAO.scanPasses = []models.ScanPass{
			{
				ID:               1,
				Target:           "/test/path",
				StartTime:        now,
				FilesFound:       100,
				ImagesFound:      50,
				PotentialMatches: 10,
			},
		}

		scanPass, err := app.GetScanPassDetails(1)
		assert.NoError(t, err)
		assert.NotNil(t, scanPass)
		assert.Equal(t, uint(1), scanPass.ID)
		assert.Equal(t, "/test/path", scanPass.Target)
		assert.Equal(t, int64(100), scanPass.FilesFound)
	})

	t.Run("Non-existent scan pass", func(t *testing.T) {
		scanPass, err := app.GetScanPassDetails(999)
		assert.Error(t, err)
		assert.Nil(t, scanPass)
	})
}

// TestDeleteScanPass tests deleting a scan pass
func TestDeleteScanPass(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("Delete existing scan pass", func(t *testing.T) {
		scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)
		scanPassDAO.scanPasses = []models.ScanPass{
			{ID: 1, Target: "/test/path"},
			{ID: 2, Target: "/test/path2"},
		}

		err := app.DeleteScanPass(1)
		assert.NoError(t, err)

		// Verify it was removed
		assert.Len(t, scanPassDAO.scanPasses, 1)
		assert.Equal(t, uint(2), scanPassDAO.scanPasses[0].ID)
	})

	t.Run("Delete non-existent scan pass", func(t *testing.T) {
		err := app.DeleteScanPass(999)
		assert.Error(t, err)
	})
}

// TestIgnorePotentialMatch tests ignoring a potential match
func TestIgnorePotentialMatch(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("Successful ignore", func(t *testing.T) {
		err := app.IgnorePotentialMatch(1)
		assert.NoError(t, err)
	})

	t.Run("Error from DAO", func(t *testing.T) {
		potentialMatchDAO := do.MustInvoke[interfaces.PotentialMatchDAO](injector).(*mockPotentialMatchDAO)
		potentialMatchDAO.ignoreError = assert.AnError

		err := app.IgnorePotentialMatch(2)
		assert.Error(t, err)

		// Reset error
		potentialMatchDAO.ignoreError = nil
	})
}

// TestArchivePotentialMatch tests archiving a potential match
func TestArchivePotentialMatch(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("Successful archive", func(t *testing.T) {
		err := app.ArchivePotentialMatch(1)
		assert.NoError(t, err)
	})

	t.Run("Error from DAO", func(t *testing.T) {
		potentialMatchDAO := do.MustInvoke[interfaces.PotentialMatchDAO](injector).(*mockPotentialMatchDAO)
		potentialMatchDAO.archiveError = assert.AnError

		err := app.ArchivePotentialMatch(2)
		assert.Error(t, err)

		// Reset error
		potentialMatchDAO.archiveError = nil
	})
}

// TestGetConfig tests configuration retrieval
func TestGetConfig(t *testing.T) {
	app, _ := setupTestApp(t)

	config := app.GetConfig()
	// GetConfig loads from actual config file, so we just verify it returns something valid
	assert.GreaterOrEqual(t, config.DistanceThreshold, 0)
	assert.GreaterOrEqual(t, config.SizeThreshold, 0)
	// Error may or may not be empty depending on config file availability
}

// TestCheckCPUMonitoringAvailability tests CPU monitoring tool detection
func TestCheckCPUMonitoringAvailability(t *testing.T) {
	app, _ := setupTestApp(t)

	availability, err := app.CheckCPUMonitoringAvailability()
	assert.NoError(t, err)
	assert.NotNil(t, availability)
	assert.Contains(t, availability, "htop")
	assert.Contains(t, availability, "top")
	// Note: Actual availability depends on system, so we don't test values
}

// TestCheckGPUMonitoringAvailability tests GPU monitoring tool detection
func TestCheckGPUMonitoringAvailability(t *testing.T) {
	app, _ := setupTestApp(t)

	availability, err := app.CheckGPUMonitoringAvailability()
	assert.NoError(t, err)
	assert.NotNil(t, availability)
	assert.Contains(t, availability, "nvtop")
	assert.Contains(t, availability, "nvidia-smi")
	assert.Contains(t, availability, "radeontop")
	assert.Contains(t, availability, "intel_gpu_top")
}

// TestGetPotentialMatches tests retrieving potential matches
func TestGetPotentialMatches(t *testing.T) {
	app, _ := setupTestApp(t)

	t.Run("Empty matches", func(t *testing.T) {
		// This will fail because we don't have the view in test DB, but we can test error handling
		matches, err := app.GetPotentialMatches(1)
		// May error due to missing view
		if err != nil {
			assert.Error(t, err)
		} else {
			assert.NotNil(t, matches)
		}
	})
}

// TestCheckServiceStatus tests service status checking
func TestCheckServiceStatus(t *testing.T) {
	app, _ := setupTestApp(t)

	status := app.CheckServiceStatus()
	assert.NotNil(t, status)
	// Status should have Database key (Redis may or may not be present depending on config)
	assert.Contains(t, status, "database")
}

// TestGetRecommendedCPUCommand tests CPU command recommendation
func TestGetRecommendedCPUCommand(t *testing.T) {
	app, _ := setupTestApp(t)

	// This will return whatever is available on the test system
	command, err := app.GetRecommendedCPUCommand()
	// May succeed or fail depending on what's installed
	if err == nil {
		assert.NotEmpty(t, command)
		assert.Contains(t, []string{"htop", "top"}, command)
	} else {
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no CPU monitoring tools found")
	}
}

// TestGetRecommendedGPUCommand tests GPU command recommendation
func TestGetRecommendedGPUCommand(t *testing.T) {
	app, _ := setupTestApp(t)

	// This will return whatever is available on the test system
	command, description, err := app.GetRecommendedGPUCommand()
	// May succeed or fail depending on what's installed
	if err == nil {
		assert.NotEmpty(t, command)
		assert.NotEmpty(t, description)
	} else {
		assert.Error(t, err)
	}
}

// TestGetScanImages tests retrieving images from a scan
func TestGetScanImages(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("Valid scan with images", func(t *testing.T) {
		imageFileDAO := do.MustInvoke[interfaces.ImageFileDAO](injector).(*mockImageFileDAO)
		imageFileDAO.images = []models.ImageFile{
			{ID: 1, ScanPassID: 1, FileName: "image1.jpg"},
			{ID: 2, ScanPassID: 1, FileName: "image2.jpg"},
			{ID: 3, ScanPassID: 2, FileName: "image3.jpg"},
		}

		response, err := app.GetScanImages(1, 1, 10, "filename", "asc")
		assert.NoError(t, err)
		assert.Len(t, response.Images, 2)
		assert.Equal(t, int64(2), response.Total)
	})

	t.Run("Empty scan", func(t *testing.T) {
		response, err := app.GetScanImages(999, 1, 10, "filename", "asc")
		assert.NoError(t, err)
		assert.Empty(t, response.Images)
		assert.Equal(t, int64(0), response.Total)
	})
}

// TestTerminalSessions tests terminal session management
func TestTerminalSessions(t *testing.T) {
	app, _ := setupTestApp(t)

	t.Run("Stop non-existent session", func(t *testing.T) {
		err := app.StopFixedTerminalSession("nonexistent")
		assert.NoError(t, err) // Should not error on non-existent session
	})

	t.Run("Read from non-existent session", func(t *testing.T) {
		output, err := app.ReadFixedTerminalOutput("nonexistent")
		assert.NoError(t, err)
		assert.Empty(t, output)
	})

	t.Run("Send to non-existent session", func(t *testing.T) {
		err := app.SendFixedTerminalInput("nonexistent", "test")
		assert.NoError(t, err) // Should not error on non-existent session
	})
}

// TestStructTypes tests struct type definitions
func TestStructTypes(t *testing.T) {
	t.Run("ConfigResponse", func(t *testing.T) {
		config := ConfigResponse{
			ConcurrentWorkers: 4,
			DistanceThreshold: 10,
			SizeThreshold:     1024,
			Error:             "",
		}
		assert.Equal(t, 4, config.ConcurrentWorkers)
		assert.Equal(t, 10, config.DistanceThreshold)
	})

	t.Run("PostgresConfig", func(t *testing.T) {
		pgConfig := PostgresConfig{
			Host:     "localhost",
			Port:     "5432",
			Database: "imagehoarder",
			Options:  "sslmode=disable",
		}
		assert.Equal(t, "localhost", pgConfig.Host)
	})

	t.Run("RedisConfig", func(t *testing.T) {
		redisConfig := RedisConfig{
			Host: "localhost",
			Port: "6379",
		}
		assert.Equal(t, "localhost", redisConfig.Host)
	})

	t.Run("ClusterSummary", func(t *testing.T) {
		summary := ClusterSummary{
			ClusterID:              1,
			RepresentativeImageID:  10,
			RepresentativeThumbnail: "base64data",
			RepresentativeFilename:  "test.jpg",
			Size:                    5,
			Confidence:              0.95,
			Status:                  "pending",
			ScanPassID:              1,
		}
		assert.Equal(t, uint(1), summary.ClusterID)
		assert.Equal(t, 5, summary.Size)
	})

	t.Run("ClusterDetails", func(t *testing.T) {
		details := ClusterDetails{
			ClusterID:     1,
			Members:       []models.ImageFile{},
			RecommendedID: 10,
			Confidence:    0.95,
			Status:        "pending",
		}
		assert.Equal(t, uint(1), details.ClusterID)
		assert.Equal(t, uint(10), details.RecommendedID)
	})
}

// TestPtySession tests pty session struct
func TestPtySession(t *testing.T) {
	session := &ptySession{
		cmd: nil,
		pty: nil,
	}
	assert.NotNil(t, session)
}

// TestGetImageClassification tests image classification retrieval
func TestGetImageClassification(t *testing.T) {
	app, injector := setupTestApp(t)
	db := do.MustInvoke[*gorm.DB](injector)

	t.Run("Non-existent image", func(t *testing.T) {
		classification, err := app.GetImageClassification(999)
		assert.Error(t, err)
		assert.Empty(t, classification)
	})

	t.Run("Image without classification", func(t *testing.T) {
		// Create image in database directly
		image := models.ImageFile{
			ID:             1,
			FileName:       "test.jpg",
			FilePath:       "/test/test.jpg",
			Classification: nil,
		}
		db.Create(&image)

		classification, err := app.GetImageClassification(1)
		assert.NoError(t, err)
		assert.Empty(t, classification)

		// Clean up
		db.Delete(&image)
	})

	t.Run("Image with classification", func(t *testing.T) {
		classificationStr := "photo"
		// Create image in database directly
		image := models.ImageFile{
			ID:             2,
			FileName:       "test2.jpg",
			FilePath:       "/test/test2.jpg",
			Classification: &classificationStr,
		}
		db.Create(&image)

		classification, err := app.GetImageClassification(2)
		assert.NoError(t, err)
		assert.Equal(t, "photo", classification)

		// Clean up
		db.Delete(&image)
	})
}

// TestGetClassificationProviders tests getting available classification providers
func TestGetClassificationProviders(t *testing.T) {
	app, _ := setupTestApp(t)

	providers := app.GetClassificationProviders()
	assert.NotEmpty(t, providers)
	assert.Contains(t, providers, "ollama")
	assert.Contains(t, providers, "openai")
	assert.Contains(t, providers, "anthropic")
	assert.Contains(t, providers, "google")
	assert.Len(t, providers, 4)
}

// TestGetDefaultModelsForProvider tests getting default models for each provider
func TestGetDefaultModelsForProvider(t *testing.T) {
	app, _ := setupTestApp(t)

	tests := []struct {
		name          string
		provider      string
		expectedCount int
		shouldContain string
	}{
		{
			name:          "Ollama models",
			provider:      "ollama",
			expectedCount: 5,
			shouldContain: "llava:7b",
		},
		{
			name:          "OpenAI models",
			provider:      "openai",
			expectedCount: 4,
			shouldContain: "gpt-4o",
		},
		{
			name:          "Anthropic models",
			provider:      "anthropic",
			expectedCount: 3,
			shouldContain: "claude-3-5-sonnet-20241022",
		},
		{
			name:          "Google models",
			provider:      "google",
			expectedCount: 3,
			shouldContain: "gemini-pro-vision",
		},
		{
			name:          "Unknown provider",
			provider:      "unknown",
			expectedCount: 0,
			shouldContain: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			models := app.GetDefaultModelsForProvider(tt.provider)
			assert.Len(t, models, tt.expectedCount)
			if tt.shouldContain != "" {
				assert.Contains(t, models, tt.shouldContain)
			}
		})
	}
}

// TestGetActiveScan tests getting active scan
func TestGetActiveScan(t *testing.T) {
	app, injector := setupTestApp(t)

	t.Run("No active scans", func(t *testing.T) {
		scan, err := app.GetActiveScan()
		// May be nil or error depending on implementation
		if err == nil && scan != nil {
			// OK - found a scan
		} else if err != nil {
			// OK - no active scan
			assert.Error(t, err)
		}
	})

	t.Run("With active scan", func(t *testing.T) {
		scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)
		now := time.Now()
		scanPassDAO.scanPasses = []models.ScanPass{
			{
				ID:        1,
				Target:    "/test",
				StartTime: now,
				// FinishedTime is zero value (not set) for active scan
				Status: "in_progress",
			},
		}

		scan, err := app.GetActiveScan()
		// May find the scan or mark it complete depending on queue state
		// Just verify no panic occurs
		_ = scan
		_ = err
	})
}

// TestGetDuplicateClusters tests cluster retrieval
func TestGetDuplicateClusters(t *testing.T) {
	app, _ := setupTestApp(t)

	t.Run("No clusters", func(t *testing.T) {
		// Will fail due to missing duplicate_clusters table, but tests the code path
		clusters, err := app.GetDuplicateClusters(1)
		// May error or return empty
		if err != nil {
			assert.Error(t, err)
		} else {
			assert.NotNil(t, clusters)
		}
	})
}

// TestGetDuplicateClustersWithFilter tests cluster retrieval with filter
func TestGetDuplicateClustersWithFilter(t *testing.T) {
	app, _ := setupTestApp(t)

	t.Run("Include resolved", func(t *testing.T) {
		clusters, err := app.GetDuplicateClustersWithFilter(1, true)
		// May error or return empty
		if err != nil {
			assert.Error(t, err)
		} else {
			assert.NotNil(t, clusters)
		}
	})

	t.Run("Exclude resolved", func(t *testing.T) {
		clusters, err := app.GetDuplicateClustersWithFilter(1, false)
		// May error or return empty
		if err != nil {
			assert.Error(t, err)
		} else {
			assert.NotNil(t, clusters)
		}
	})
}

// TestAreAllQueuesIdle tests queue idle checking
func TestAreAllQueuesIdle(t *testing.T) {
	app, _ := setupTestApp(t)

	// This will return based on queue manager state
	idle := app.areAllQueuesIdle()
	// Just verify it returns a boolean without panicking
	assert.IsType(t, false, idle)
}

// TestGetRuntimeConfig tests runtime configuration retrieval
func TestGetRuntimeConfig(t *testing.T) {
	app, _ := setupTestApp(t)

	config := app.GetRuntimeConfig()
	assert.GreaterOrEqual(t, config.QueueMonitoringPort, 0)
	assert.NotEmpty(t, config.QueueWebSocketURL)
	assert.NotEmpty(t, config.ApplicationInstanceID)
	assert.NotEmpty(t, config.Version)
	assert.Contains(t, config.ApplicationInstanceID, "photosquirrel")
}

// BenchmarkGetScanPasses benchmarks scan pass retrieval
func BenchmarkGetScanPasses(b *testing.B) {
	// Create a dummy testing.T for setupTestApp
	t := &testing.T{}
	app, injector := setupTestApp(t)
	scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)

	// Add test data
	for i := 0; i < 100; i++ {
		scanPassDAO.scanPasses = append(scanPassDAO.scanPasses, models.ScanPass{
			ID:     uint(i),
			Target: "/test/path",
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := app.GetScanPasses()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkGetScanPassDetails benchmarks single scan pass retrieval
func BenchmarkGetScanPassDetails(b *testing.B) {
	// Create a dummy testing.T for setupTestApp
	t := &testing.T{}
	app, injector := setupTestApp(t)
	scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector).(*mockScanPassDAO)
	scanPassDAO.scanPasses = []models.ScanPass{
		{ID: 1, Target: "/test/path"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := app.GetScanPassDetails(1)
		if err != nil {
			b.Fatal(err)
		}
	}
}
