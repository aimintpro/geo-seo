package config

import (
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	ServerPort string
	DBType     string
	DBPath     string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	JWTExpiry  string
}

func Load() *Config {
	dbType := getEnv("DB_TYPE", "sqlite")

	dbPath := getEnv("DB_PATH", "./data/geo_seo.db")
	if dbType == "sqlite" {
		if absPath, err := filepath.Abs(dbPath); err == nil {
			dbPath = absPath
		}
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
		}
	}

	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DBType:     dbType,
		DBPath:     dbPath,
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "geo_seo"),
		JWTSecret:  getEnv("JWT_SECRET", "your-secret-key"),
		JWTExpiry:  getEnv("JWT_EXPIRY", "24h"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
