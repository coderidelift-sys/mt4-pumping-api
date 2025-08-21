package mt

import (
	"context"
	"fmt"
	"mtmanapi"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
)

var (
	factory              = mtmanapi.NewCManagerFactory()
	isFactoryInitialized = false
	version              = combineUint16s(mtmanapi.ManAPIProgramBuild, mtmanapi.ManAPIProgramVersion)
	factoryMu            sync.RWMutex
)

// MT4Manager wraps the MT4 manager with enhanced functionality
type MT4Manager struct {
	api          mtmanapi.CManagerInterface
	config       *config.MT4Config
	connectionMu sync.RWMutex
	isConnected  bool
	lastPing     time.Time
	pingInterval time.Duration
	stopPing     chan struct{}
	metrics      *MT4Metrics
}

// MT4Metrics tracks MT4 connection metrics
type MT4Metrics struct {
	ConnectionAttempts    int64
	SuccessfulConnections int64
	FailedConnections     int64
	Disconnections        int64
	LastConnectionTime    time.Time
	TotalUptime           time.Duration
	mu                    sync.RWMutex
}

// ConnectionStatus represents the current connection status
type ConnectionStatus struct {
	IsConnected    bool
	LastPing       time.Time
	Uptime         time.Duration
	Server         string
	Login          int
	ConnectionTime time.Time
}

func combineUint16s(a, b int) int {
	return int(uint32(a) | uint32(b)<<16)
}

// CreateManager initializes and returns a new MT4 manager instance.
func CreateManager() (mtmanapi.CManagerInterface, error) {
	factoryMu.Lock()
	defer factoryMu.Unlock()

	if !isFactoryInitialized {
		if err := initializeFactory(); err != nil {
			return nil, fmt.Errorf("failed to initialize factory: %w", err)
		}
		isFactoryInitialized = true
	}

	mtapi := factory.Create(version)
	if mtapi == nil {
		return nil, fmt.Errorf("failed to create manager interface")
	}

	return mtapi, nil
}

// initializeFactory initializes the MT4 factory
func initializeFactory() error {
	factory.Init()
	if factory.IsValid() == 0 {
		return fmt.Errorf("failed to load mtmanapi DLL")
	}

	if factory.WinsockStartup() != mtmanapi.RET_OK {
		return fmt.Errorf("failed to initialize WinsockStartup")
	}

	return nil
}

// NewMT4Manager creates a new MT4 manager with enhanced functionality
func NewMT4Manager(cfg *config.MT4Config) *MT4Manager {
	return &MT4Manager{
		config:       cfg,
		pingInterval: 30 * time.Second,
		stopPing:     make(chan struct{}),
		metrics:      &MT4Metrics{},
	}
}

// ConnectAndLogin handles connection and login to the MT4 server with retry logic.
func ConnectAndLogin(cfg *config.MT4Config) (*MT4Manager, error) {
	manager := NewMT4Manager(cfg)

	// Attempt connection with retry logic
	var lastErr error
	for attempt := 1; attempt <= cfg.RetryCount; attempt++ {
		log.Info().Int("attempt", attempt).Int("max_attempts", cfg.RetryCount).Msg("Attempting to connect to MT4")

		if err := manager.connect(); err != nil {
			lastErr = fmt.Errorf("connection attempt %d failed: %w", attempt, err)
			log.Warn().Err(err).Int("attempt", attempt).Msg("MT4 connection failed")

			if attempt < cfg.RetryCount {
				log.Info().Str("delay", cfg.RetryDelay.String()).Msg("Waiting before retry")
				time.Sleep(cfg.RetryDelay)
			}
			continue
		}

		if err := manager.login(); err != nil {
			lastErr = fmt.Errorf("login attempt %d failed: %w", attempt, err)
			log.Warn().Err(err).Int("attempt", attempt).Msg("MT4 login failed")

			manager.disconnect()

			if attempt < cfg.RetryCount {
				log.Info().Str("delay", cfg.RetryDelay.String()).Msg("Waiting before retry")
				time.Sleep(cfg.RetryDelay)
			}
			continue
		}

		// Success - start ping monitoring
		manager.startPingMonitoring()
		log.Info().Msg("✅ Successfully connected and logged into MT4")
		return manager, nil
	}

	return nil, fmt.Errorf("failed to connect after %d attempts: %w", cfg.RetryCount, lastErr)
}

