package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port               string
	AdminToken         string
	RateLimitPerMinute int
	CacheTTL           time.Duration
	CacheMaxSize       int
	HTTPTimeout        time.Duration
	DBPath             string
}

func Load() *Config {
	adminToken := getEnv("ADMIN_TOKEN", "")
	if adminToken == "" {
		log.Fatal("ADMIN_TOKEN environment variable is required")
	}

	return &Config{
		Port:               getEnv("SERVER_PORT", "8080"),
		AdminToken:         adminToken,
		RateLimitPerMinute: getEnvInt("RATE_LIMIT_PER_MINUTE", 60),
		CacheTTL:           time.Duration(getEnvInt("CACHE_TTL_SECONDS", 300)) * time.Second,
		CacheMaxSize:       getEnvInt("CACHE_MAX_SIZE", 1000),
		HTTPTimeout:        time.Duration(getEnvInt("HTTP_TIMEOUT_SECONDS", 30)) * time.Second,
		DBPath:             getEnv("DB_PATH", "medium-api.db"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}
