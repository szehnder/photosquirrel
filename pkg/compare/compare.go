package compare

import (
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"log"
	"strconv"
)

func Run(args ...string) error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}

	scanPassId, err := getScanPassId(conf, args...)
	if err != nil {
		return err
	}
	return enqueueTasks(scanPassId)
}

func getScanPassId(conf config.AppConfig, args ...string) (uint, error) {
	db, err := config.SetupDB(conf)
	if err != nil {
		return 0, err
	}
	if len(args) != 1 {
		fmt.Println("No scan_pass_id provided, so looking for most recent...")
		var imageResult models.ImageFile
		query := db.Limit(1).Order("scan_pass_id desc").First(&imageResult)
		if query.Error != nil {
			return 0, query.Error
		}
		return uint(imageResult.ScanPassID), nil
	} else {
		mId, err := strconv.Atoi(args[0])
		if err != nil {
			return 0, err
		}
		return uint(mId), nil
	}
}

func enqueueTasks(scanPassId uint) error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	db, err := config.SetupDB(conf)

	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     conf.RedisAddr(),
		Password: conf.Redis.Password,
	})
	defer client.Close()

	if err != nil {
		return err
	}

	var imageResults []models.ImageFile
	query := db.Model(&models.ImageFile{}).Where("scan_pass_id=?", scanPassId).Find(&imageResults)
	if query.Error != nil {
		return query.Error
	}
	for _, imageResult := range imageResults {
		task, err := tasks.NewImageComparisonTask(imageResult.ID,
			imageResult.ScanPassID, imageResult.ImageHash, uint(imageResult.HashKind))
		if err != nil {
			return err
		}
		info, err := client.Enqueue(task)
		if err != nil {
			return err
		}
		log.Printf("enqueued task: id=%s queue=%s", info.ID, info.Queue)
	}

	return nil
}
