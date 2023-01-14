package compare

import (
	"ImageHoarder/pkg/config"
	"ImageHoarder/pkg/tasks"
	"github.com/hibiken/asynq"
)

func StartServer() error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: conf.Redis.Host, Password: conf.Redis.Password},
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
	mux.Handle(tasks.TypeImageCompare, &tasks.ImageComparator{})
	// ...register other handlers...

	return srv.Run(mux)
}