// connect establishes connection to MT4 server
func (m *MT4Manager) connect() error {
	m.connectionMu.Lock()
	defer m.connectionMu.Unlock()

	// Create new manager instance
	api, err := CreateManager()
	if err != nil {
		m.metrics.recordConnectionAttempt(false)
		return fmt.Errorf("failed to create manager: %w", err)
	}

	// Set connection timeout
	_, cancel := context.WithTimeout(context.Background(), m.config.Timeout)
	defer cancel()

	// Connect to the MT4 server
	if errno := api.Connect(m.config.Server); errno != mtmanapi.RET_OK {
		m.metrics.recordConnectionAttempt(false)
		return fmt.Errorf("connection failed: %d %s", errno, api.ErrorDescription(errno))
	}

	m.api = api
	m.isConnected = true
	m.metrics.recordConnectionAttempt(true)

	log.Info().Str("server", m.config.Server).Msg("✅ Connected to MT4")
	return nil
}

// login authenticates with MT4 server
func (m *MT4Manager) login() error {
	if m.api == nil {
		return fmt.Errorf("no MT4 manager instance available")
	}

	// Set login timeout
	_, cancel := context.WithTimeout(context.Background(), m.config.Timeout)
	defer cancel()

	// Login to the MT4 account
	if errno := m.api.Login(m.config.Login, m.config.Password); errno != mtmanapi.RET_OK {
		return fmt.Errorf("login failed: %d %s", errno, m.api.ErrorDescription(errno))
	}

	log.Info().Int("login", m.config.Login).Str("server", m.config.ServerName).Msg("✅ Logged into MT4")
	return nil
}

// disconnect closes the MT4 connection
func (m *MT4Manager) disconnect() {
	m.connectionMu.Lock()
	defer m.connectionMu.Unlock()

	if m.api != nil && m.isConnected {
		m.api.Disconnect()
		m.isConnected = false
		m.metrics.recordDisconnection()
		log.Info().Msg("🔌 MT4 Disconnected")
	}
}

// IsConnected checks if the MT4 connection is active
func (m *MT4Manager) IsConnected() bool {
	m.connectionMu.RLock()
	defer m.connectionMu.RUnlock()

	if !m.isConnected || m.api == nil {
		return false
	}

	// Check if the connection is still valid
	return m.api.IsConnected() != 0
}

// GetAPI returns the underlying MT4 API interface
func (m *MT4Manager) GetAPI() mtmanapi.CManagerInterface {
	m.connectionMu.RLock()
	defer m.connectionMu.RUnlock()
	return m.api
}

// GetConnectionStatus returns the current connection status
func (m *MT4Manager) GetConnectionStatus() ConnectionStatus {
	m.connectionMu.RLock()
	defer m.connectionMu.RUnlock()

	return ConnectionStatus{
		IsConnected:    m.isConnected,
		LastPing:       m.lastPing,
		Uptime:         time.Since(m.metrics.LastConnectionTime),
		Server:         m.config.Server,
		Login:          m.config.Login,
		ConnectionTime: m.metrics.LastConnectionTime,
	}
}

// startPingMonitoring starts the ping monitoring goroutine
func (m *MT4Manager) startPingMonitoring() {
	go func() {
		ticker := time.NewTicker(m.pingInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				m.ping()
			case <-m.stopPing:
				return
			}
		}
	}()
}

// ping sends a ping to check connection health
func (m *MT4Manager) ping() {
	if !m.IsConnected() {
		return
	}

	// Simple connection check
	if m.api.IsConnected() == 0 {
		log.Warn().Msg("⚠️ MT4 connection lost during ping")
		m.disconnect()
		return
	}

	m.connectionMu.Lock()
	m.lastPing = time.Now()
	m.connectionMu.Unlock()
}

// Stop stops the MT4 manager and closes connections
func (m *MT4Manager) Stop() {
	close(m.stopPing)
	m.disconnect()
}

// GetMetrics returns the current MT4 metrics
func (m *MT4Manager) GetMetrics() *MT4Metrics {
	m.metrics.mu.RLock()
	defer m.metrics.mu.RUnlock()
	// Return pointer to avoid mutex copying issues
	return m.metrics
}

// Metrics Methods

// recordConnectionAttempt records a connection attempt
func (m *MT4Metrics) recordConnectionAttempt(success bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ConnectionAttempts++
	if success {
		m.SuccessfulConnections++
		m.LastConnectionTime = time.Now()
	} else {
		m.FailedConnections++
	}
}

// recordDisconnection records a disconnection
func (m *MT4Metrics) recordDisconnection() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Disconnections++
}

// GetConnectionSuccessRate returns the connection success rate
func (m *MT4Metrics) GetConnectionSuccessRate() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.ConnectionAttempts == 0 {
		return 0.0
	}
	return float64(m.SuccessfulConnections) / float64(m.ConnectionAttempts) * 100
}

// GetConnectionFailureRate returns the connection failure rate
func (m *MT4Metrics) GetConnectionFailureRate() float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.ConnectionAttempts == 0 {
		return 0.0
	}
	return float64(m.FailedConnections) / float64(m.ConnectionAttempts) * 100
}
