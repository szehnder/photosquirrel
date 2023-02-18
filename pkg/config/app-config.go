package config

import (
	_ "embed"
	"fmt"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

type AppConfig struct {
	TargetPath        string
	DistanceThreshold int
	PSQL              struct {
		Host     string
		User     string
		Port     string
		Password string
		Database string
		Options  string
	}
	Redis struct {
		Password string
		Host     string
		Port     string
	}
	Goose struct {
		DBString string
	}
}

func (c AppConfig) RedisAddr() string {
	return fmt.Sprintf("%v:%v", c.Redis.Host, c.Redis.Port)
}

//const NumberOfWorkers = 4
//const PER_PAGE = 100
//const RedisAddress = "127.0.0.1:6379"

//go:embed sql/create_hash_distance_view.sql
var HashDistanceViewQuery string

//go:embed sql/create_potential_match_details_view.sql
var PotentialMatchDetailsViewQuery string

func LoadConfig() (AppConfig, error) {
	viper.SetEnvPrefix("SZ")
	viper.SetConfigName("app") // name of config file (without extension)
	viper.SetConfigType("yaml")
	viper.AddConfigPath("conf") // call multiple times to add many search paths
	viper.AddConfigPath(".")    // optionally look for config in the working directory
	viper.SetDefault("PSQL.Port", "5432")
	viper.SetDefault("PSQL.Options", "sslmode=disable")
	viper.SetDefault("PSQL.Database", "imagehoarder")
	//viper.SetDefault("REDIS_HOST", RedisAddress)
	err := viper.ReadInConfig() // Find and read the config file
	if err != nil {             // Handle errors reading the config file
		if err = viper.WriteConfigAs("conf/app.yaml"); err != nil {
			return AppConfig{}, err
		}
	}
	viper.RegisterAlias("PSQL.Password", "PSQL_PASSWORD")
	viper.RegisterAlias("PSQL.User", "PSQL_USER")
	viper.RegisterAlias("PSQL.Database", "PSQL_DATABASE")
	viper.RegisterAlias("PSQL.Host", "PSQL_HOST")
	viper.RegisterAlias("Redis.Password", "REDIS_PASSWORD")
	viper.RegisterAlias("Redis.Host", "REDIS_HOST")
	viper.RegisterAlias("Redis.Port", "REDIS_PORT")
	viper.RegisterAlias("TargetPath", "TARGET_PATH")
	viper.RegisterAlias("DistanceThreshold", "DISTANCE_THRESHOLD")
	viper.RegisterAlias("Goose.DBString", "GOOSE_DBSTRING")
	viper.AutomaticEnv()
	//viper.Debug()
	var config AppConfig
	if err = viper.Unmarshal(&config); err != nil {
		return AppConfig{}, nil
	}
	config.PSQL.Password = viper.GetString("psql_password")
	config.PSQL.User = viper.GetString("psql_user")
	config.DistanceThreshold = viper.GetInt("distance_threshold")
	return config, nil
}

func (c AppConfig) PSQLConnectionString() string {
	return fmt.Sprintf("host=%v port=%v user=%v dbname=%v password=%v %v", c.PSQL.Host, c.PSQL.Port, c.PSQL.User, c.PSQL.Database, c.PSQL.Password, c.PSQL.Options)
}

func SetupDB(c AppConfig) (*gorm.DB, error) {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // Slow SQL threshold
			LogLevel:                  logger.Warn, // Log level
			IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
			Colorful:                  true,        // Disable color
		},
	)

	db, err := gorm.Open(postgres.Open(c.PSQLConnectionString()), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, err
	}

	//if err = db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";").Error; err != nil {
	//	return nil, err
	//}

	// Migrate the schema - note you can add Debug() in here before automigration to see more
	//if err = db.AutoMigrate(
	//	&models.ScanPass{},
	//	&models.ImageFile{},
	//	&models.PotentialMatch{}); err != nil {
	//	return nil, err
	//}

	//if err = db.Exec(HashDistanceViewQuery).Error; err != nil {
	//	return nil, err
	//}
	//if err = db.Exec(PotentialMatchDetailsViewQuery).Error; err != nil {
	//	return nil, err
	//}

	return db, nil
}
