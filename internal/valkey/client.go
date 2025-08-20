package valkey

import (
	"context"
	"fmt"

	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/pkg/logger"

	"github.com/redis/go-redis/v9"
)

// Client is the global Redis client instance.
var Client *redis.Client

// InitRedis initializes the Redis (Valkey) connection.
func InitRedis(cfg *config.Config) {
	// Construct Redis address
	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)

	// Create Redis client
	Client = redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Ping Redis to check connection
	ctx := context.Background()
	_, err := Client.Ping(ctx).Result()
	if err != nil {
		logger.Error("❌ Failed to connect to Valkey ", err)
		panic(err) // Panic instead of os.Exit(1) for better error handling
	}

	logger.Info("✅ Connected to Valkey successfully")
}
