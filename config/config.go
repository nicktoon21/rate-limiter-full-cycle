package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Redis     RedisConfig
	RateLimit RateLimitConfig
	Server    ServerConfig
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type RateLimitConfig struct {
	IPRequestsPerSecond       int
	IPBlockDurationSeconds    int
	TokenRequestsPerSecond    int
	TokenBlockDurationSeconds int
}

type ServerConfig struct {
	Port string
}

func Load() (*Config, error) {
	// Carregar arquivo .env se existir
	godotenv.Load()

	config := &Config{
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		RateLimit: RateLimitConfig{
			IPRequestsPerSecond:       getEnvAsInt("RATE_LIMIT_IP_REQUESTS_PER_SECOND", 5),
			IPBlockDurationSeconds:    getEnvAsInt("RATE_LIMIT_IP_BLOCK_DURATION_SECONDS", 300),
			TokenRequestsPerSecond:    getEnvAsInt("RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND", 100),
			TokenBlockDurationSeconds: getEnvAsInt("RATE_LIMIT_TOKEN_BLOCK_DURATION_SECONDS", 300),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
