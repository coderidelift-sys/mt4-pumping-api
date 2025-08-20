package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Platform   string
	ServerName string
	Server     string
	Login      int
	Password   string
	Redis      RedisConfig
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

func LoadConfig() *Config {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// Convert LOGIN to integer
	login, err := strconv.Atoi(os.Getenv("LOGIN"))
	if err != nil {
		log.Fatalf("Invalid LOGIN format: %v", err)
	}

	// Convert REDIS_PORT to integer
	redisPort, err := strconv.Atoi(os.Getenv("REDIS_PORT"))
	if err != nil {
		log.Fatalf("Invalid REDIS_PORT format: %v", err)
	}

	// Convert REDIS_DB to integer
	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
		log.Fatalf("Invalid REDIS_DB format: %v", err)
	}

	return &Config{
		Platform:   os.Getenv("PLATFORM"),
		ServerName: os.Getenv("SERVER_NAME"),
		Server:     os.Getenv("SERVER"),
		Login:      login,
		Password:   os.Getenv("PASSWORD"),
		Redis: RedisConfig{
			Host:     os.Getenv("REDIS_HOST"),
			Port:     redisPort,
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       redisDB,
		},
	}
}
