package config

import (
	"flag"
	"os"
)

type Config struct {
	StorageType string
	DatabaseDSN string
	Port        string
	BaseURL     string
}

func MustLoad() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.StorageType, "storage", envOrDefault("STORAGE_TYPE", "memory"),
		"storage backend: memory or postgres")
	flag.StringVar(&cfg.DatabaseDSN, "database-dsn", envOrDefault("DATABASE_DSN", ""),
		"PostgreSQL connection string (required when storage=postgres)")
	flag.StringVar(&cfg.Port, "port", envOrDefault("PORT", "8080"),
		"HTTP server port")
	flag.StringVar(&cfg.BaseURL, "base-url", envOrDefault("BASE_URL", "http://localhost:8080"),
		"public base URL for generated short links")
	flag.Parse()

	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
