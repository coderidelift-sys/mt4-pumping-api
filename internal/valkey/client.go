package valkey

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
)

// Client is the global Redis client instance with circuit breaker
var (
	Client *RedisClient
	once   sync.Once
)

// RedisClient wraps the Redis client with circuit breaker and monitoring
type RedisClient struct {
	client         *redis.Client
	circuitBreaker *CircuitBreaker
	config         *config.RedisConfig
	metrics        *RedisMetrics
	mu             sync.RWMutex
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	state           CircuitState
	failureCount    int
	lastFailureTime time.Time
	threshold       int
	timeout         time.Duration
	mu              sync.RWMutex
}

// CircuitState represents the current state of the circuit breaker
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

// RedisMetrics tracks Redis operation metrics
type RedisMetrics struct {
	TotalOperations      int64
	SuccessfulOperations int64
	FailedOperations     int64
	CircuitBreakerTrips  int64
	LastOperationTime    time.Time
	mu                   sync.RWMutex
}

// InitRedis initializes the Redis (Valkey) connection with circuit breaker
func InitRedis(cfg *config.Config) {
	once.Do(func() {
		Client = NewRedisClient(&cfg.Redis)
	})
}

// NewRedisClient creates a new Redis client with circuit breaker
func NewRedisClient(cfg *config.RedisConfig) *RedisClient {
	// Create Redis client with optimized settings
	client := redis.NewClient(&redis.Options{
		Addr:            fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:        cfg.Password,
		DB:              cfg.DB,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
		MaxRetries:      cfg.MaxRetries,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		PoolTimeout:     cfg.PoolTimeout,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,
	})

	// Create circuit breaker
	circuitBreaker := &CircuitBreaker{
		state:     StateClosed,
		threshold: 5,
		timeout:   30 * time.Second,
	}

	// Create metrics
	metrics := &RedisMetrics{}

	redisClient := &RedisClient{
		client:         client,
		circuitBreaker: circuitBreaker,
		config:         cfg,
		metrics:        metrics,
	}

	// Test connection
	if err := redisClient.testConnection(); err != nil {
		log.Error().Err(err).Msg("Failed to connect to Redis")
		panic(fmt.Sprintf("Redis connection failed: %v", err))
	}

	log.Info().Msg("✅ Connected to Valkey successfully")
	return redisClient
}

// testConnection tests the Redis connection
func (rc *RedisClient) testConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rc.client.Ping(ctx).Result()
	return err
}

// ExecuteWithCircuitBreaker executes Redis operations with circuit breaker protection
func (rc *RedisClient) ExecuteWithCircuitBreaker(ctx context.Context, operation func() error) error {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	// Check circuit breaker state
	if !rc.circuitBreaker.CanExecute() {
		rc.metrics.recordCircuitBreakerTrip()
		return fmt.Errorf("circuit breaker is open")
	}

	// Execute operation
	err := operation()

	// Record metrics
	rc.metrics.recordOperation(err == nil)

	// Update circuit breaker
	rc.circuitBreaker.recordResult(err == nil)

	return err
}

// Ping pings the Redis server
func (rc *RedisClient) Ping(ctx context.Context) error {
	return rc.ExecuteWithCircuitBreaker(ctx, func() error {
		_, err := rc.client.Ping(ctx).Result()
		return err
	})
}

// Publish publishes a message to a Redis channel
func (rc *RedisClient) Publish(ctx context.Context, channel string, message interface{}) error {
	return rc.ExecuteWithCircuitBreaker(ctx, func() error {
		_, err := rc.client.Publish(ctx, channel, message).Result()
		return err
	})
}

// Set sets a key-value pair in Redis
func (rc *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return rc.ExecuteWithCircuitBreaker(ctx, func() error {
		_, err := rc.client.Set(ctx, key, value, expiration).Result()
		return err
	})
}

// Get gets a value from Redis
func (rc *RedisClient) Get(ctx context.Context, key string) (string, error) {
	var result string
	err := rc.ExecuteWithCircuitBreaker(ctx, func() error {
		var getErr error
		result, getErr = rc.client.Get(ctx, key).Result()
		return getErr
	})
	return result, err
}

// Pipeline returns a Redis pipeline
func (rc *RedisClient) Pipeline() redis.Pipeliner {
	return rc.client.Pipeline()
}

// Close closes the Redis client
func (rc *RedisClient) Close() error {
	return rc.client.Close()
}

// GetMetrics returns the current Redis metrics
func (rc *RedisClient) GetMetrics() *RedisMetrics {
	rc.metrics.mu.RLock()
	defer rc.metrics.mu.RUnlock()
	// Return pointer to avoid mutex copying issues
	return rc.metrics
}

// GetCircuitBreakerState returns the current circuit breaker state
func (rc *RedisClient) GetCircuitBreakerState() CircuitState {
	rc.circuitBreaker.mu.RLock()
	defer rc.circuitBreaker.mu.RUnlock()
	return rc.circuitBreaker.state
}

// ResetCircuitBreaker resets the circuit breaker to closed state
func (rc *RedisClient) ResetCircuitBreaker() {
	rc.circuitBreaker.mu.Lock()
	defer rc.circuitBreaker.mu.Unlock()
	rc.circuitBreaker.state = StateClosed
	rc.circuitBreaker.failureCount = 0
}

// Circuit Breaker Methods

// CanExecute checks if the circuit breaker allows execution
func (cb *CircuitBreaker) CanExecute() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		// Check if timeout has passed
		if time.Since(cb.lastFailureTime) > cb.timeout {
			cb.state = StateHalfOpen
			return true
		}
		return false
	case StateHalfOpen:
		return true
	default:
		return false
	}
}

// recordResult records the result of an operation
func (cb *CircuitBreaker) recordResult(success bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if success {
		if cb.state == StateHalfOpen {
			// Success in half-open state, close the circuit
			cb.state = StateClosed
			cb.failureCount = 0
		}
	} else {
		cb.failureCount++
		cb.lastFailureTime = time.Now()

		if cb.state == StateClosed && cb.failureCount >= cb.threshold {
			// Open the circuit
			cb.state = StateOpen
		} else if cb.state == StateHalfOpen {
			// Failure in half-open state, open the circuit
			cb.state = StateOpen
		}
	}
}

// Metrics Methods

// recordOperation records an operation result
func (rm *RedisMetrics) recordOperation(success bool) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	rm.TotalOperations++
	rm.LastOperationTime = time.Now()

	if success {
		rm.SuccessfulOperations++
	} else {
		rm.FailedOperations++
	}
}

// recordCircuitBreakerTrip records a circuit breaker trip
func (rm *RedisMetrics) recordCircuitBreakerTrip() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.CircuitBreakerTrips++
}

// GetSuccessRate returns the success rate of operations
func (rm *RedisMetrics) GetSuccessRate() float64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	if rm.TotalOperations == 0 {
		return 0.0
	}
	return float64(rm.SuccessfulOperations) / float64(rm.TotalOperations) * 100
}

// GetFailureRate returns the failure rate of operations
func (rm *RedisMetrics) GetFailureRate() float64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	if rm.TotalOperations == 0 {
		return 0.0
	}
	return float64(rm.FailedOperations) / float64(rm.TotalOperations) * 100
}
