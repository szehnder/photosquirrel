package functional

import (
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/suite"
	"github.com/szehnder/imagehoarder/pkg/config"
	testutil "github.com/szehnder/imagehoarder/pkg/testing"
)

// SyncDiagnosisTestSuite tests to help diagnose sync issues
type SyncDiagnosisTestSuite struct {
	suite.Suite
	ctx *testutil.TestContext
}

func (suite *SyncDiagnosisTestSuite) SetupTest() {
	suite.ctx = testutil.NewTestContext(suite.T())
}

func (suite *SyncDiagnosisTestSuite) TestBasicScanWorkflow() {
	// This test will help us understand what's happening in the scan workflow

	// Generate test data with known duplicates
	scenario, err := suite.ctx.TestData.GenerateBasicDuplicates()
	suite.Require().NoError(err)

	testDir := suite.ctx.TestData.GetScenarioPath(scenario)
	suite.T().Logf("Test directory: %s", testDir)

	// Start scan with detailed logging
	suite.T().Logf("Starting scan of directory: %s", testDir)
	start := time.Now()
	err = suite.ctx.App.StartScan(testDir, nil, nil)
	suite.Require().NoError(err)

	// Wait and check scan progress every second for detailed logging
	for i := 0; i < 30; i++ {
		time.Sleep(1 * time.Second)

		// Check if we have any scan passes
		var scanCount int64
		suite.ctx.DB.Model(&struct{ ID uint }{}).Table("scan_passes").Count(&scanCount)
		suite.T().Logf("After %d seconds: scan_passes count = %d", i+1, scanCount)

		if scanCount > 0 {
			// Get the latest scan pass
			var scanPassID uint
			err = suite.ctx.DB.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
			if err == nil && scanPassID > 0 {
				suite.T().Logf("Found scan pass ID: %d", scanPassID)

				// Check scan pass status
				var status, currentStep string
				var imagesFound, imagesProcessed int64
				err = suite.ctx.DB.Raw(`
					SELECT status, current_step, images_found, images_processed
					FROM scan_passes WHERE id = ?
				`, scanPassID).Row().Scan(&status, &currentStep, &imagesFound, &imagesProcessed)

				if err == nil {
					suite.T().Logf("Scan %d status: %s, step: %s, found: %d, processed: %d",
						scanPassID, status, currentStep, imagesFound, imagesProcessed)
				}

				// Check if scan is complete
				var finishedTime *string
				err = suite.ctx.DB.Raw("SELECT finished_time FROM scan_passes WHERE id = ?", scanPassID).Row().Scan(&finishedTime)
				if err == nil && finishedTime != nil {
					suite.T().Logf("Scan completed!")
					break
				}
			}
		}
	}

	duration := time.Since(start)
	suite.T().Logf("Total test duration: %v", duration)

	// Final verification
	var finalScanPassID uint
	err = suite.ctx.DB.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&finalScanPassID).Error

	if err != nil || finalScanPassID == 0 {
		suite.T().Errorf("No scan pass found after 30 seconds")
		return
	}

	suite.T().Logf("Final scan pass ID: %d", finalScanPassID)

	// Check final results
	var imageCount int64
	suite.ctx.DB.Model(&struct{ ID uint }{}).Table("image_files").Where("scan_pass_id = ?", finalScanPassID).Count(&imageCount)
	suite.T().Logf("Final image count: %d", imageCount)

	var matchCount int64
	suite.ctx.DB.Model(&struct{ ID uint }{}).Table("potential_matches").Where("scan_pass_id = ?", finalScanPassID).Count(&matchCount)
	suite.T().Logf("Final match count: %d", matchCount)

	// Clean up
	err = suite.ctx.TestData.CleanupScenario(scenario)
	suite.Require().NoError(err)
}

func (suite *SyncDiagnosisTestSuite) TestConfigurationCheck() {
	// Check configuration that might affect sync
	conf := do.MustInvoke[config.AppConfig](suite.ctx.Injector)

	suite.T().Logf("Configuration check:")
	suite.T().Logf("  ConcurrentWorkers: %d", conf.ConcurrentWorkers)
	suite.T().Logf("  DistanceThreshold: %d", conf.DistanceThreshold)
	suite.T().Logf("  SizeThreshold: %d", conf.SizeThreshold)
	suite.T().Logf("  HashAlgorithm: %s", conf.HashAlgorithm)
	suite.T().Logf("  DatabaseType: %s", conf.DatabaseType)

	// Check if queue configuration might be affecting things
	suite.T().Logf("  Queue DefaultWorkers: %d", conf.Queue.DefaultWorkers)
	suite.T().Logf("  Queue MonitoringEnabled: %t", conf.Queue.MonitoringEnabled)
	suite.T().Logf("  Queue StorePath: %s", conf.Queue.StorePath)
}

func (suite *SyncDiagnosisTestSuite) TestDatabaseConnections() {
	// Test database connectivity and schema
	suite.T().Logf("Testing database connections...")

	// Test basic connectivity
	sqlDB, err := suite.ctx.DB.DB()
	suite.Require().NoError(err)

	err = sqlDB.Ping()
	suite.Require().NoError(err)
	suite.T().Logf("Database ping: OK")

	// Check schema
	tables := []string{"scan_passes", "image_files", "potential_matches"}
	for _, table := range tables {
		var count int64
		err = suite.ctx.DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count).Error
		suite.NoError(err)
		exists := count > 0
		suite.T().Logf("Table %s exists: %t", table, exists)
	}

	// Check view
	var viewCount int64
	err = suite.ctx.DB.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type='view' AND name='hash_distance_view'").Scan(&viewCount).Error
	suite.NoError(err)
	viewExists := viewCount > 0
	suite.T().Logf("View hash_distance_view exists: %t", viewExists)
}

func (suite *SyncDiagnosisTestSuite) TestWorkerPoolBehavior() {
	// Test if worker pool is functioning correctly
	suite.T().Logf("Testing worker pool behavior...")

	// This would require access to internal worker pool state
	// For now, just verify that scans can be started
	scenario, err := suite.ctx.TestData.GenerateBasicDuplicates()
	suite.Require().NoError(err)
	defer suite.ctx.TestData.CleanupScenario(scenario)

	testDir := suite.ctx.TestData.GetScenarioPath(scenario)

	// Try to start a scan
	err = suite.ctx.App.StartScan(testDir, nil, nil)
	if err != nil {
		suite.T().Errorf("Failed to start scan: %v", err)
	} else {
		suite.T().Logf("Scan started successfully")
	}
}

// Run the test suite
func TestSyncDiagnosisSuite(t *testing.T) {
	suite.Run(t, new(SyncDiagnosisTestSuite))
}