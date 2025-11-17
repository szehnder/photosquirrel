package sqlite

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/szehnder/imagehoarder/pkg/models"
)

func TestFlaggedImageDAO_FlagImage(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create test image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Flag the image
	notes := "Important image"
	tags := []string{"family", "vacation"}
	flagged, err := dao.FlagImage(image.ID, notes, tags)
	require.NoError(t, err)
	assert.NotNil(t, flagged)
	assert.Equal(t, image.ID, flagged.ImageFileID)
	assert.Equal(t, notes, flagged.Notes)

	// Verify tags JSON
	var parsedTags []string
	err = json.Unmarshal([]byte(flagged.Tags), &parsedTags)
	require.NoError(t, err)
	assert.Equal(t, tags, parsedTags)

	// Verify ImageFile is preloaded
	assert.NotNil(t, flagged.ImageFile)
	assert.Equal(t, image.ID, flagged.ImageFile.ID)
}

func TestFlaggedImageDAO_FlagImage_EmptyNotesAndTags(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create test image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Flag with empty notes and no tags
	flagged, err := dao.FlagImage(image.ID, "", []string{})
	require.NoError(t, err)
	assert.NotNil(t, flagged)
	assert.Empty(t, flagged.Notes)
	assert.Equal(t, "[]", flagged.Tags)
}

func TestFlaggedImageDAO_FlagImage_DuplicateFlag(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create test image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Flag the image
	_, err = dao.FlagImage(image.ID, "First flag", []string{"tag1"})
	require.NoError(t, err)

	// Try to flag again (should fail due to unique constraint)
	_, err = dao.FlagImage(image.ID, "Second flag", []string{"tag2"})
	assert.Error(t, err)
}

func TestFlaggedImageDAO_UnflagImage(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create and flag image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)
	_, err = dao.FlagImage(image.ID, "Test", []string{})
	require.NoError(t, err)

	// Verify flagged
	isFlagged, err := dao.IsFlagged(image.ID)
	require.NoError(t, err)
	assert.True(t, isFlagged)

	// Unflag
	err = dao.UnflagImage(image.ID)
	require.NoError(t, err)

	// Verify unflagged
	isFlagged, err = dao.IsFlagged(image.ID)
	require.NoError(t, err)
	assert.False(t, isFlagged)
}

func TestFlaggedImageDAO_UnflagImage_NotFlagged(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Try to unflag non-flagged image
	err = dao.UnflagImage(999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "image not flagged")
}

func TestFlaggedImageDAO_UpdateFlaggedImageNotes(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create and flag image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)
	_, err = dao.FlagImage(image.ID, "Original notes", []string{})
	require.NoError(t, err)

	// Update notes
	newNotes := "Updated notes"
	err = dao.UpdateFlaggedImageNotes(image.ID, newNotes)
	require.NoError(t, err)

	// Verify updated
	flagged, err := dao.GetFlaggedImage(image.ID)
	require.NoError(t, err)
	assert.Equal(t, newNotes, flagged.Notes)
}

func TestFlaggedImageDAO_UpdateFlaggedImageNotes_NotFlagged(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Try to update notes for non-flagged image
	err = dao.UpdateFlaggedImageNotes(999, "Notes")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "image not flagged")
}

func TestFlaggedImageDAO_UpdateFlaggedImageTags(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create and flag image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)
	_, err = dao.FlagImage(image.ID, "Notes", []string{"old_tag"})
	require.NoError(t, err)

	// Update tags
	newTags := []string{"new_tag1", "new_tag2"}
	err = dao.UpdateFlaggedImageTags(image.ID, newTags)
	require.NoError(t, err)

	// Verify updated
	flagged, err := dao.GetFlaggedImage(image.ID)
	require.NoError(t, err)
	var parsedTags []string
	err = json.Unmarshal([]byte(flagged.Tags), &parsedTags)
	require.NoError(t, err)
	assert.Equal(t, newTags, parsedTags)
}

