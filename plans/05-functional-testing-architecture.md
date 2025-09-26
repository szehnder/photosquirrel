# Photo Squirrel Functional Testing Architecture

## Current Problem Statement

We're experiencing critical issues with the Photo Squirrel application that are difficult to debug and test:

1. **Manual UI Testing Only**: Currently requires manual scanning through the Wails UI to test duplicate detection
2. **Configuration Issues**: Size thresholds, database settings, and queue processing have multiple sources of truth
3. **No End-to-End Validation**: Can't verify the complete workflow from scan → process → detect duplicates → display results
4. **Database State Issues**: Missing tables (`hash_distance`), configuration conflicts, and migration inconsistencies
5. **Queue Processing Opacity**: Background tasks fail silently with no clear feedback

## Goals

1. **Automated Functional Testing**: Programmatically drive the entire duplicate detection workflow
2. **Configuration Validation**: Ensure all settings sources are consistent and correct
3. **End-to-End Coverage**: Test the complete pipeline from file scan to duplicate results
4. **Database Integrity**: Validate schema, migrations, and data consistency
5. **Queue Health Monitoring**: Verify background processing works correctly
6. **Regression Prevention**: Catch issues before they reach manual testing

## Testing Architecture Design

### 1. Multi-Layer Testing Approach

```
┌─────────────────────────────────────────────────────────────┐
│                     Integration Tests                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │  CLI Testing    │  │  API Testing    │  │  DB Testing     │ │
│  │                 │  │                 │  │                 │ │
│  │ • task commands │  │ • Wails methods │  │ • Schema        │ │
│  │ • File I/O      │  │ • HTTP APIs     │  │ • Migrations    │ │
│  │ • Exit codes    │  │ • Queue APIs    │  │ • Data integrity│ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────────┐
│                    Functional Tests                         │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐ │
│  │ E2E Workflows   │  │ Test Data Mgmt  │  │ Result Validate │ │
│  │                 │  │                 │  │                 │ │
│  │ • Scan → Dupes  │  │ • Reset system  │  │ • Match accuracy│ │
│  │ • Configuration │  │ • Generate data │  │ • Performance   │ │
│  │ • Error handling│  │ • Clean state   │  │ • Queue status  │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 2. Test Execution Strategies

#### A. Headless API Testing (Primary)
- **Direct Go Method Calls**: Test `App` struct methods directly without UI
- **Isolated Database**: Use in-memory SQLite for fast, clean tests
- **Controlled Test Data**: Generate known duplicate scenarios programmatically
- **Queue Simulation**: Mock or test queue processing in isolation

#### B. CLI Integration Testing (Secondary)
- **Task Command Testing**: Verify `task find-downloads`, `task reset-testdata` work correctly
- **Exit Code Validation**: Ensure commands fail appropriately
- **Output Parsing**: Validate console output matches expected results

#### C. HTTP API Testing (Optional)
- **Queue Monitoring API**: Test the monitoring server endpoints
- **Configuration API**: If we expose settings via HTTP
- **Health Check Endpoints**: Monitor system state

### 3. Test Data Management System

#### Enhanced Reset System
Extend the current `task reset-testdata` to support:

```bash
# Reset to specific scenarios
task reset-testdata --scenario=basic           # 2 identical files
task reset-testdata --scenario=comprehensive  # Current 105 files
task reset-testdata --scenario=edge-cases     # Corrupted, large, tiny files
task reset-testdata --scenario=performance    # 1000+ files for stress testing

# Reset with specific configurations
task reset-testdata --size-threshold=100 --distance-threshold=5
```

#### Known Test Scenarios
1. **Basic Duplicates**: 2-5 identical files with different names
2. **Resized Duplicates**: Same image at different resolutions
3. **Cropped Duplicates**: Slightly cropped versions
4. **Quality Variants**: Different JPEG compression levels
5. **False Positives**: Similar but different images
6. **Edge Cases**: Corrupted files, empty files, non-images
7. **Performance**: Large datasets (500+ files)
8. **Mixed Categories**: Photos, screenshots, logos, documents

### 4. Test Framework Implementation

#### Core Test Infrastructure (`pkg/testing/`)

```go
// Testing utilities package
package testing

type TestContext struct {
    DB          *gorm.DB
    TempDir     string
    App         *app.App
    TestData    *TestDataManager
    Assertions  *TestAssertions
}

type TestDataManager struct {
    // Generate controlled test scenarios
    GenerateBasicDuplicates(count int) []string
    GenerateResizedSet(original string, sizes []int) []string
    GenerateCorruptedFiles(count int) []string
    CleanupTestData()
}

type TestAssertions struct {
    // Domain-specific assertions
    AssertDuplicatesFound(expected int, actual []models.PotentialMatch)
    AssertConfigurationValid(config models.AppSettings)
    AssertQueueProcessed(queueName string, taskCount int)
    AssertDatabaseSchema()
}
```

#### Functional Test Suites

```go
// End-to-end workflow tests
type E2ETestSuite struct {
    suite.Suite
    ctx *TestContext
}

