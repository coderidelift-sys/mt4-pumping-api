package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config represents the application configuration
type Config struct {
	App         AppConfig
	MT4         MT4Config
	Redis       RedisConfig
	Security    SecurityConfig
	Logging     LoggingConfig
	Performance PerformanceConfig
}

// AppConfig contains application-level configuration
type AppConfig struct {
	Name        string
	Version     string
	Environment string
	Port        int
	Host        string
}

// MT4Config contains MT4 connection configuration
type MT4Config struct {
	Platform   string
	ServerName string
	Server     string
	Login      int
	Password   string
	Timeout    time.Duration
	RetryCount int
	RetryDelay time.Duration
}

// RedisConfig contains Redis connection configuration
type RedisConfig struct {
	Host            string
	Port            int
	Password        string
	DB              int
	PoolSize        int
	MinIdleConns    int
	MaxRetries      int
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	PoolTimeout     time.Duration
	IdleTimeout     time.Duration
	IdleCheckFreq   time.Duration
	MaxConnAge      time.Duration
	MinRetryBackoff time.Duration
	MaxRetryBackoff time.Duration
}

// SecurityConfig contains security-related configuration
type SecurityConfig struct {
	EnableTLS       bool
	TLSCertFile     string
	TLSKeyFile      string
	AllowedHosts    []string
	RateLimit       int
	RateLimitWindow time.Duration
}

