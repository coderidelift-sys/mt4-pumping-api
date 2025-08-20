package logger

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// InitializeLogger sets up logging with daily rotated files
func InitializeLogger() {
	// Load environment variables from .env file
	_ = godotenv.Load()

	// Create logs directory if not exists
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatal().Err(err).Msg("Failed to create logs directory")
	}

	// Generate log filename with YYYYMMDD format
	logFileName := time.Now().Format("20060102") + ".log"
	logFilePath := filepath.Join(logDir, logFileName)

	// Open log file in append mode
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to open log file")
	}

	// Console (pretty) writer
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: "2006-01-02 15:04:05",
	}

	// File writer with timestamp before message
	fileWriter := zerolog.ConsoleWriter{
		Out:        logFile,
		NoColor:    true, // Disable colors for file logs
		TimeFormat: "2006-01-02 15:04:05",
	}

	// Multi-output (console + file)
	log.Logger = zerolog.New(zerolog.MultiLevelWriter(consoleWriter, fileWriter)).
		With().
		Timestamp().
		Caller().
		Logger()

	// Set log level based on environment variable
	setLogLevel()
}

// setLogLevel sets the log level based on the LOG_LEVEL environment variable
func setLogLevel() {
	logLevel := strings.ToLower(os.Getenv("LOG_LEVEL")) // Get log level from env variable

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
		zerolog.SetGlobalLevel(zerolog.InfoLevel) // Default to INFO level
	}
}

// Log functions with formatted messages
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
