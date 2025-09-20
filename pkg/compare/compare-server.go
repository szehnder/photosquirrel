package compare

import (
	"github.com/hibiken/asynq"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/tasks"
)

func StartServer() error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     conf.RedisAddr(),
			Password: conf.Redis.Password},
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: 10,
			// Optionally specify multiple queues with different priority.
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
			// See the godoc for other configuration options
		},
	)

	// mux maps a type to a handler
	mux := asynq.NewServeMux()
	injector, err := config.SetupDependencies(false)
	if err != nil {
		return err
	}
	db, err := config.SetupDB(injector)
	if err != nil {
		return err
	}
	// Register image comparison handler only
	comparisonWorker := tasks.ImageComparator{
		Conf: conf,
		DB:   db,
	}
	mux.Handle(tasks.TypeImageCompare, &comparisonWorker)

	return srv.Run(mux)
}