func (s *E2ETestSuite) TestBasicDuplicateDetection() {
    // 1. Generate test data
    files := s.ctx.TestData.GenerateBasicDuplicates(2)

    // 2. Run scan
    err := s.ctx.App.StartScan(s.ctx.TempDir, &[]int{100}[0], nil)

    // 3. Wait for processing
    s.ctx.WaitForQueueCompletion("comparison", 30*time.Second)

    // 4. Validate results
    matches := s.ctx.App.GetPotentialMatches(scanPassID)
    s.ctx.Assertions.AssertDuplicatesFound(1, matches)
}
```

### 5. Configuration Testing Strategy

#### Multi-Source Configuration Validation
Test all configuration sources are consistent:

1. **Config File** (`pkg/config/app-config.go`)
2. **Database Settings** (`app_settings` table)
3. **Environment Variables**
4. **Default Values** in various services
5. **Migration Defaults**

```go
func TestConfigurationConsistency(t *testing.T) {
    // Load config from all sources
    configFile := config.LoadConfig()
    dbSettings := loadDatabaseSettings()
    envSettings := loadEnvironmentConfig()

    // Assert all size thresholds match
    assert.Equal(t, configFile.SizeThreshold, dbSettings.SizeThreshold)
    assert.Equal(t, configFile.SizeThreshold, envSettings.SizeThreshold)
}
```

### 6. Database Testing Strategy

#### Schema Validation
```go
func TestDatabaseSchema(t *testing.T) {
    // Verify all required tables exist
    tables := []string{"image_files", "scan_passes", "potential_matches", "app_settings"}
    for _, table := range tables {
        assert.True(t, db.Migrator().HasTable(table))
    }

    // Verify required views exist
    views := []string{"hash_distance_view", "potential_match_details_view"}
    for _, view := range views {
        var count int
        err := db.Raw("SELECT COUNT(*) FROM ? LIMIT 1", view).Scan(&count).Error
        assert.NoError(t, err, "View %s should exist", view)
    }
}
```

#### Migration Testing
```go
func TestMigrationConsistency(t *testing.T) {
    // Test migration up/down cycles
    manager := database.NewMigrationManager(db, dataPath)

    // Apply all migrations
    err := manager.RunAllPendingMigrations(false)
    assert.NoError(t, err)

    // Verify schema is correct
    assertSchemaComplete(t, db)

    // Test rollback (if supported)
    // err = manager.RollbackLastMigration()
    // assert.NoError(t, err)
}
```

### 7. Queue Processing Testing

#### Queue Health Monitoring
```go
func TestQueueProcessing(t *testing.T) {
    // Start queue manager
    queueManager := setupTestQueueManager()

    // Enqueue test comparison tasks
    task := tasks.NewImageComparisonTask(imageID1, scanPassID, hash1, hashKind)
    err := queueManager.Enqueue("comparison", task)
    assert.NoError(t, err)

    // Wait for processing
    waitForQueueCompletion(t, queueManager, "comparison", 10*time.Second)

    // Verify results stored in database
    var matches []models.PotentialMatch
    db.Where("scan_pass_id = ?", scanPassID).Find(&matches)
    assert.NotEmpty(t, matches)
}
```

### 8. Performance Testing

#### Stress Testing with Large Datasets
```go
func TestLargeDatasetPerformance(t *testing.T) {
    // Generate 1000 test images with known duplicates
    testData := generateLargeTestSet(1000, 50) // 1000 images, 50 duplicate pairs

    start := time.Now()

    // Run complete workflow
    err := app.StartScan(testData.Directory, &[]int{100}[0], nil)
    assert.NoError(t, err)

    // Measure processing time
    duration := time.Since(start)
    t.Logf("Processed 1000 images in %v", duration)

    // Performance assertions
    assert.Less(t, duration, 5*time.Minute, "Processing should complete within 5 minutes")

    // Accuracy assertions
    matches := app.GetPotentialMatches(scanPassID)
    assert.GreaterOrEqual(t, len(matches), 45, "Should find at least 90% of duplicates")
}
```

### 9. Test Execution Integration

#### CI/CD Integration
```yaml
# .github/workflows/functional-tests.yml
name: Functional Tests
on: [push, pull_request]
jobs:
  functional-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
      - name: Run Unit Tests
        run: go test ./pkg/...
      - name: Run Functional Tests
        run: go test ./test/functional/...
      - name: Run E2E Tests
        run: go test ./test/e2e/...
```

#### Local Development
```bash
# Run all functional tests
make test-functional

# Run specific test suites
make test-e2e
make test-config
make test-queue
make test-performance

# Generate test coverage report
make test-coverage
```

### 10. Implementation Roadmap

#### Phase 1: Foundation (Week 1)
- [ ] Create `pkg/testing/` infrastructure
- [ ] Implement `TestContext` and `TestDataManager`
- [ ] Fix current database schema issues (missing `hash_distance` table)
- [ ] Create basic duplicate detection functional test

#### Phase 2: Core Testing (Week 2)
- [ ] Implement configuration consistency testing
- [ ] Add database schema validation tests
- [ ] Create queue processing tests
- [ ] Expand test data scenarios

#### Phase 3: Advanced Testing (Week 3)
- [ ] Add performance testing suite
- [ ] Implement stress testing with large datasets
- [ ] Create regression test suite
- [ ] Add CI/CD integration

#### Phase 4: Integration (Week 4)
- [ ] Integrate with existing CLI testing
- [ ] Add monitoring and alerting for test failures
- [ ] Create test reporting dashboard
- [ ] Document testing procedures

## Benefits

1. **Faster Development**: Catch issues immediately without manual UI testing
2. **Regression Prevention**: Automated testing prevents breaking existing functionality
3. **Configuration Confidence**: Ensure all settings sources are consistent
4. **Performance Monitoring**: Track performance regression over time
5. **Database Integrity**: Verify schema and data consistency
6. **Queue Reliability**: Ensure background processing works correctly

## Current Issues to Address

Based on our debugging session, these are immediate issues the testing framework should catch:

1. **Size Threshold Conflicts**: Multiple sources of truth (config file vs database vs service defaults)
2. **Missing Database Tables**: `hash_distance` table missing, causing comparison failures
3. **Queue Processing Failures**: Background tasks failing silently
4. **Migration Inconsistencies**: Database schema not matching expected structure
5. **Configuration Loading**: App not reading updated configuration values

This testing architecture will help us systematically identify, fix, and prevent these types of issues going forward.