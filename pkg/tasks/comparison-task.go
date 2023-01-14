package tasks

import (
	"encoding/json"
	"fmt"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"log"
)

// A list of task types.
const (
	TypeImageCompare = "image:compare"
)

type ImageComparePayload struct {
	ImageFileId uint
}

//----------------------------------------------
// Write a function NewXXXTask to create a task.
// A task consists of a type and a payload.
//----------------------------------------------

func NewImageComparisonTask(targetID uint) (*asynq.Task, error) {
	payload, err := json.Marshal(ImageComparePayload{ImageFileId: targetID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeImageCompare, payload), nil
}

//---------------------------------------------------------------
// Write a function HandleXXXTask to handle the input task.
// Note that it satisfies the asynq.HandlerFunc interface.
//
// Handler doesn't need to be a function. You can define a type
// that satisfies asynq.Handler interface. See examples below.
//---------------------------------------------------------------

// ImageProcessor implements asynq.Handler interface.
type ImageComparator struct {
	// ... fields for struct
}

func (processor *ImageComparator) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p ImageComparePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Printf("Finding Similar images to: src=%d", p.ImageFileId)
	// Image resizing code ...
	return nil
}
