package tasks

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewImageComparisonTask(t *testing.T) {
	hash := decimal.NewFromInt(12345)
	task, err := NewImageComparisonTask(1, 2, hash, 3)
	require.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, TypeImageCompare, task.Type())

	// Unmarshal and verify payload
	var payload ImageComparePayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, uint(1), payload.ImageFileId)
	assert.Equal(t, uint(2), payload.ScanPassId)
	assert.True(t, hash.Equal(payload.ImageHash))
	assert.Equal(t, uint(3), payload.HashKind)
}

func TestNewImageComparisonTask_ZeroValues(t *testing.T) {
	hash := decimal.NewFromInt(0)
	task, err := NewImageComparisonTask(0, 0, hash, 0)
	require.NoError(t, err)
	assert.NotNil(t, task)

	var payload ImageComparePayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, uint(0), payload.ImageFileId)
	assert.Equal(t, uint(0), payload.ScanPassId)
	assert.True(t, hash.Equal(payload.ImageHash))
	assert.Equal(t, uint(0), payload.HashKind)
}

func TestNewImageComparisonTask_LargeValues(t *testing.T) {
	hash := decimal.NewFromString("999999999999999999")
	require.NotNil(t, hash)
	task, err := NewImageComparisonTask(999999, 888888, *hash, 777)
	require.NoError(t, err)
	assert.NotNil(t, task)

	var payload ImageComparePayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, uint(999999), payload.ImageFileId)
	assert.Equal(t, uint(888888), payload.ScanPassId)
}

func TestNewImageClassificationTask(t *testing.T) {
	task, err := NewImageClassificationTask(1, 2, "/path/to/image.jpg", "image.jpg")
	require.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, TypeImageClassify, task.Type())

	// Unmarshal and verify payload
	var payload ImageClassifyPayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, uint(1), payload.ImageFileId)
	assert.Equal(t, uint(2), payload.ScanPassId)
	assert.Equal(t, "/path/to/image.jpg", payload.FilePath)
	assert.Equal(t, "image.jpg", payload.FileName)
}

func TestNewImageClassificationTask_EmptyPath(t *testing.T) {
	task, err := NewImageClassificationTask(1, 2, "", "")
	require.NoError(t, err)
	assert.NotNil(t, task)

	var payload ImageClassifyPayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Empty(t, payload.FilePath)
	assert.Empty(t, payload.FileName)
}

func TestNewImageClassificationTask_LongPath(t *testing.T) {
	longPath := "/very/long/path/with/many/nested/directories/to/test/handling/of/long/file/paths/image.jpg"
	longFileName := "very_long_file_name_with_lots_of_characters_to_test_filename_handling.jpg"

	task, err := NewImageClassificationTask(1, 2, longPath, longFileName)
	require.NoError(t, err)
	assert.NotNil(t, task)

	var payload ImageClassifyPayload
	err = json.Unmarshal(task.Payload(), &payload)
	require.NoError(t, err)
	assert.Equal(t, longPath, payload.FilePath)
	assert.Equal(t, longFileName, payload.FileName)
}
