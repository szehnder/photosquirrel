package compare

import (
	"fmt"
	"log"
	"strconv"

	"github.com/hibiken/asynq"
	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"gorm.io/gorm"
)

func Run(args ...interface{}) error {
	var injector *do.Injector
	var err error

	if len(args) > 0 {
		if inj, ok := args[len(args)-1].(*do.Injector); ok {
			injector = inj
			args = args[:len(args)-1]
		}
	}

	if injector == nil {
		injector, err = config.SetupDependencies(false)
		if err != nil {
			log.Fatalf("Failed to setup dependencies: %v", err)
		}
	}

	conf := do.MustInvoke[config.AppConfig](injector)

	scanPassId, err := getScanPassId(injector, conf, args...)
	if err != nil {
		return err
	}
	return enqueueTasks(injector, scanPassId)
}

func getScanPassId(injector *do.Injector, conf config.AppConfig, args ...interface{}) (uint, error) {
	if len(args) == 0 {
		fmt.Println("No scan_pass_id provided, so looking for most recent...")

		// Get database from injector
		db := do.MustInvoke[*gorm.DB](injector)

		var imageResult models.ImageFile
		query := db.Limit(1).Order("scan_pass_id desc").First(&imageResult)
		if query.Error != nil {
			return 0, query.Error
		}
		return uint(imageResult.ScanPassID), nil
	} else {
		strArgs := make([]string, len(args))
		for i, v := range args {
			strArgs[i] = fmt.Sprintf("%v", v)
		}
		mId, err := strconv.Atoi(strArgs[0])
		if err != nil {
			return 0, err
		}
		return uint(mId), nil
	}
}

func enqueueTasks(injector *do.Injector, scanPassId uint) error {
	conf := do.MustInvoke[config.AppConfig](injector)
	db, err := config.SetupDB(injector)
	if err != nil {
		return err
	}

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
