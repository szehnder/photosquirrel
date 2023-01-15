package tasks

import (
	"ImageHoarder/pkg/config"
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
	ScanPassId  uint  // also passing this on the payload for convenience
	Hash        int64 // also passing this on the payload for convenience
	HashKind    uint  // also passing this on the payload for convenience
}

//----------------------------------------------
// Write a function NewXXXTask to create a task.
// A task consists of a type and a payload.
//----------------------------------------------

func NewImageComparisonTask(targetID uint, scanPassID uint, hash int64, hashKind uint) (*asynq.Task, error) {
	payload, err := json.Marshal(ImageComparePayload{
		ImageFileId: targetID,
		ScanPassId:  scanPassID,
		Hash:        hash,
		HashKind:    hashKind,
	})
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
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	db, err := config.SetupDB(conf)
	if err != nil {
		return err
	}
	var result []DistanceResult
	query := db.Debug().Raw("SELECT * FROM hash_distance WHERE target=? and abs_distance<?",
		p.ImageFileId, conf.DistanceThreshold).Scan(&result)
	if query.Error != nil {
		return query.Error
	}
	if len(result) == 0 {
		fmt.Println("No new (likely) duplicates found")
	} else {
		fmt.Println("Potential Duplicates found")
		fmt.Println(result)
	}
	return nil
}

type DistanceResult struct {
	ScanPassId  int
	Target      int
	Comparison  int
	Distance    int
	AbsDistance int
}
