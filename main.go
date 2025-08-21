package main

import (
	"context"
	"fmt"
	"mtmanapi"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/mt"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/valkey"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/pkg/logger"
)

// Application represents the main application
type Application struct {
	config       *config.Config
	mtManager    *mt.MT4Manager
	pumpReceiver *mt.PumpReceiver
	redis        *valkey.RedisClient
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	shutdown     chan struct{}
}

// NewApplication creates a new application instance
func NewApplication() *Application {
	ctx, cancel := context.WithCancel(context.Background())
	return &Application{
		ctx:      ctx,
		cancel:   cancel,
		shutdown: make(chan struct{}),
	}
}

// Initialize initializes the application
func (app *Application) Initialize() error {
	// Initialize logger
	logger.InitializeLogger()
	log.Info().Msg("🚀 MT4 Pumping API starting...")

	// Load configuration
	cfg := config.LoadConfig()
	app.config = cfg

	// Set runtime settings
	app.setRuntimeSettings()

	// Initialize Redis
	valkey.InitRedis(cfg)
	app.redis = valkey.Client

	// Validate MT4 credentials
	if err := app.validateMT4Credentials(); err != nil {
		return fmt.Errorf("MT4 credentials validation failed: %w", err)
	}

	log.Info().
		Str("platform", cfg.MT4.Platform).
		Str("server", cfg.MT4.ServerName).
		Int("login", cfg.MT4.Login).
		Str("environment", cfg.App.Environment).
		Msg("Application initialized successfully")

	return nil
}

// setRuntimeSettings sets Go runtime settings
func (app *Application) setRuntimeSettings() {
	// Set memory limit
	if app.config.Performance.MemoryLimit != "" {
		debug.SetMemoryLimit(parseMemoryLimit(app.config.Performance.MemoryLimit))
	}

	// Set GC percentage
	debug.SetGCPercent(app.config.Performance.GCPercent)

	// Set number of CPU cores
	runtime.GOMAXPROCS(runtime.NumCPU())

	log.Info().
		Str("memory_limit", app.config.Performance.MemoryLimit).
		Int("gc_percent", app.config.Performance.GCPercent).
		Int("cpu_cores", runtime.NumCPU()).
		Msg("Runtime settings configured")
}

// parseMemoryLimit parses memory limit string (e.g., "500MB", "1GB")
func parseMemoryLimit(limit string) int64 {
	// Default to 500MB if parsing fails
	defaultLimit := int64(500 * 1024 * 1024)

	if limit == "" {
		return defaultLimit
	}

	var multiplier int64 = 1
	switch limit[len(limit)-2:] {
	case "KB":
		multiplier = 1024
	case "MB":
		multiplier = 1024 * 1024
	case "GB":
		multiplier = 1024 * 1024 * 1024
	default:
		// Try to parse as bytes
		if parsed, err := strconv.ParseInt(limit, 10, 64); err == nil {
			return parsed
		}
		return defaultLimit
	}

	if parsed, err := strconv.ParseInt(limit[:len(limit)-2], 10, 64); err == nil {
		return parsed * multiplier
	}

	return defaultLimit
}

// validateMT4Credentials validates MT4 connection credentials
func (app *Application) validateMT4Credentials() error {
	if app.config.MT4.Server == "" {
		return fmt.Errorf("MT4 server is required")
	}
	if app.config.MT4.Login == 0 {
		return fmt.Errorf("MT4 login is required")
	}
	if app.config.MT4.Password == "" {
		return fmt.Errorf("MT4 password is required")
	}
	return nil
}

// Start starts the application
func (app *Application) Start() error {
	log.Info().Msg("🔄 Starting MT4 Pumping API...")

	// Start connection manager
	go app.connectionManager()

	// Start health monitoring
	go app.healthMonitor()

	// Start metrics reporting
	go app.metricsReporter()

	// Wait for shutdown signal
	app.waitForShutdown()

	return nil
}

// connectionManager manages MT4 connections with retry logic
func (app *Application) connectionManager() {
	log.Info().Msg("🔗 Connection manager started")

	for {
		select {
		case <-app.ctx.Done():
			log.Info().Msg("Connection manager shutting down")
			return
		default:
		}

		log.Info().Msg("🔄 Attempting to connect to MT4...")

		// Connect to MT4
		mtManager, err := mt.ConnectAndLogin(&app.config.MT4)
		if err != nil {
			log.Error().Err(err).Msg("❌ Failed to connect to MT4")

			// Wait before retry
			select {
			case <-app.ctx.Done():
				return
			case <-time.After(app.config.MT4.RetryDelay):
				continue
			}
		}

		app.mtManager = mtManager
		log.Info().Msg("✅ Successfully connected to MT4")

		// Create pump receiver
		app.pumpReceiver = mt.NewPumpReceiver(
			mtManager,
			app.redis,
			app.ctx,
			&app.wg,
			app.config.MT4.Platform,
			app.config.MT4.ServerName,
			&app.config.Performance,
		)

		// Set global pumper
		mtmanapi.SetGlobalPumper(mtmanapi.NewDirectorPumpReceiver(app.pumpReceiver))

		// Start pumping
		mtmanapi.PumpingSwitchEx(
			mtManager.GetAPI(),
			mtmanapi.CLIENT_FLAGS_HIDENEWS|mtmanapi.CLIENT_FLAGS_HIDEMAIL,
			0,
		)

		log.Info().Msg("📡 MT4 Pumping started")

		// Monitor connection
		app.monitorConnection(mtManager)
	}
}

