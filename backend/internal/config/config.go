package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddress              string
	PostgresDSN              string
	MongoURI                 string
	MongoDatabase            string
	RedisAddress             string
	IngestionQueueSize       int
	IngestionWorkers         int
	IngestionRateLimitPerSec int
	AggregationWindow        time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddress:              envOrDefault("HTTP_ADDRESS", ":8080"),
		PostgresDSN:              envOrDefault("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/ims?sslmode=disable"),
		MongoURI:                 envOrDefault("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase:            envOrDefault("MONGO_DATABASE", "ims"),
		RedisAddress:             envOrDefault("REDIS_ADDRESS", "localhost:6379"),
		IngestionQueueSize:       intEnvOrDefault("INGESTION_QUEUE_SIZE", 200000),
		IngestionWorkers:         intEnvOrDefault("INGESTION_WORKERS", 32),
		IngestionRateLimitPerSec: intEnvOrDefault("INGESTION_RATE_LIMIT_PER_SEC", 30000),
		AggregationWindow:        time.Duration(intEnvOrDefault("AGGREGATION_WINDOW_MINUTES", 60)) * time.Minute,
	}

	if cfg.IngestionQueueSize < 1000 {
		return Config{}, fmt.Errorf("INGESTION_QUEUE_SIZE must be at least 1000")
	}

	if cfg.IngestionWorkers < 1 {
		return Config{}, fmt.Errorf("INGESTION_WORKERS must be at least 1")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func intEnvOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
