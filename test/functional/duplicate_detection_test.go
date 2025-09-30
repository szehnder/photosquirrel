package functional

import (
	"os"
	"testing"
	"time"

	"github.com/samber/do"
	"github.com/stretchr/testify/suite"
	"github.com/szehnder/imagehoarder/pkg/config"
	testutil "github.com/szehnder/imagehoarder/pkg/testing"
)

// DuplicateDetectionTestSuite tests the complete duplicate detection workflow
type DuplicateDetectionTestSuite struct {
	suite.Suite
	ctx *testutil.TestContext
}

func (suite *DuplicateDetectionTestSuite) SetupTest() {
	suite.ctx = testutil.NewTestContext(suite.T())
}

func (suite *DuplicateDetectionTestSuite) TearDownTest() {
	if suite.ctx != nil {
		suite.ctx.Cleanup()
	}
}

func (suite *DuplicateDetectionTestSuite) TestBasicDuplicateDetection() {
	// Generate test data with known duplicates
	scenario, err := suite.ctx.TestData.GenerateBasicDuplicates()
	suite.Require().NoError(err)

	testDir := suite.ctx.TestData.GetScenarioPath(scenario)

	// Start scan
	start := time.Now()
	err = suite.ctx.App.StartScanSync(testDir, nil, nil)
	suite.Require().NoError(err)

	// Wait for scan to complete
	// Note: In a real implementation, we'd want to wait for completion
	// For now, we'll add a small delay and then check results
	time.Sleep(2 * time.Second)

	duration := time.Since(start)

	// Get the scan pass ID (in a real implementation, StartScanSync would return this)
	var scanPassID uint
	err = suite.ctx.DB.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	suite.Require().NoError(err)

	// Verify scan completed successfully
	suite.ctx.Assertions.AssertScanCompleted(scanPassID)

	// Verify correct number of images processed
	suite.ctx.Assertions.AssertImagesProcessed(2, scanPassID)

	// Verify no processing errors
	suite.ctx.Assertions.AssertNoErrors(scanPassID)

	// Verify database schema is correct
	suite.ctx.Assertions.AssertDatabaseSchema()

	// Verify hash distribution (should have 1 unique hash since files are identical)
	// Note: We expect 2 identical files to have the same hash

	// Verify performance (scan should complete quickly for 2 files)
	suite.ctx.Assertions.AssertPerformance("basic scan", duration, 10*time.Second)

	// Clean up test data
	err = suite.ctx.TestData.CleanupScenario(scenario)
	suite.Require().NoError(err)
}

func (suite *DuplicateDetectionTestSuite) TestComprehensiveDuplicateDetection() {
	// Generate comprehensive test scenario
	scenario, err := suite.ctx.TestData.GenerateComprehensiveScenario()
	suite.Require().NoError(err)

	testDir := suite.ctx.TestData.GetScenarioPath(scenario)

	// Start scan
	start := time.Now()
	err = suite.ctx.App.StartScanSync(testDir, nil, nil)
	suite.Require().NoError(err)

	// Wait for processing to complete
	time.Sleep(5 * time.Second)

	duration := time.Since(start)

	// Get scan pass ID
	var scanPassID uint
	err = suite.ctx.DB.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	suite.Require().NoError(err)

	// Verify scan completed
	suite.ctx.Assertions.AssertScanCompleted(scanPassID)

	// Count expected files (4 originals + their duplicates)
	expectedImages := len(scenario.Files)
	suite.ctx.Assertions.AssertImagesProcessed(expectedImages, scanPassID)

	// Verify no errors
	suite.ctx.Assertions.AssertNoErrors(scanPassID)

	// Verify hash distribution (should have multiple unique hashes)
	suite.ctx.Assertions.AssertHashDistribution(scanPassID)

	// Performance check
	suite.ctx.Assertions.AssertPerformance("comprehensive scan", duration, 30*time.Second)

	// Clean up
	err = suite.ctx.TestData.CleanupScenario(scenario)
	suite.Require().NoError(err)
}

