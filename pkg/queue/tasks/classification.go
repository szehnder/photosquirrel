package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/queue"
	existing_tasks "github.com/szehnder/imagehoarder/pkg/tasks"
	"gorm.io/gorm"
)

// ImageClassificationTask represents a task for AI-based image classification
type ImageClassificationTask struct {
	TaskID      string `json:"task_id"`
	ImageFileID uint   `json:"image_file_id"`
	ScanPassID  uint   `json:"scan_pass_id"`
	FilePath    string `json:"file_path"`
	FileName    string `json:"file_name"`
	retryCount  int

	// Dependencies (injected at runtime)
	db   *gorm.DB        `json:"-"`
	conf config.AppConfig `json:"-"`
}

func NewImageClassificationTask(imageFileID, scanPassID uint, filePath, fileName string) *ImageClassificationTask {
	return &ImageClassificationTask{
		TaskID:      fmt.Sprintf("classify_%d_%d_%d", imageFileID, scanPassID, time.Now().UnixNano()),
		ImageFileID: imageFileID,
		ScanPassID:  scanPassID,
		FilePath:    filePath,
		FileName:    fileName,
	}
}

// Task interface implementation
func (t *ImageClassificationTask) ID() string {
	return t.TaskID
}

func (t *ImageClassificationTask) Type() string {
	return "image_classification"
}

func (t *ImageClassificationTask) QueueName() string {
	return "classification"
}

func (t *ImageClassificationTask) Priority() int {
	return 200 // Lower priority than comparison
}

func (t *ImageClassificationTask) MaxRetries() int {
	return 5 // Higher retries for API failures
}

func (t *ImageClassificationTask) Marshal() ([]byte, error) {
	return json.Marshal(t)
}

func (t *ImageClassificationTask) Unmarshal(data []byte) error {
	return json.Unmarshal(data, t)
}

func (t *ImageClassificationTask) Execute(ctx context.Context) error {
	if t.db == nil {
		return fmt.Errorf("database not injected")
	}

	// Use existing classification logic via ImageClassifier
	classifier := &existing_tasks.ImageClassifier{
		Conf: t.conf,
		DB:   t.db,
	}

	payload := existing_tasks.ImageClassifyPayload{
		ImageFileId: t.ImageFileID,
		ScanPassId:  t.ScanPassID,
		FilePath:    t.FilePath,
		FileName:    t.FileName,
	}

	return classifier.ImageClassificationHandler(payload)
}

// SetDependencies injects the required dependencies
func (t *ImageClassificationTask) SetDependencies(db *gorm.DB, conf config.AppConfig) {
	t.db = db
	t.conf = conf
}

// Factory function for dependency injection
func ImageClassificationTaskFactory(db *gorm.DB, conf config.AppConfig) queue.TaskFactory {
	return func() queue.Task {
		task := &ImageClassificationTask{}
		task.SetDependencies(db, conf)
		return task
	}
}