// LoggingConfig contains logging configuration
type LoggingConfig struct {
	Level      string
	Format     string
	Output     string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

// PerformanceConfig contains performance tuning configuration
type PerformanceConfig struct {
	WorkerCount         int
	BatchSize           int
	QueueSize           int
	PriceUpdateThrottle time.Duration
	MemoryLimit         string
	GCPercent           int
}

// Default configuration values
const (
	DefaultAppName     = "mt4-pumping-api"
	DefaultAppVersion  = "1.0.0"
	DefaultEnvironment = "development"
	DefaultPort        = 8080
	DefaultHost        = "0.0.0.0"

	DefaultMT4Timeout    = 30 * time.Second
	DefaultMT4RetryCount = 3
	DefaultMT4RetryDelay = 5 * time.Second

	DefaultRedisPoolSize        = 10
	DefaultRedisMinIdleConns    = 5
	DefaultRedisMaxRetries      = 3
	DefaultRedisDialTimeout     = 5 * time.Second
	DefaultRedisReadTimeout     = 3 * time.Second
	DefaultRedisWriteTimeout    = 3 * time.Second
	DefaultRedisPoolTimeout     = 4 * time.Second
	DefaultRedisIdleTimeout     = 240 * time.Second
	DefaultRedisIdleCheckFreq   = 60 * time.Second
	DefaultRedisMaxConnAge      = 30 * time.Minute
	DefaultRedisMinRetryBackoff = 8 * time.Millisecond
	DefaultRedisMaxRetryBackoff = 512 * time.Millisecond

	DefaultSecurityRateLimit       = 1000
	DefaultSecurityRateLimitWindow = time.Minute

	DefaultLogLevel      = "info"
	DefaultLogFormat     = "json"
	DefaultLogOutput     = "both"
	DefaultLogMaxSize    = 100
	DefaultLogMaxBackups = 3
	DefaultLogMaxAge     = 28
	DefaultLogCompress   = true

	DefaultWorkerCount         = 4
	DefaultBatchSize           = 100
	DefaultQueueSize           = 10000
	DefaultPriceUpdateThrottle = 100 * time.Millisecond
	DefaultMemoryLimit         = "500MB"
	DefaultGCPercent           = 100
)

// LoadConfig loads and validates configuration from environment variables
func LoadConfig() *Config {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	cfg := &Config{
		App:         loadAppConfig(),
		MT4:         loadMT4Config(),
		Redis:       loadRedisConfig(),
		Security:    loadSecurityConfig(),
		Logging:     loadLoggingConfig(),
		Performance: loadPerformanceConfig(),
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	return cfg
}

// loadAppConfig loads application configuration
func loadAppConfig() AppConfig {
	return AppConfig{
		Name:        getEnvWithDefault("APP_NAME", DefaultAppName),
		Version:     getEnvWithDefault("APP_VERSION", DefaultAppVersion),
		Environment: getEnvWithDefault("APP_ENV", DefaultEnvironment),
		Port:        getEnvAsIntWithDefault("APP_PORT", DefaultPort),
		Host:        getEnvWithDefault("APP_HOST", DefaultHost),
	}
}

// loadMT4Config loads MT4 configuration
func loadMT4Config() MT4Config {
	return MT4Config{
		Platform:   getEnvWithDefault("PLATFORM", "MT4"),
		ServerName: getEnvWithDefault("SERVER_NAME", "live"),
		Server:     getEnvWithDefault("SERVER", ""),
		Login:      getEnvAsIntWithDefault("LOGIN", 0),
		Password:   getEnvWithDefault("PASSWORD", ""),
		Timeout:    getEnvAsDurationWithDefault("MT4_TIMEOUT", DefaultMT4Timeout),
		RetryCount: getEnvAsIntWithDefault("MT4_RETRY_COUNT", DefaultMT4RetryCount),
		RetryDelay: getEnvAsDurationWithDefault("MT4_RETRY_DELAY", DefaultMT4RetryDelay),
	}
}

// loadRedisConfig loads Redis configuration
func loadRedisConfig() RedisConfig {
	return RedisConfig{
		Host:            getEnvWithDefault("REDIS_HOST", "localhost"),
		Port:            getEnvAsIntWithDefault("REDIS_PORT", 6379),
		Password:        getEnvWithDefault("REDIS_PASSWORD", ""),
		DB:              getEnvAsIntWithDefault("REDIS_DB", 0),
		PoolSize:        getEnvAsIntWithDefault("REDIS_POOL_SIZE", DefaultRedisPoolSize),
		MinIdleConns:    getEnvAsIntWithDefault("REDIS_MIN_IDLE_CONNS", DefaultRedisMinIdleConns),
		MaxRetries:      getEnvAsIntWithDefault("REDIS_MAX_RETRIES", DefaultRedisMaxRetries),
		DialTimeout:     getEnvAsDurationWithDefault("REDIS_DIAL_TIMEOUT", DefaultRedisDialTimeout),
		ReadTimeout:     getEnvAsDurationWithDefault("REDIS_READ_TIMEOUT", DefaultRedisReadTimeout),
		WriteTimeout:    getEnvAsDurationWithDefault("REDIS_WRITE_TIMEOUT", DefaultRedisWriteTimeout),
		PoolTimeout:     getEnvAsDurationWithDefault("REDIS_POOL_TIMEOUT", DefaultRedisPoolTimeout),
		IdleTimeout:     getEnvAsDurationWithDefault("REDIS_IDLE_TIMEOUT", DefaultRedisIdleTimeout),
		IdleCheckFreq:   getEnvAsDurationWithDefault("REDIS_IDLE_CHECK_FREQ", DefaultRedisIdleCheckFreq),
		MaxConnAge:      getEnvAsDurationWithDefault("REDIS_MAX_CONN_AGE", DefaultRedisMaxConnAge),
		MinRetryBackoff: getEnvAsDurationWithDefault("REDIS_MIN_RETRY_BACKOFF", DefaultRedisMinRetryBackoff),
		MaxRetryBackoff: getEnvAsDurationWithDefault("REDIS_MAX_RETRY_BACKOFF", DefaultRedisMaxRetryBackoff),
	}
}

// loadSecurityConfig loads security configuration
func loadSecurityConfig() SecurityConfig {
	return SecurityConfig{
		EnableTLS:       getEnvAsBoolWithDefault("ENABLE_TLS", false),
		TLSCertFile:     getEnvWithDefault("TLS_CERT_FILE", ""),
		TLSKeyFile:      getEnvWithDefault("TLS_KEY_FILE", ""),
		AllowedHosts:    getEnvAsStringSliceWithDefault("ALLOWED_HOSTS", []string{"*"}),
		RateLimit:       getEnvAsIntWithDefault("RATE_LIMIT", DefaultSecurityRateLimit),
		RateLimitWindow: getEnvAsDurationWithDefault("RATE_LIMIT_WINDOW", DefaultSecurityRateLimitWindow),
	}
}

// loadLoggingConfig loads logging configuration
func loadLoggingConfig() LoggingConfig {
	return LoggingConfig{
		Level:      getEnvWithDefault("LOG_LEVEL", DefaultLogLevel),
		Format:     getEnvWithDefault("LOG_FORMAT", DefaultLogFormat),
		Output:     getEnvWithDefault("LOG_OUTPUT", DefaultLogOutput),
		MaxSize:    getEnvAsIntWithDefault("LOG_MAX_SIZE", DefaultLogMaxSize),
		MaxBackups: getEnvAsIntWithDefault("LOG_MAX_BACKUPS", DefaultLogMaxBackups),
		MaxAge:     getEnvAsIntWithDefault("LOG_MAX_AGE", DefaultLogMaxAge),
		Compress:   getEnvAsBoolWithDefault("LOG_COMPRESS", DefaultLogCompress),
	}
}

// loadPerformanceConfig loads performance configuration
func loadPerformanceConfig() PerformanceConfig {
	return PerformanceConfig{
		WorkerCount:         getEnvAsIntWithDefault("WORKER_COUNT", DefaultWorkerCount),
		BatchSize:           getEnvAsIntWithDefault("BATCH_SIZE", DefaultBatchSize),
		QueueSize:           getEnvAsIntWithDefault("QUEUE_SIZE", DefaultQueueSize),
		PriceUpdateThrottle: getEnvAsDurationWithDefault("PRICE_UPDATE_THROTTLE", DefaultPriceUpdateThrottle),
		MemoryLimit:         getEnvWithDefault("GOMEMLIMIT", DefaultMemoryLimit),
		GCPercent:           getEnvAsIntWithDefault("GOGC", DefaultGCPercent),
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.MT4.Server == "" {
		return fmt.Errorf("MT4 server is required")
	}
	if c.MT4.Login == 0 {
		return fmt.Errorf("MT4 login is required")
	}
	if c.MT4.Password == "" {
		return fmt.Errorf("MT4 password is required")
	}
	if c.Redis.Host == "" {
		return fmt.Errorf("Redis host is required")
	}
	if c.Redis.Port <= 0 || c.Redis.Port > 65535 {
		return fmt.Errorf("Invalid Redis port: %d", c.Redis.Port)
	}
	return nil
}

// Helper functions for environment variable loading
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsIntWithDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBoolWithDefault(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsDurationWithDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvAsStringSliceWithDefault(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