// monitorConnection monitors the MT4 connection
func (app *Application) monitorConnection(mtManager *mt.MT4Manager) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-app.ctx.Done():
			return
		case <-ticker.C:
			if !mtManager.IsConnected() {
				log.Warn().Msg("⚠️ Lost connection to MT4 server, reconnecting...")
				return
			}
		}
	}
}

// healthMonitor monitors application health
func (app *Application) healthMonitor() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-app.ctx.Done():
			return
		case <-ticker.C:
			app.checkHealth()
		}
	}
}

// checkHealth performs health checks
func (app *Application) checkHealth() {
	// Check Redis health
	if app.redis != nil {
		if err := app.redis.Ping(app.ctx); err != nil {
			log.Error().Err(err).Msg("❌ Redis health check failed")
		}
	}

	// Check MT4 connection
	if app.mtManager != nil {
		status := app.mtManager.GetConnectionStatus()
		log.Debug().
			Bool("connected", status.IsConnected).
			Str("server", status.Server).
			Int("login", status.Login).
			Str("uptime", status.Uptime.String()).
			Msg("MT4 connection status")
	}

	// Check memory usage
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	log.Debug().
		Uint64("alloc_mb", m.Alloc/1024/1024).
		Uint64("total_alloc_mb", m.TotalAlloc/1024/1024).
		Uint64("sys_mb", m.Sys/1024/1024).
		Int("num_goroutines", runtime.NumGoroutine()).
		Msg("Memory and goroutine stats")
}

// metricsReporter reports application metrics
func (app *Application) metricsReporter() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-app.ctx.Done():
			return
		case <-ticker.C:
			app.reportMetrics()
		}
	}
}

// reportMetrics reports application metrics
func (app *Application) reportMetrics() {
	// Redis metrics
	if app.redis != nil {
		redisMetrics := app.redis.GetMetrics()
		circuitState := app.redis.GetCircuitBreakerState()

		log.Info().
			Int64("redis_total_ops", redisMetrics.TotalOperations).
			Float64("redis_success_rate", redisMetrics.GetSuccessRate()).
			Int("redis_circuit_state", int(circuitState)).
			Msg("Redis metrics")
	}

	// MT4 metrics
	if app.mtManager != nil {
		mt4Metrics := app.mtManager.GetMetrics()

		log.Info().
			Int64("mt4_connection_attempts", mt4Metrics.ConnectionAttempts).
			Float64("mt4_success_rate", mt4Metrics.GetConnectionSuccessRate()).
			Int64("mt4_disconnections", mt4Metrics.Disconnections).
			Msg("MT4 metrics")
	}

	// Pump receiver metrics
	if app.pumpReceiver != nil {
		pumpMetrics := app.pumpReceiver.GetMetrics()

		log.Info().
			Int64("pump_total_events", pumpMetrics.TotalEventsProcessed).
			Int64("pump_price_updates", pumpMetrics.PriceUpdatesProcessed).
			Int64("pump_order_updates", pumpMetrics.OrderUpdatesProcessed).
			Int64("pump_redis_published", pumpMetrics.RedisMessagesPublished).
			Msg("Pump receiver metrics")
	}
}

// waitForShutdown waits for shutdown signal
func (app *Application) waitForShutdown() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	log.Info().Msg("🔄 Waiting for shutdown signal...")
	<-sigs

	log.Info().Msg("🛑 Shutdown signal received, shutting down gracefully...")
	app.Shutdown()
}

// Shutdown gracefully shuts down the application
func (app *Application) Shutdown() {
	log.Info().Msg("🔄 Starting graceful shutdown...")

	// Cancel context
	app.cancel()

	// Stop pump receiver
	if app.pumpReceiver != nil {
		app.pumpReceiver.Stop()
	}

	// Stop MT4 manager
	if app.mtManager != nil {
		app.mtManager.Stop()
	}

	// Close Redis connection
	if app.redis != nil {
		if err := app.redis.Close(); err != nil {
			log.Error().Err(err).Msg("Error closing Redis connection")
		}
	}

	// Wait for all goroutines to finish
	done := make(chan struct{})
	go func() {
		app.wg.Wait()
		close(done)
	}()

	// Wait with timeout
	select {
	case <-done:
		log.Info().Msg("✅ All goroutines stopped successfully")
	case <-time.After(30 * time.Second):
		log.Warn().Msg("⚠️ Shutdown timeout reached, forcing exit")
	}

	log.Info().Msg("👋 Application shutdown complete")
}

// main is the application entry point
func main() {
	// Create application
	app := NewApplication()

	// Initialize application
	if err := app.Initialize(); err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize application")
	}

	// Start application
	if err := app.Start(); err != nil {
		log.Fatal().Err(err).Msg("Failed to start application")
	}
}
