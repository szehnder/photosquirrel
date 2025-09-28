package interfaces

import "time"

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Database string `json:"database"`
	SSLMode  string `json:"ssl_mode"`
}

// ConnectionConfig holds database connection pool configuration
type ConnectionConfig struct {
	MaxIdleConns    int           `json:"max_idle_conns"`
	MaxOpenConns    int           `json:"max_open_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time"`
	QueryTimeout    time.Duration `json:"query_timeout"`
	HealthCheckInterval time.Duration `json:"health_check_interval"`

	// Performance settings
	PreparedStatements bool `json:"prepared_statements"`
	LogLevel          int  `json:"log_level"` // Using int instead of logger.LogLevel to avoid import
}

// AppConfig defines the main application configuration interface
type AppConfig interface {
	GetDatabaseConfig() DatabaseConfig
	GetConnectionConfig() ConnectionConfig
	GetRedisConfig() RedisConfig
	PSQLConnectionString() string
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	Database int    `json:"database"`
}