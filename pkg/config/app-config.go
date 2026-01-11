package config

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/core"
	"github.com/szehnder/imagehoarder/pkg/database"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/services"
	mongodao "github.com/szehnder/imagehoarder/pkg/dao/mongo"
	sqlitedao "github.com/szehnder/imagehoarder/pkg/dao/sqlite"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetDefaultInjector sets the default injector for the application
func SetDefaultInjector(injector *do.Injector) {
	do.DefaultInjector = injector
}

type QueueConfig struct {
	Enabled           bool          `json:"enabled"`
	StorePath         string        `json:"store_path"`
	DefaultWorkers    int           `json:"default_workers"`
	MonitoringEnabled bool          `json:"monitoring_enabled"`
	MonitoringPort    int           `json:"monitoring_port"`
	RetryBackoffMs    int           `json:"retry_backoff_ms"`
	MaxRetryDelay     time.Duration `json:"max_retry_delay"`
	CleanupInterval   time.Duration `json:"cleanup_interval"`
	TaskRetention     time.Duration `json:"task_retention"`

	// Queue-specific worker counts
	ComparisonWorkers      int `json:"comparison_workers"`
	ClassificationWorkers  int `json:"classification_workers"`
	ImageProcessingWorkers int `json:"image_processing_workers"`
	HashProcessingWorkers  int `json:"hash_processing_workers"`
	ExifProcessingWorkers  int `json:"exif_processing_workers"`
}

type AppConfig struct {
	TargetPath        string
	DistanceThreshold int
	SizeThreshold     int
	ConcurrentWorkers int
	DatabaseType      string // "postgres", "mongodb", "sqlite"
	PSQL              struct {
		Host     string
		User     string
		Port     string
		Password string
		Database string
		Options  string
	}
	MongoDB struct {
		URI      string
		Database string
	}
	SQLite struct {
		DatabasePath   string
		WALMode        bool
		CacheSize      int
		BusyTimeout    int
		ForeignKeys    bool
		JournalMode    string
	}
	Redis struct {
		Password string
		Host     string
		Port     string
	}
	Goose struct {
		DBString string
	}
	HashAlgorithm    string
	Queue            QueueConfig
	Clustering       ClusteringConfig
	Baseline         BaselineConfig
	StorageMonitoring StorageMonitorConfig
}

type BaselineConfig struct {
	FolderPath         string  `json:"folder_path"`
	AutoCompare        bool    `json:"auto_compare"`
	DuplicateThreshold float64 `json:"duplicate_threshold"`
}

type StorageMonitorConfig struct {
	Enabled      bool          `json:"enabled"`
	PollInterval time.Duration `json:"poll_interval"`
	AutoNotify   bool          `json:"auto_notify"`
}

