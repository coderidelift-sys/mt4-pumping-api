package logger

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level      string
	Format     string
	Output     string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

// InitializeLogger sets up logging with enhanced configuration
func InitializeLogger() {
	InitializeLoggerWithConfig(LoggerConfig{
		Level:      getEnvWithDefault("LOG_LEVEL", "info"),
		Format:     getEnvWithDefault("LOG_FORMAT", "json"),
		Output:     getEnvWithDefault("LOG_OUTPUT", "both"),
		MaxSize:    getEnvAsIntWithDefault("LOG_MAX_SIZE", 100),
		MaxBackups: getEnvAsIntWithDefault("LOG_MAX_BACKUPS", 3),
		MaxAge:     getEnvAsIntWithDefault("LOG_MAX_AGE", 28),
		Compress:   getEnvAsBoolWithDefault("LOG_COMPRESS", true),
	})
}

// InitializeLoggerWithConfig initializes logger with custom configuration
func InitializeLoggerWithConfig(cfg LoggerConfig) {
	// Create logs directory if not exists
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Error().Err(err).Msg("Failed to create logs directory")
		return
	}

	// Set log level
	setLogLevel(cfg.Level)

	// Configure output based on format and output settings
	configureOutput(cfg, logDir)

	// Set global logger configuration
	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.CallerSkipFrameCount = 3

	log.Info().
		Str("level", cfg.Level).
		Str("format", cfg.Format).
		Str("output", cfg.Output).
		Msg("Logger initialized successfully")
}

// configureOutput configures logger output based on settings
func configureOutput(cfg LoggerConfig, logDir string) {
	var writers []io.Writer

	// Console writer
	if cfg.Output == "console" || cfg.Output == "both" {
		consoleWriter := zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: "2006-01-02 15:04:05",
			FormatLevel: func(i interface{}) string {
				if ll, ok := i.(string); ok {
					switch ll {
					case "trace":
						return "🔍"
					case "debug":
						return "🐛"
					case "info":
						return "ℹ️"
					case "warn":
						return "⚠️"
					case "error":
						return "❌"
					case "fatal":
						return "💀"
					case "panic":
						return "🚨"
					default:
						return "📝"
					}
				}
				return "📝"
			},
			FormatMessage: func(i interface{}) string {
				if i == nil {
					return ""
				}
				return " " + strings.TrimSpace(i.(string))
			},
		}
		writers = append(writers, consoleWriter)
	}

	// File writer
	if cfg.Output == "file" || cfg.Output == "both" {
		fileWriter := createFileWriter(cfg, logDir)
		if fileWriter != nil {
			writers = append(writers, fileWriter)
		}
	}

	// Set multi-writer if multiple outputs
	if len(writers) > 1 {
		log.Logger = zerolog.New(zerolog.MultiLevelWriter(writers...)).
			With().
			Timestamp().
			Caller().
			Logger()
	} else if len(writers) == 1 {
		log.Logger = zerolog.New(writers[0]).
			With().
			Timestamp().
			Caller().
			Logger()
	} else {
		// Fallback to console
		log.Logger = zerolog.New(os.Stderr).
			With().
			Timestamp().
			Caller().
			Logger()
	}
}

// createFileWriter creates a file writer with rotation
func createFileWriter(cfg LoggerConfig, logDir string) io.Writer {
	// Generate log filename with YYYYMMDD format
	logFileName := time.Now().Format("20060102") + ".log"
	logFilePath := filepath.Join(logDir, logFileName)

	// Open log file in append mode
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Error().Err(err).Msg("Failed to open log file")
		return nil
	}

	// Create file writer based on format
	var fileWriter io.Writer
	if cfg.Format == "json" {
		fileWriter = logFile
	} else {
		fileWriter = zerolog.ConsoleWriter{
			Out:        logFile,
			NoColor:    true,
			TimeFormat: "2006-01-02 15:04:05",
		}
	}

	return fileWriter
}

// setLogLevel sets the log level based on configuration
func setLogLevel(level string) {
	logLevel := strings.ToLower(level)

	switch logLevel {
	case "trace":
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	case "fatal":
		zerolog.SetGlobalLevel(zerolog.FatalLevel)
	case "panic":
		zerolog.SetGlobalLevel(zerolog.PanicLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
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

// Log functions with enhanced formatting
func Trace(format string, args ...interface{}) {
	log.Trace().Msgf(format, args...)
}

func Debug(format string, args ...interface{}) {
	log.Debug().Msgf(format, args...)
}

func Info(format string, args ...interface{}) {
	log.Info().Msgf(format, args...)
}

func Warn(format string, args ...interface{}) {
	log.Warn().Msgf(format, args...)
}

func Error(format string, err error, args ...interface{}) {
	log.Error().Err(err).Msgf(format, args...)
}

func Fatal(format string, err error, args ...interface{}) {
	log.Fatal().Err(err).Msgf(format, args...)
}

func Panic(format string, err error, args ...interface{}) {
	log.Panic().Err(err).Msgf(format, args...)
}

// Structured logging functions
func TraceWithFields(fields map[string]interface{}, msg string) {
	event := log.Trace()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func DebugWithFields(fields map[string]interface{}, msg string) {
	event := log.Debug()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func InfoWithFields(fields map[string]interface{}, msg string) {
	event := log.Info()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func WarnWithFields(fields map[string]interface{}, msg string) {
	event := log.Warn()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func ErrorWithFields(fields map[string]interface{}, err error, msg string) {
	event := log.Error().Err(err)
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

// Performance logging functions
func LogPerformance(operation string, startTime time.Time, fields map[string]interface{}) {
	duration := time.Since(startTime)
	fields["duration_ms"] = duration.Milliseconds()
	fields["operation"] = operation

	InfoWithFields(fields, "Performance measurement")
}

// Health check logging
func LogHealthCheck(component string, status string, details map[string]interface{}) {
	details["component"] = component
	details["status"] = status
	details["timestamp"] = time.Now()

	InfoWithFields(details, "Health check")
}
