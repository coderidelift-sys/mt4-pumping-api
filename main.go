package main

import (
	"context"
	"log"
	"mtmanapi"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/config"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/mt"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/internal/valkey"
	"gitlab.com/smartin-teknologi-sistem-2/mt4/mt4-pumping-api/pkg/logger"
)

func main() {
	logger.InitializeLogger()
	logger.Info("Logger initialized and ready!")

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config.LoadConfig()
	valkey.InitRedis(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	login, err := strconv.Atoi(os.Getenv("LOGIN"))
	if err != nil {
		log.Fatalf("Invalid LOGIN format: %v", err)
	}
	cfg.Login = login

	var wg sync.WaitGroup
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	// 🔁 Reconnection loop
	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("Reconnection loop exiting due to context cancel")
				return
			default:
			}

			logger.Info("🔄 Attempting to connect to MT4...")
			mtApi, err := mt.ConnectAndLogin(cfg)
			if err != nil {
				logger.Error("❌ Failed to connect to MT4: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			logger.Info("✅ Successfully connected to MT4")

			receiver := mt.NewPumpReceiver(mtApi, valkey.Client, ctx, &wg, cfg.Platform, cfg.ServerName)
			mtmanapi.SetGlobalPumper(mtmanapi.NewDirectorPumpReceiver(receiver))
			mtmanapi.PumpingSwitchEx(mtApi, mtmanapi.CLIENT_FLAGS_HIDENEWS|mtmanapi.CLIENT_FLAGS_HIDEMAIL, 0)

			logger.Info("📡 MT4 Pumping started")

			for {
				if ctx.Err() != nil {
					break
				}
				if mtApi.IsConnected() == 0 {
					logger.Warn("⚠️ Lost connection to MT4 server, reconnecting...")
					break
				}
				time.Sleep(3 * time.Second)
			}

			mtApi.Disconnect()
			logger.Info("🔌 MT4 Disconnected. Retrying connection...")
		}
	}()

	<-sigs
	log.Println("Shutting down gracefully...")

	cancel()
	wg.Wait()

	log.Println("All goroutines stopped, exiting.")
}