type ClusteringConfig struct {
	Enabled             bool    `json:"enabled"`
	SimilarityThreshold float64 `json:"similarity_threshold"`
	HashPrefixBits      int     `json:"hash_prefix_bits"`
	NumHashFunctions    int     `json:"num_hash_functions"`
	MinClusterSize      int     `json:"min_cluster_size"`
	MaxClusterSize      int     `json:"max_cluster_size"`
	BatchSize           int     `json:"batch_size"`
	BackgroundEnabled   bool    `json:"background_enabled"`
	NotificationThreshold float64 `json:"notification_threshold"`
	ProcessingMode      string  `json:"processing_mode"` // "fast", "balanced", "thorough"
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
		MongoDB: struct {
			URI      string
			Database string
		}{
			URI:      getEnvOrDefault("MONGODB_URI", "mongodb://localhost:27017"),
			Database: getEnvOrDefault("MONGODB_DATABASE", "imagehoarder"),
		},
		SQLite: struct {
			DatabasePath   string
			WALMode        bool
			CacheSize      int
			BusyTimeout    int
			ForeignKeys    bool
			JournalMode    string
		}{
			DatabasePath: getEnvOrDefault("SQLITE_DATABASE_PATH", "./data/imagehoarder.db"),
			WALMode:      getEnvOrDefaultBool("SQLITE_WAL_MODE", true),
			CacheSize:    getEnvOrDefaultInt("SQLITE_CACHE_SIZE", 10000),
			BusyTimeout:  getEnvOrDefaultInt("SQLITE_BUSY_TIMEOUT", 5000),
			ForeignKeys:  getEnvOrDefaultBool("SQLITE_FOREIGN_KEYS", true),
			JournalMode:  getEnvOrDefault("SQLITE_JOURNAL_MODE", "WAL"),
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
		ConcurrentWorkers: getEnvOrDefaultInt("CONCURRENT_WORKERS", 1),
		DistanceThreshold: getEnvOrDefaultInt("DISTANCE_THRESHOLD", 15),
		SizeThreshold:     getEnvOrDefaultInt("SIZE_THRESHOLD", 1),
		HashAlgorithm:     getEnvOrDefault("HASH_ALGORITHM", "average"),
		DatabaseType:      getEnvOrDefault("DATABASE_TYPE", "sqlite"), // Default to SQLite for embedded mode
		Queue: QueueConfig{
			Enabled:           getEnvOrDefaultBool("QUEUE_ENABLED", true),
			StorePath:         getEnvOrDefault("QUEUE_STORE_PATH", "./data/queues.db"),
			DefaultWorkers:    getEnvOrDefaultInt("QUEUE_DEFAULT_WORKERS", 4),
			MonitoringEnabled: getEnvOrDefaultBool("QUEUE_MONITORING_ENABLED", true),
			MonitoringPort:    getEnvOrDefaultInt("QUEUE_MONITORING_PORT", 8081),
			RetryBackoffMs:    getEnvOrDefaultInt("QUEUE_RETRY_BACKOFF_MS", 1000),
			MaxRetryDelay:     time.Duration(getEnvOrDefaultInt("QUEUE_MAX_RETRY_DELAY_SEC", 600)) * time.Second,
			CleanupInterval:   time.Duration(getEnvOrDefaultInt("QUEUE_CLEANUP_INTERVAL_HOURS", 1)) * time.Hour,
			TaskRetention:     time.Duration(getEnvOrDefaultInt("QUEUE_TASK_RETENTION_HOURS", 168)) * time.Hour, // 7 days

			// Queue-specific worker counts
			ComparisonWorkers:      getEnvOrDefaultInt("QUEUE_COMPARISON_WORKERS", 4),
			ClassificationWorkers:  getEnvOrDefaultInt("QUEUE_CLASSIFICATION_WORKERS", 2),
			ImageProcessingWorkers: getEnvOrDefaultInt("QUEUE_IMAGE_PROCESSING_WORKERS", 6),
			HashProcessingWorkers:  getEnvOrDefaultInt("QUEUE_HASH_PROCESSING_WORKERS", 4),
			ExifProcessingWorkers:  getEnvOrDefaultInt("QUEUE_EXIF_PROCESSING_WORKERS", 2),
		},
		Clustering: ClusteringConfig{
			Enabled:               getEnvOrDefaultBool("CLUSTERING_ENABLED", true), // Enabled by default for better UX
			SimilarityThreshold:   getEnvOrDefaultFloat("CLUSTERING_SIMILARITY_THRESHOLD", 0.85),
			HashPrefixBits:        getEnvOrDefaultInt("CLUSTERING_HASH_PREFIX_BITS", 16),
			NumHashFunctions:      getEnvOrDefaultInt("CLUSTERING_NUM_HASH_FUNCTIONS", 5),
			MinClusterSize:        getEnvOrDefaultInt("CLUSTERING_MIN_CLUSTER_SIZE", 2),
			MaxClusterSize:        getEnvOrDefaultInt("CLUSTERING_MAX_CLUSTER_SIZE", 50),
			BatchSize:             getEnvOrDefaultInt("CLUSTERING_BATCH_SIZE", 100),
			BackgroundEnabled:     getEnvOrDefaultBool("CLUSTERING_BACKGROUND_ENABLED", true),
			NotificationThreshold: getEnvOrDefaultFloat("CLUSTERING_NOTIFICATION_THRESHOLD", 0.9),
			ProcessingMode:        getEnvOrDefault("CLUSTERING_PROCESSING_MODE", "balanced"), // "fast", "balanced", "thorough"
		},
		Baseline: BaselineConfig{
			FolderPath:         getEnvOrDefault("BASELINE_FOLDER_PATH", ""),
			AutoCompare:        getEnvOrDefaultBool("BASELINE_AUTO_COMPARE", true),
			DuplicateThreshold: getEnvOrDefaultFloat("BASELINE_DUPLICATE_THRESHOLD", 85.0),
		},
		StorageMonitoring: StorageMonitorConfig{
			Enabled:      getEnvOrDefaultBool("STORAGE_MONITORING_ENABLED", true),
			PollInterval: time.Duration(getEnvOrDefaultInt("STORAGE_POLL_INTERVAL_SECONDS", 5)) * time.Second,
			AutoNotify:   getEnvOrDefaultBool("STORAGE_AUTO_NOTIFY", true),
		},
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

func getEnvOrDefaultBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvOrDefaultFloat(key string, defaultValue float64) float64 {
	if value, exists := os.LookupEnv(key); exists {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func (c AppConfig) PSQLConnectionString() string {
	return fmt.Sprintf("host=%v port=%v user=%v dbname=%v password=%v %v", c.PSQL.Host, c.PSQL.Port, c.PSQL.User, c.PSQL.Database, c.PSQL.Password, c.PSQL.Options)
}

// GetDatabaseConfig implements interfaces.AppConfig
func (c AppConfig) GetDatabaseConfig() interfaces.DatabaseConfig {
	port, _ := strconv.Atoi(c.PSQL.Port)
	return interfaces.DatabaseConfig{
		Host:     c.PSQL.Host,
		Port:     port,
		User:     c.PSQL.User,
		Password: c.PSQL.Password,
		Database: c.PSQL.Database,
		SSLMode:  c.PSQL.Options,
	}
}

// GetConnectionConfig implements interfaces.AppConfig
func (c AppConfig) GetConnectionConfig() interfaces.ConnectionConfig {
	return interfaces.ConnectionConfig{
		MaxIdleConns:        10,
		MaxOpenConns:        100,
		ConnMaxLifetime:     time.Hour,
		ConnMaxIdleTime:     10 * time.Minute,
		QueryTimeout:        30 * time.Second,
		HealthCheckInterval: 30 * time.Second,
		PreparedStatements:  true,
		LogLevel:            3, // logger.Warn
	}
}

// GetRedisConfig implements interfaces.AppConfig
func (c AppConfig) GetRedisConfig() interfaces.RedisConfig {
	port, _ := strconv.Atoi(c.Redis.Port)
	return interfaces.RedisConfig{
		Host:     c.Redis.Host,
		Port:     port,
		Password: c.Redis.Password,
		Database: 0, // Default Redis database
	}
}

func SetupDB(injector *do.Injector) (*gorm.DB, error) {
	c := do.MustInvoke[AppConfig](injector)

	// Use the enhanced connection manager
	connConfig := database.DefaultConnectionConfig()
	// Optimize based on application type (heavy read workload for image processing)
	connConfig.MaxOpenConns = 50
	connConfig.MaxIdleConns = 10
	connConfig.LogLevel = 3 // logger.Warn

	connManager, err := database.NewConnectionManager(c, connConfig)
	if err != nil {
		return nil, err
	}

	// Store the connection manager in the injector for later use
	do.ProvideValue(injector, connManager)

	return connManager.GetDB(), nil
}

// SetupEnhancedDB provides additional database functionality
func SetupEnhancedDB(injector *do.Injector) (*database.ConnectionManager, error) {
	c := do.MustInvoke[AppConfig](injector)

	connConfig := database.DefaultConnectionConfig()
	// Optimize for image processing workload
	connConfig.MaxOpenConns = 100
	connConfig.MaxIdleConns = 20
	connConfig.ConnMaxLifetime = 2 * time.Hour
	connConfig.LogLevel = 4 // logger.Info

	return database.NewConnectionManager(c, connConfig)
}

func SetupMongoDB(injector *do.Injector) (*mongo.Database, error) {
	c := do.MustInvoke[AppConfig](injector)
	clientOptions := options.Client().ApplyURI(c.MongoDB.URI)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping the MongoDB server to verify the connection
	err = client.Ping(context.Background(), nil)
	if err != nil {
		return nil, err
	}

	return client.Database(c.MongoDB.Database), nil
}

func SetupSQLiteDB(injector *do.Injector) (*gorm.DB, error) {
	c := do.MustInvoke[AppConfig](injector)

	// Directly call the SQLite setup to avoid circular import
	dbDir := filepath.Dir(c.SQLite.DatabasePath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Configure SQLite connection string with pragmas
	dsn := c.SQLite.DatabasePath + "?"
	dsn += fmt.Sprintf("_journal_mode=%s", c.SQLite.JournalMode)
	dsn += fmt.Sprintf("&_cache_size=%d", c.SQLite.CacheSize)
	dsn += fmt.Sprintf("&_busy_timeout=%d", c.SQLite.BusyTimeout)

	if c.SQLite.ForeignKeys {
		dsn += "&_foreign_keys=on"
	}

	dsn += "&_synchronous=NORMAL"
	dsn += "&_temp_store=MEMORY"

	// Configure GORM with SQLite
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	db, err := gorm.Open(sqlite.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SQLite database: %w", err)
	}

	// Configure SQLite pragmas
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	pragmas := []string{
		"PRAGMA temp_store = MEMORY",
		"PRAGMA mmap_size = 268435456", // 256MB
	}

	for _, pragma := range pragmas {
		if _, err := sqlDB.Exec(pragma); err != nil {
			return nil, fmt.Errorf("failed to execute pragma %s: %w", pragma, err)
		}
	}

	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	// Initialize SQLite schema (creates tables and applies migrations)
	if err := sqlitedao.InitializeSQLiteSchema(db); err != nil {
		return nil, fmt.Errorf("failed to initialize SQLite schema: %w", err)
	}

	// Initialize migration system and run migrations
	dataPath := filepath.Dir(c.SQLite.DatabasePath)
	migrationManager, err := database.NewMigrationManager(db, dataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create migration manager: %w", err)
	}

	// Initialize migration tracking system
	if err := migrationManager.InitializeMigrationSystem(); err != nil {
		return nil, fmt.Errorf("failed to initialize migration system: %w", err)
	}

	// Run all pending migrations with backup
	if err := migrationManager.RunAllPendingMigrations(true); err != nil {
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	}

	// Clean up old backups (keep 30 days)
	if err := migrationManager.CleanupOldBackups(30); err != nil {
		// Log but don't fail on cleanup errors
		fmt.Printf("Warning: failed to cleanup old backups: %v\n", err)
	}

	return db, nil
}

func SetupDependencies(useMongoDB bool) (*do.Injector, error) {
	injector := do.DefaultInjector
	// Provide configuration
	config, err := LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	do.ProvideValue(injector, &config)
	do.ProvideValue(injector, config)

	// Provide database connections based on configured database type
	switch config.DatabaseType {
	case "mongodb":
		do.Provide(injector, SetupMongoDB)
	case "sqlite":
		do.Provide(injector, SetupSQLiteDB)
	case "postgres":
		fallthrough
	default:
		// Default to PostgreSQL for backward compatibility
		do.Provide(injector, SetupDB)
	}

	// Override with useMongoDB parameter for backward compatibility
	if useMongoDB {
		do.Provide(injector, SetupMongoDB)
	}

	// Provide DAOs based on database type
	switch config.DatabaseType {
	case "mongodb":
		// MongoDB DAOs
		do.Provide(injector, mongodao.NewImageFileDAO)
		do.Provide(injector, mongodao.NewScanPassDAO)
		do.Provide(injector, mongodao.NewPotentialMatchDetailsDAO)
		do.Provide(injector, mongodao.NewPotentialMatchDAO)
		do.Provide(injector, mongodao.NewFolderScanHistoryDAO)
	case "sqlite":
		// SQLite DAOs
		do.Provide(injector, sqlitedao.NewImageFileDAO)
		do.Provide(injector, sqlitedao.NewScanPassDAO)
		do.Provide(injector, sqlitedao.NewPotentialMatchDetailsDAO)
		do.Provide(injector, sqlitedao.NewPotentialMatchDAO)
		do.Provide(injector, sqlitedao.NewFolderScanHistoryDAO)
		do.Provide(injector, sqlitedao.NewFlaggedImageDAO)

		// New baseline and import DAOs
		do.ProvideNamed(injector, "BaselineScanDAO", func(i *do.Injector) (interfaces.BaselineScanDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewBaselineScanDAO(db), nil
		})
		do.ProvideNamed(injector, "ImportSessionDAO", func(i *do.Injector) (interfaces.ImportSessionDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewImportSessionDAO(db), nil
		})
		do.ProvideNamed(injector, "ImportDecisionDAO", func(i *do.Injector) (interfaces.ImportDecisionDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewImportDecisionDAO(db), nil
		})

		// Export tracking DAOs
		do.ProvideNamed(injector, "ExportSessionDAO", func(i *do.Injector) (interfaces.ExportSessionDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewExportSessionDAO(db), nil
		})
		do.ProvideNamed(injector, "ExportHistoryDAO", func(i *do.Injector) (interfaces.ExportHistoryDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewExportHistoryDAO(db), nil
		})
	case "postgres":
		// PostgreSQL no longer supported, fall back to SQLite
		fallthrough
	default:
		// SQLite DAOs (default)
		do.Provide(injector, sqlitedao.NewImageFileDAO)
		do.Provide(injector, sqlitedao.NewScanPassDAO)
		do.Provide(injector, sqlitedao.NewPotentialMatchDetailsDAO)
		do.Provide(injector, sqlitedao.NewPotentialMatchDAO)
		do.Provide(injector, sqlitedao.NewFolderScanHistoryDAO)
		do.Provide(injector, sqlitedao.NewFlaggedImageDAO)

		// New baseline and import DAOs
		do.ProvideNamed(injector, "BaselineScanDAO", func(i *do.Injector) (interfaces.BaselineScanDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewBaselineScanDAO(db), nil
		})
		do.ProvideNamed(injector, "ImportSessionDAO", func(i *do.Injector) (interfaces.ImportSessionDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewImportSessionDAO(db), nil
		})
		do.ProvideNamed(injector, "ImportDecisionDAO", func(i *do.Injector) (interfaces.ImportDecisionDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewImportDecisionDAO(db), nil
		})

		// Export tracking DAOs
		do.ProvideNamed(injector, "ExportSessionDAO", func(i *do.Injector) (interfaces.ExportSessionDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewExportSessionDAO(db), nil
		})
		do.ProvideNamed(injector, "ExportHistoryDAO", func(i *do.Injector) (interfaces.ExportHistoryDAO, error) {
			db := do.MustInvoke[*gorm.DB](i)
			return sqlitedao.NewExportHistoryDAO(db), nil
		})
	}

	// Override with useMongoDB parameter for backward compatibility
	if useMongoDB {
		// MongoDB DAOs
		do.Provide(injector, mongodao.NewImageFileDAO)
		do.Provide(injector, mongodao.NewScanPassDAO)
		do.Provide(injector, mongodao.NewPotentialMatchDetailsDAO)
		do.Provide(injector, mongodao.NewPotentialMatchDAO)
		do.Provide(injector, mongodao.NewFolderScanHistoryDAO)
	}

	do.Provide(injector, core.NewScanPassService)
	do.Provide(injector, core.NewPotentialMatchService)
	do.Provide(injector, core.NewImageFileService)
	do.Provide(injector, core.NewSettingsService)
	do.Provide(injector, core.NewChangeDetector)
	do.Provide(injector, services.NewExportService)

	// // Ensure database connection is established
	// if useMongoDB {
	// 	do.MustInvoke[*mongo.Database](injector)
	// } else {
	// 	do.MustInvoke[*gorm.DB](injector)
	// }

	return injector, nil
}
