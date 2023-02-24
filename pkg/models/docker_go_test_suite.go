package models

import (
	"fmt"
	. "github.com/onsi/ginkgo/v2"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"github.com/szehnder/imagehoarder/pkg/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	Db            *gorm.DB
	cleanupDocker func()
)

var _ = BeforeSuite(func() {
	// setup *gorm.Db with docker
	Db, cleanupDocker = setupGormWithDocker()
})
var _ = AfterSuite(func() {
	// cleanup resource
	cleanupDocker()
})

func chk(err error) {
	if err != nil {
		panic(err)
	}
}

func setupGormWithDocker() (*gorm.DB, func()) {
	conf, err := config.LoadConfig()
	chk(err)
	fmt.Println("Db:", Db)

	pool, err := dockertest.NewPool("")
	chk(err)

	runDockerOpt := &dockertest.RunOptions{
		Repository: "postgres", // image
		Tag:        "14",       // version
		Env:        []string{"POSTGRES_PASSWORD=" + conf.PSQL.Password, "POSTGRES_DB=" + conf.PSQL.Database},
	}

	fnConfig := func(config *docker.HostConfig) {
		config.AutoRemove = true                     // set AutoRemove to true so that stopped container goes away by itself
		config.RestartPolicy = docker.NeverRestart() // don't restart container
	}

	resource, err := pool.RunWithOptions(runDockerOpt, fnConfig)
	chk(err)
	// call clean up function to release resource
	fnCleanup := func() {
		err := resource.Close()
		chk(err)
	}

	conStr := fmt.Sprintf("host=localhost port=%s user=postgres dbname=%s password=%s sslmode=disable",
		resource.GetPort("5432/tcp"), // get port of localhost
		conf.PSQL.Database,
		conf.PSQL.Password,
	)

	var gdb *gorm.DB
	// retry until db server is ready
	err = pool.Retry(func() error {
		gdb, err = gorm.Open(postgres.Open(conStr), &gorm.Config{})
		if err != nil {
			return err
		}
		db, err := gdb.DB()
		if err != nil {
			return err
		}
		return db.Ping()
	})
	chk(err)

	// container is ready, return *gorm.Db for testing
	return gdb, fnCleanup
}
