package tasks

import (
	"encoding/json"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"golang.org/x/net/context"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
)

// A list of task types.
const (
	TypeImageCompare = "image:compare"
)

type ImageComparePayload struct {
	ImageFileId uint
	ScanPassId  uint            // also passing this on the payload for convenience
	ImageHash   decimal.Decimal // also passing this on the payload for convenience
	HashKind    uint            // also passing this on the payload for convenience
}

//----------------------------------------------
// Write a function NewXXXTask to create a task.
// A task consists of a type and a payload.
//----------------------------------------------

func NewImageComparisonTask(targetID uint, scanPassID uint, hash decimal.Decimal, hashKind uint) (*asynq.Task, error) {
	payload, err := json.Marshal(ImageComparePayload{
		ImageFileId: targetID,
		ScanPassId:  scanPassID,
		ImageHash:   hash,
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
	Conf config.AppConfig
	DB   *gorm.DB
}

func (proc *ImageComparator) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p ImageComparePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	return proc.ImageComparisonHandler(p)
}

func (proc *ImageComparator) ImageComparisonHandler(p ImageComparePayload) error {
	//log.Printf("Finding Similar images to: src=%d", p.ImageFileId)
	var result []DistanceResult
	query := proc.DB.Raw("SELECT hash_distance.*,"+
		" Case When hash_distance.target <= hash_distance.comparison Then hash_distance.target Else hash_distance.comparison End as first,"+
		" Case When hash_distance.target <= hash_distance.comparison Then hash_distance.comparison Else hash_distance.target End as second"+
		" FROM hash_distance"+
		" WHERE target=? and abs_distance<=?",
		p.ImageFileId, proc.Conf.DistanceThreshold).Scan(&result)
	if query.Error != nil {
		return query.Error
	}
	if len(result) == 0 {
		//fmt.Println("No new (likely) duplicates found")
	} else {
		//fmt.Println("Potential Duplicates found")
		for _, r := range result {
			details, err := json.Marshal(r)
			if err != nil {
				return err
			}
			match := models.PotentialMatch{
				Target:       int64(r.First), // it will always insert the smaller id as target to remove duplicates
				Match:        int64(r.Second),
				MatchDetails: datatypes.JSON(details),
				Confidence:   proc.Confidence(r),
			}
			if proc.DB.Clauses(clause.OnConflict{DoNothing: true}).Save(&match).Error != nil {
				return err
			}
		}
	}
	return nil
}

func (proc *ImageComparator) Confidence(comp DistanceResult) uint {
	var score uint
	if comp.TargetSize == comp.ComparisonSize {
		score += 2
	}
	score += proc.ConfidenceFromDistance(comp.AbsDistance)
	if comp.TargetName == comp.ComparisonName {
		score++
	}
	frac := float64(score) / 8.0
	return uint(math.Round(100.0 * frac))
}

func (proc *ImageComparator) ConfidenceFromDistance(distance int64) uint {
	switch {
	case distance == 0:
		return 5
	case distance <= int64(proc.Conf.DistanceThreshold)/2:
		return 2
	default:
		return 1
	}
}

type DistanceResult struct {
	ScanPassId     int
	Target         int64
	Comparison     int64
	Distance       int64
	AbsDistance    int64
	First          int64 // this is the sorted first of the two
	Second         int64 // this is the sorted pair of the target and comparison
	TargetSize     int64
	ComparisonSize int64
	TargetName     string
	ComparisonName string
}