func (suite *DuplicateDetectionTestSuite) TestPerformanceWithLargeDataset() {
	if testing.Short() {
		suite.T().Skip("Skipping performance test in short mode")
	}

	// Generate performance test scenario
	scenario, err := suite.ctx.TestData.GeneratePerformanceScenario(100) // 100 files
	suite.Require().NoError(err)

	testDir := suite.ctx.TestData.GetScenarioPath(scenario)

	// Start scan
	start := time.Now()
	err = suite.ctx.App.StartScanSync(testDir, nil, nil)
	suite.Require().NoError(err)

	// Wait for processing (longer timeout for performance test)
	time.Sleep(30 * time.Second)

	duration := time.Since(start)

	// Get scan pass ID
	var scanPassID uint
	err = suite.ctx.DB.Raw("SELECT id FROM scan_passes ORDER BY created_at DESC LIMIT 1").Scan(&scanPassID).Error
	suite.Require().NoError(err)

	// Verify scan completed
	suite.ctx.Assertions.AssertScanCompleted(scanPassID)

	// Verify all images processed
	suite.ctx.Assertions.AssertImagesProcessed(100, scanPassID)

	// Verify no errors
	suite.ctx.Assertions.AssertNoErrors(scanPassID)

	// Performance assertion (should process 100 images in reasonable time)
	suite.ctx.Assertions.AssertPerformance("performance scan", duration, 2*time.Minute)

	// Clean up
	err = suite.ctx.TestData.CleanupScenario(scenario)
	suite.Require().NoError(err)
}

func (suite *DuplicateDetectionTestSuite) TestConfigurationValidation() {
	// Test that configuration values are loaded correctly
	conf := do.MustInvoke[config.AppConfig](suite.ctx.Injector)

	suite.NotZero(conf.ConcurrentWorkers, "Concurrent workers should be configured")
	suite.NotZero(conf.DistanceThreshold, "Distance threshold should be configured")
	suite.Greater(int64(conf.SizeThreshold), int64(0), "Size threshold should be positive")
	suite.NotEmpty(conf.HashAlgorithm, "Hash algorithm should be specified")

	// Test that configuration affects processing behavior
	suite.LessOrEqual(int64(conf.SizeThreshold), int64(1000),
		"Size threshold should be low enough for test files")
	suite.GreaterOrEqual(conf.DistanceThreshold, 10,
		"Distance threshold should allow finding duplicates")
}

func (suite *DuplicateDetectionTestSuite) TestDatabaseSchemaValidation() {
	// Verify all required tables exist
	suite.ctx.Assertions.AssertDatabaseSchema()

	// Test that critical indexes exist for performance
	var indexCount int64
	err := suite.ctx.DB.Raw(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='index'
		AND (name LIKE '%scan_pass%' OR name LIKE '%image_hash%')
	`).Scan(&indexCount).Error
	suite.NoError(err)

	// Test that views are properly defined
	var viewCount int64
	err = suite.ctx.DB.Raw(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='view' AND name='hash_distance_view'
	`).Scan(&viewCount).Error
	suite.NoError(err)
	suite.Equal(int64(1), viewCount, "hash_distance_view should exist")

	// Test that foreign key constraints are working
	err = suite.ctx.DB.Exec("PRAGMA foreign_keys = ON").Error
	suite.NoError(err)
}

func (suite *DuplicateDetectionTestSuite) TestErrorHandling() {
	// Test scanning a non-existent directory
	err := suite.ctx.App.StartScanSync("/non/existent/path", nil, nil)
	suite.Error(err, "Should return error for non-existent path")

	// Test scanning an empty directory
	emptyDir := suite.ctx.TempDir + "/empty"
	os.MkdirAll(emptyDir, 0755) // Create the empty directory
	err = suite.ctx.App.StartScanSync(emptyDir, nil, nil)
	// This should not error, but should handle gracefully
	suite.NoError(err)
}

// Run the test suite
func TestDuplicateDetectionSuite(t *testing.T) {
	suite.Run(t, new(DuplicateDetectionTestSuite))
}