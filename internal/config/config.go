package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port              string
	APIKeys           []string
	RateLimitPerMinute int
	CacheTTL          time.Duration
	CacheMaxSize      int
	HTTPTimeout       time.Duration
}

func Load() *Config {
	keys := getEnv("API_KEYS", "")
	if keys == "" {
		log.Fatal("API_KEYS environment variable is required")
	}

	return &Config{
		Port:              getEnv("SERVER_PORT", "8080"),
		APIKeys:           strings.Split(keys, ","),
		RateLimitPerMinute: getEnvInt("RATE_LIMIT_PER_MINUTE", 60),
		CacheTTL:          time.Duration(getEnvInt("CACHE_TTL_SECONDS", 300)) * time.Second,
		CacheMaxSize:      getEnvInt("CACHE_MAX_SIZE", 1000),
		HTTPTimeout:       time.Duration(getEnvInt("HTTP_TIMEOUT_SECONDS", 30)) * time.Second,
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