func TestFlaggedImageDAO_UpdateFlaggedImageTags_NotFlagged(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Try to update tags for non-flagged image
	err = dao.UpdateFlaggedImageTags(999, []string{"tag"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "image not flagged")
}

func TestFlaggedImageDAO_GetFlaggedImage(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create and flag image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)
	original, err := dao.FlagImage(image.ID, "Test notes", []string{"tag1"})
	require.NoError(t, err)

	// Get flagged image
	flagged, err := dao.GetFlaggedImage(image.ID)
	require.NoError(t, err)
	assert.NotNil(t, flagged)
	assert.Equal(t, original.ID, flagged.ID)
	assert.Equal(t, original.Notes, flagged.Notes)
	assert.NotNil(t, flagged.ImageFile)
}

func TestFlaggedImageDAO_GetFlaggedImage_NotFlagged(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Get non-flagged image
	flagged, err := dao.GetFlaggedImage(999)
	require.NoError(t, err)
	assert.Nil(t, flagged)
}

func TestFlaggedImageDAO_GetAllFlaggedImages(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create and flag multiple images
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)

	image1, err := createTestImageFileWithDetails(db, scanPass.ID, "image1.jpg", 1024)
	require.NoError(t, err)
	_, err = dao.FlagImage(image1.ID, "Image 1", []string{})
	require.NoError(t, err)

	time.Sleep(10 * time.Millisecond) // Ensure different timestamps

	image2, err := createTestImageFileWithDetails(db, scanPass.ID, "image2.jpg", 2048)
	require.NoError(t, err)
	_, err = dao.FlagImage(image2.ID, "Image 2", []string{})
	require.NoError(t, err)

	// Get all flagged images
	flagged, err := dao.GetAllFlaggedImages()
	require.NoError(t, err)
	assert.Len(t, flagged, 2)

	// Verify ordering (DESC by flagged_at)
	assert.Equal(t, image2.ID, flagged[0].ImageFileID)
	assert.Equal(t, image1.ID, flagged[1].ImageFileID)

	// Verify ImageFile is preloaded
	assert.NotNil(t, flagged[0].ImageFile)
	assert.NotNil(t, flagged[1].ImageFile)
}

func TestFlaggedImageDAO_GetAllFlaggedImages_Empty(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Get all with no flagged images
	flagged, err := dao.GetAllFlaggedImages()
	require.NoError(t, err)
	assert.Len(t, flagged, 0)
}

func TestFlaggedImageDAO_IsFlagged(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create test image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)

	// Check not flagged
	isFlagged, err := dao.IsFlagged(image.ID)
	require.NoError(t, err)
	assert.False(t, isFlagged)

	// Flag the image
	_, err = dao.FlagImage(image.ID, "Test", []string{})
	require.NoError(t, err)

	// Check is flagged
	isFlagged, err = dao.IsFlagged(image.ID)
	require.NoError(t, err)
	assert.True(t, isFlagged)
}

func TestFlaggedImageDAO_MarkAsExported(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{}, &models.ImageFile{}, &models.ScanPass{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Create and flag image
	scanPass, err := createTestScanPass(db)
	require.NoError(t, err)
	image, err := createTestImageFile(db, scanPass.ID)
	require.NoError(t, err)
	_, err = dao.FlagImage(image.ID, "Test", []string{})
	require.NoError(t, err)

	// Mark as exported
	exportPath := "/export/path/image.jpg"
	err = dao.MarkAsExported(image.ID, exportPath)
	require.NoError(t, err)

	// Verify exported
	flagged, err := dao.GetFlaggedImage(image.ID)
	require.NoError(t, err)
	assert.NotNil(t, flagged.ExportedAt)
	assert.WithinDuration(t, time.Now(), *flagged.ExportedAt, 5*time.Second)
	assert.NotEmpty(t, flagged.ExportPath)
	assert.Equal(t, exportPath, flagged.ExportPath)
}

func TestFlaggedImageDAO_MarkAsExported_NotFlagged(t *testing.T) {
	injector, db := setupTestDB(t)
	defer db.Migrator().DropTable(&models.FlaggedImage{})

	dao, err := NewFlaggedImageDAO(injector)
	require.NoError(t, err)

	// Try to mark non-flagged image as exported
	err = dao.MarkAsExported(999, "/export/path")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "image not flagged")
}
