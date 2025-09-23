package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/queue"
	existing_tasks "github.com/szehnder/imagehoarder/pkg/tasks"
	"gorm.io/gorm"
)

// ImageComparisonTask represents a task for comparing images to find duplicates
type ImageComparisonTask struct {
	TaskID      string          `json:"task_id"`
	ImageFileID uint            `json:"image_file_id"`
	ScanPassID  uint            `json:"scan_pass_id"`
	ImageHash   decimal.Decimal `json:"image_hash"`
	HashKind    uint            `json:"hash_kind"`
	retryCount  int

	// Dependencies (injected at runtime)
	db   *gorm.DB        `json:"-"`
	conf config.AppConfig `json:"-"`
}

func NewImageComparisonTask(imageFileID, scanPassID uint, hash decimal.Decimal, hashKind uint) *ImageComparisonTask {
	return &ImageComparisonTask{
		TaskID:      fmt.Sprintf("compare_%d_%d_%d", imageFileID, scanPassID, time.Now().UnixNano()),
		ImageFileID: imageFileID,
		ScanPassID:  scanPassID,
		ImageHash:   hash,
		HashKind:    hashKind,
	}
}

// Task interface implementation
func (t *ImageComparisonTask) ID() string {
	return t.TaskID
}

func (t *ImageComparisonTask) Type() string {
	return "image_comparison"
}

func (t *ImageComparisonTask) QueueName() string {
	return "comparison"
}

func (t *ImageComparisonTask) Priority() int {
	return 100 // Medium priority
}

func (t *ImageComparisonTask) MaxRetries() int {
	return 3
}

func (t *ImageComparisonTask) Marshal() ([]byte, error) {
	return json.Marshal(t)
}

func (t *ImageComparisonTask) Unmarshal(data []byte) error {
	return json.Unmarshal(data, t)
}

func (t *ImageComparisonTask) Execute(ctx context.Context) error {
	if t.db == nil {
		return fmt.Errorf("database not injected")
	}

	// Use existing comparison logic via ImageComparator
	comparator := &existing_tasks.ImageComparator{
		Conf: t.conf,
		DB:   t.db,
	}

	payload := existing_tasks.ImageComparePayload{
		ImageFileId: t.ImageFileID,
		ScanPassId:  t.ScanPassID,
		ImageHash:   t.ImageHash,
		HashKind:    t.HashKind,
	}

	return comparator.ImageComparisonHandler(payload)
}

// SetDependencies injects the required dependencies
func (t *ImageComparisonTask) SetDependencies(db *gorm.DB, conf config.AppConfig) {
	t.db = db
	t.conf = conf
}

// Factory function for dependency injection
func ImageComparisonTaskFactory(db *gorm.DB, conf config.AppConfig) queue.TaskFactory {
	return func() queue.Task {
		task := &ImageComparisonTask{}
		task.SetDependencies(db, conf)
		return task
	}
}