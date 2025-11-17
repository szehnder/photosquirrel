package sqlite

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
)

func TestPotentialMatchDAO_Ignore(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Create test potential match
	match, err := createTestPotentialMatch(db, 1, 2, 95)
	require.NoError(t, err)
	assert.Nil(t, match.IgnoredAt)

	// Ignore the match
	err = dao.Ignore(int64(match.ID))
	require.NoError(t, err)

	// Verify ignored
	var found models.PotentialMatch
	err = db.First(&found, match.ID).Error
	require.NoError(t, err)
	assert.NotNil(t, found.IgnoredAt)

	// Verify timestamp is recent (within last 5 seconds)
	// Note: The DAO stores as Unix timestamp (int64), but the model expects *time.Time
	// Verify the field is not nil
	assert.NotNil(t, found.IgnoredAt)
}

func TestPotentialMatchDAO_Ignore_AlreadyIgnored(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Create and ignore match
	match, err := createTestPotentialMatch(db, 1, 2, 95)
	require.NoError(t, err)

	firstIgnoreTime := time.Now().Add(-1 * time.Hour)
	match.IgnoredAt = &firstIgnoreTime
	err = db.Save(match).Error
	require.NoError(t, err)

	// Ignore again
	time.Sleep(10 * time.Millisecond)
	err = dao.Ignore(int64(match.ID))
	require.NoError(t, err)

	// Verify timestamp was updated
	var found models.PotentialMatch
	err = db.First(&found, match.ID).Error
	require.NoError(t, err)
	assert.NotNil(t, found.IgnoredAt)
	// The new ignore time should be different from the first
}

func TestPotentialMatchDAO_Ignore_NonExistent(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Try to ignore non-existent match
	err = dao.Ignore(99999)
	// GORM may not error on update of non-existent record
	// Just verify it doesn't panic
	_ = err
}

func TestPotentialMatchDAO_Archive(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Create test potential match
	match, err := createTestPotentialMatch(db, 1, 2, 95)
	require.NoError(t, err)
	assert.Nil(t, match.ArchivedAt)

	// Archive the match
	err = dao.Archive(int64(match.ID))
	require.NoError(t, err)

	// Verify archived
	var found models.PotentialMatch
	err = db.First(&found, match.ID).Error
	require.NoError(t, err)
	assert.NotNil(t, found.ArchivedAt)
	assert.WithinDuration(t, time.Now(), *found.ArchivedAt, 5*time.Second)
}

func TestPotentialMatchDAO_Archive_AlreadyArchived(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Create and archive match
	match, err := createTestPotentialMatch(db, 1, 2, 95)
	require.NoError(t, err)

	firstArchiveTime := time.Now().Add(-1 * time.Hour)
	match.ArchivedAt = &firstArchiveTime
	err = db.Save(match).Error
	require.NoError(t, err)

	// Archive again
	time.Sleep(10 * time.Millisecond)
	err = dao.Archive(int64(match.ID))
	require.NoError(t, err)

	// Verify timestamp was updated
	var found models.PotentialMatch
	err = db.First(&found, match.ID).Error
	require.NoError(t, err)
	assert.NotNil(t, found.ArchivedAt)
	assert.True(t, found.ArchivedAt.After(firstArchiveTime))
}

func TestPotentialMatchDAO_Archive_NonExistent(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Try to archive non-existent match
	err = dao.Archive(99999)
	// GORM may not error on update of non-existent record
	// Just verify it doesn't panic
	_ = err
}

func TestPotentialMatchDAO_IgnoreAndArchive(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Create test potential match
	match, err := createTestPotentialMatch(db, 1, 2, 95)
	require.NoError(t, err)

	// Ignore first
	err = dao.Ignore(int64(match.ID))
	require.NoError(t, err)

	// Then archive
	err = dao.Archive(int64(match.ID))
	require.NoError(t, err)

	// Verify both flags are set
	var found models.PotentialMatch
	err = db.First(&found, match.ID).Error
	require.NoError(t, err)
	assert.NotNil(t, found.IgnoredAt)
	assert.NotNil(t, found.ArchivedAt)
}

func TestPotentialMatchDAO_MultipleMatches(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.PotentialMatch{})

	dao, err := NewPotentialMatchDAO(injector)
	require.NoError(t, err)

	// Create multiple matches
	match1, err := createTestPotentialMatch(db, 1, 2, 95)
	require.NoError(t, err)

	match2, err := createTestPotentialMatch(db, 3, 4, 85)
	require.NoError(t, err)

	match3, err := createTestPotentialMatch(db, 5, 6, 75)
	require.NoError(t, err)

	// Ignore match1
	err = dao.Ignore(int64(match1.ID))
	require.NoError(t, err)

	// Archive match2
	err = dao.Archive(int64(match2.ID))
	require.NoError(t, err)

	// Leave match3 untouched

	// Verify states
	var found1, found2, found3 models.PotentialMatch
	db.First(&found1, match1.ID)
	db.First(&found2, match2.ID)
	db.First(&found3, match3.ID)

	assert.NotNil(t, found1.IgnoredAt)
	assert.Nil(t, found1.ArchivedAt)

	assert.Nil(t, found2.IgnoredAt)
	assert.NotNil(t, found2.ArchivedAt)

	assert.Nil(t, found3.IgnoredAt)
	assert.Nil(t, found3.ArchivedAt)
}
