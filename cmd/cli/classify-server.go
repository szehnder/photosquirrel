package cli

import (
	"github.com/hibiken/asynq"
	"github.com/spf13/cobra"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/tasks"
)

var classifyServerCmd = &cobra.Command{
	Use:   "classify-server",
	Short: "Start the image classification async worker server",
	Long:  `Start a dedicated worker server for processing image classification tasks with lower concurrency to avoid overwhelming the Ollama server.`,
	Run: func(cmd *cobra.Command, args []string) {
		conf, err := config.LoadConfig()
		if err != nil {
			CheckError(err)
		}

		// Create server with lower concurrency for classification
		srv := asynq.NewServer(
			asynq.RedisClientOpt{
				Addr:     conf.RedisAddr(),
				Password: conf.Redis.Password,
			},
			asynq.Config{
				// Lower concurrency for classification to avoid overwhelming Ollama
				Concurrency: 3,
				// Dedicated queue for classification tasks
				Queues: map[string]int{
					"classification": 3, // All workers dedicated to classification
				},
			},
		)

		// Set up dependencies
		injector, err := config.SetupDependencies(false)
		if err != nil {
			panic(err)
		}
		db, err := config.SetupDB(injector)
		if err != nil {
			CheckError(err)
		}

		// Register only the classification handler
		mux := asynq.NewServeMux()
		classificationWorker := tasks.ImageClassifier{
			Conf: conf,
			DB:   db,
		}
		mux.Handle(tasks.TypeImageClassify, &classificationWorker)

		CheckError(srv.Run(mux))
	},
}

func init() {
	rootCmd.AddCommand(classifyServerCmd)
}
