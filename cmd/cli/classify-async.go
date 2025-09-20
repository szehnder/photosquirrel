package cli

import (
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/samber/do"
	"github.com/spf13/cobra"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"gorm.io/gorm"
)

var classifyAsyncCmd = &cobra.Command{
	Use:   "classify-async [scan_pass_id]",
	Short: "Enqueue image classification tasks for async processing",
	Long:  `Enqueue classification tasks for all images in a scan pass to be processed asynchronously via Redis. If no scan pass ID is provided, the most recent scan pass will be used.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// Setup dependencies
		injector, err := config.SetupDependencies(false)
		if err != nil {
			panic(err)
		}

		// Get scan pass ID
		var scanID uint
		if len(args) > 0 {
			scanPassID := args[0]
			fmt.Printf("Enqueuing classification tasks for scan pass: %s\n", scanPassID)

			// Parse scan pass ID
			if _, err := fmt.Sscanf(scanPassID, "%d", &scanID); err != nil {
				fmt.Printf("Invalid scan pass ID: %s\n", scanPassID)
				return
			}
		} else {
			// Get the most recent scan pass
			scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector)
			mostRecentScanPass, err := scanPassDAO.FindMostRecent()
			if err != nil {
				fmt.Printf("Failed to find most recent scan pass: %v\n", err)
				return
			}
			scanID = mostRecentScanPass.ID
			fmt.Printf("Enqueuing classification tasks for most recent scan pass: %d\n", scanID)
		}

		// Get configuration and database
		conf := do.MustInvoke[config.AppConfig](injector)
		db := do.MustInvoke[*gorm.DB](injector)

		// Create Redis client
		client := asynq.NewClient(asynq.RedisClientOpt{
			Addr:     conf.RedisAddr(),
			Password: conf.Redis.Password,
		})
		defer client.Close()

		// Get all images for the scan pass
		var images []models.ImageFile
		if err := db.Where("scan_pass_id = ?", scanID).Find(&images).Error; err != nil {
			fmt.Printf("Failed to fetch images: %v\n", err)
			return
		}

		fmt.Printf("Found %d images to classify\n", len(images))

		// Enqueue classification tasks
		enqueuedCount := 0
		for _, image := range images {
			task, err := tasks.NewImageClassificationTask(
				image.ID,
				image.ScanPassID,
				image.FilePath,
				image.FileName,
			)
			if err != nil {
				fmt.Printf("Failed to create classification task for image %s: %v\n", image.FileName, err)
				continue
			}

			info, err := client.Enqueue(task)
			if err != nil {
				fmt.Printf("Failed to enqueue classification task for image %s: %v\n", image.FileName, err)
				continue
			}

			enqueuedCount++
			log.Printf("Enqueued classification task: id=%s queue=%s for image %s", info.ID, info.Queue, image.FileName)
		}

		fmt.Printf("Successfully enqueued %d classification tasks\n", enqueuedCount)
		fmt.Println("Start the classification worker with: go run cmd/main.go classify-server")
	},
}

func init() {
	rootCmd.AddCommand(classifyAsyncCmd)
}
