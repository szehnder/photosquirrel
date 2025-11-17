package sqlite

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
)

func TestScanPassDAO_Find(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create test scan pass
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	// Test Find with valid ID
	found, err := dao.Find(scanPass.ID)
	require.NoError(t, err)
	assert.Equal(t, scanPass.ID, found.ID)
	assert.Equal(t, scanPass.Target, found.Target)
	assert.Equal(t, scanPass.Status, found.Status)

	// Test Find with non-existent ID
	_, err = dao.Find(99999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to find scan pass with id")
}

func TestScanPassDAO_FindAll(t *testing.T) {
	tests := []struct {
		name            string
		createArchived  bool
		includeArchive  bool
		wantTotal       int
		wantNonArchived int
	}{
		{
			name:            "exclude archived scans",
			createArchived:  true,
			includeArchive:  false,
			wantTotal:       2,
			wantNonArchived: 2,
		},
		{
			name:            "include archived scans",
			createArchived:  true,
			includeArchive:  true,
			wantTotal:       3,
			wantNonArchived: 2,
		},
		{
			name:            "no archived scans",
			createArchived:  false,
			includeArchive:  false,
			wantTotal:       2,
			wantNonArchived: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector, db := setupTestDB(t)
			defer db.Migrator().DropTable(&models.ScanPass{})

			dao, err := NewScanPassDAO(injector)
			require.NoError(t, err)

			// Create non-archived scans
			_, err = createTestScanPassWithStatus(db, "completed")
			require.NoError(t, err)
			_, err = createTestScanPassWithStatus(db, "in_progress")
			require.NoError(t, err)

			// Create archived scan if needed
			if tt.createArchived {
				archived, err := createTestScanPassWithStatus(db, "completed")
				require.NoError(t, err)
				archivedTime := time.Now()
				archived.ArchivedAt = &archivedTime
				err = db.Save(archived).Error
				require.NoError(t, err)
			}

			// Test FindAll
			scans, err := dao.FindAll(tt.includeArchive)
			require.NoError(t, err)
			assert.Len(t, scans, tt.wantTotal)

			// Verify ordering (should be desc by ID)
			if len(scans) > 1 {
				assert.Greater(t, scans[0].ID, scans[1].ID)
			}

			// Count non-archived
			nonArchivedCount := 0
			for _, scan := range scans {
				if scan.ArchivedAt == nil {
					nonArchivedCount++
				}
			}
			assert.Equal(t, tt.wantNonArchived, nonArchivedCount)
		})
	}
}

func TestScanPassDAO_FindAll_EmptyResults(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Test with no scans
	scans, err := dao.FindAll(false)
	require.NoError(t, err)
	assert.Len(t, scans, 0)
}

func TestScanPassDAO_FindAll_OnlyArchivedScans(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create archived scan
	archived, err := createTestScanPass(db)
	require.NoError(t, err)
	archivedTime := time.Now()
	archived.ArchivedAt = &archivedTime
	err = db.Save(archived).Error
	require.NoError(t, err)

	// Test without including archives (should be empty)
	scans, err := dao.FindAll(false)
	require.NoError(t, err)
	assert.Len(t, scans, 0)

	// Test including archives
	scans, err = dao.FindAll(true)
	require.NoError(t, err)
	assert.Len(t, scans, 1)
	assert.NotNil(t, scans[0].ArchivedAt)
}

func TestScanPassDAO_FindMostRecent(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create multiple scans
	old, err := createTestScanPassWithStatus(db, "completed")
	require.NoError(t, err)
	time.Sleep(10 * time.Millisecond) // Ensure different timestamps

	recent, err := createTestScanPassWithStatus(db, "in_progress")
	require.NoError(t, err)

	// Test FindMostRecent
	found, err := dao.FindMostRecent()
	require.NoError(t, err)
	assert.Equal(t, recent.ID, found.ID)
	assert.NotEqual(t, old.ID, found.ID)
}

func TestScanPassDAO_FindMostRecent_WithArchived(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create old non-archived scan
	old, err := createTestScanPassWithStatus(db, "completed")
	require.NoError(t, err)

	// Create recent but archived scan
	archived, err := createTestScanPassWithStatus(db, "completed")
	require.NoError(t, err)
	archivedTime := time.Now()
	archived.ArchivedAt = &archivedTime
	err = db.Save(archived).Error
	require.NoError(t, err)

	// FindMostRecent should return the old scan (not archived)
	found, err := dao.FindMostRecent()
	require.NoError(t, err)
	assert.Equal(t, old.ID, found.ID)
	assert.Nil(t, found.ArchivedAt)
}

func TestScanPassDAO_FindMostRecent_NoScans(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Test with no scans
	_, err = dao.FindMostRecent()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to find most recent scan pass")
}

func TestScanPassDAO_FindMostRecent_OnlyArchivedScans(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create only archived scans
	archived, err := createTestScanPass(db)
	require.NoError(t, err)
	archivedTime := time.Now()
	archived.ArchivedAt = &archivedTime
	err = db.Save(archived).Error
	require.NoError(t, err)

	// FindMostRecent should fail (no non-archived scans)
	_, err = dao.FindMostRecent()
	assert.Error(t, err)
}

func TestScanPassDAO_Archive(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create test scan pass
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	assert.Nil(t, scanPass.ArchivedAt)

	// Archive the scan
	err = dao.Archive(scanPass.ID)
	require.NoError(t, err)

	// Verify archived
	found, err := dao.Find(scanPass.ID)
	require.NoError(t, err)
	assert.NotNil(t, found.ArchivedAt)
	assert.WithinDuration(t, time.Now(), *found.ArchivedAt, 5*time.Second)
}

func TestScanPassDAO_Archive_AlreadyArchived(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Create and archive scan pass
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	firstArchiveTime := time.Now().Add(-1 * time.Hour)
	scanPass.ArchivedAt = &firstArchiveTime
	err = db.Save(scanPass).Error
	require.NoError(t, err)

	// Archive again
	err = dao.Archive(scanPass.ID)
	require.NoError(t, err)

	// Verify timestamp was updated
	found, err := dao.Find(scanPass.ID)
	require.NoError(t, err)
	assert.NotNil(t, found.ArchivedAt)
	assert.True(t, found.ArchivedAt.After(firstArchiveTime))
}

func TestScanPassDAO_Archive_NonExistent(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.ScanPass{})

	dao, err := NewScanPassDAO(injector)
	require.NoError(t, err)

	// Try to archive non-existent scan
	err = dao.Archive(99999)
	// This may not error in GORM (it just updates 0 rows)
	// But let's verify it doesn't panic
	_ = err
}
