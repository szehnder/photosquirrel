package config

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type AppConfig struct {
	TargetPath        string
	DistanceThreshold int
	SizeThreshold     int
	ConcurrentWorkers int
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
//
////go:embed sql/create_hash_distance_view.sql
//var HashDistanceViewQuery string
//
////go:embed sql/create_potential_match_details_view.sql
//var PotentialMatchDetailsViewQuery string

func LoadConfig() (AppConfig, error) {
	config := AppConfig{
		PSQL: struct {
			Host     string
			User     string
			Port     string
			Password string
			Database string
			Options  string
		}{
			Host:     getEnvOrDefault("PSQL_HOST", ""),
			Port:     getEnvOrDefault("PSQL_PORT", "5432"),
			User:     getEnvOrDefault("PSQL_USER", ""),
			Password: getEnvOrDefault("PSQL_PASSWORD", ""),
			Database: getEnvOrDefault("PSQL_DATABASE", "imagehoarder"),
			Options:  getEnvOrDefault("PSQL_OPTIONS", "sslmode=disable"),
		},
		Redis: struct {
			Password string
			Host     string
			Port     string
		}{
			Host:     getEnvOrDefault("REDIS_HOST", "localhost"),
			Port:     getEnvOrDefault("REDIS_PORT", "6379"),
			Password: getEnvOrDefault("REDIS_PASSWORD", ""),
		},
		ConcurrentWorkers: getEnvOrDefaultInt("CONCURRENT_WORKERS", 4),
		DistanceThreshold: getEnvOrDefaultInt("DISTANCE_THRESHOLD", 5),
		SizeThreshold:     getEnvOrDefaultInt("SIZE_THRESHOLD", 100000),
	}

	// Set Goose DB string
	config.Goose.DBString = config.PSQLConnectionString()

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvOrDefaultInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func (c AppConfig) PSQLConnectionString() string {
	return fmt.Sprintf("host=%v port=%v user=%v dbname=%v password=%v %v", c.PSQL.Host, c.PSQL.Port, c.PSQL.User, c.PSQL.Database, c.PSQL.Password, c.PSQL.Options)
}

func SetupDB(c AppConfig) (*gorm.DB, error) {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second,  // Slow SQL threshold
			LogLevel:                  logger.Error, // Log level
			IgnoreRecordNotFoundError: true,         // Ignore ErrRecordNotFound error for logger
			Colorful:                  true,         // Disable color
		},
	)

	db, err := gorm.Open(postgres.Open(c.PSQLConnectionString()), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		return nil, err
	}
	pdb, err := db.DB()
	if err != nil {
		return nil, err
	}
	pdb.SetMaxIdleConns(100)
	return db, nil
}
