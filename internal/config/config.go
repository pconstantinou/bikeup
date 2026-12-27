package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/const/bikeup/internal/logging"
)

type Config struct {
	GRPCAddr       string
	DatabaseURL    string
	JWTSecret      string
	JWTTTL         time.Duration
	GoogleClientID string
	GoogleDevMode  bool
	MigrateOnStart bool
	MigrationsPath string
	LogLevel       string
	LogFormat      string
	ServiceName    string
}

func Load() (Config, error) {
	ttlHours := 24 * 90
	if v := os.Getenv("JWT_TTL_HOURS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("JWT_TTL_HOURS: %w", err)
		}
		ttlHours = n
	}
	if ttlHours <= 0 {
		return Config{}, fmt.Errorf("JWT_TTL_HOURS must be greater than 0")
	}

	cfg := Config{
		GRPCAddr:       getenv("GRPC_ADDR", ":9090"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTTTL:         time.Duration(ttlHours) * time.Hour,
		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleDevMode:  truthy(os.Getenv("GOOGLE_DEV_MODE")),
		MigrateOnStart: os.Getenv("MIGRATE_ON_START") != "0",
		MigrationsPath: getenv("MIGRATIONS_PATH", "migrations"),
		LogLevel:       getenv("LOG_LEVEL", "info"),
		LogFormat:      getenv("LOG_FORMAT", "json"),
		ServiceName:    getenv("SERVICE_NAME", "bikeup-api"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required")
	}
	if _, err := logging.ParseLevel(cfg.LogLevel); err != nil {
		return Config{}, err
	}
	switch strings.ToLower(cfg.LogFormat) {
	case "json", "text":
	default:
		return Config{}, fmt.Errorf("LOG_FORMAT must be json or text")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func truthy(v string) bool {
	return v == "1" || strings.EqualFold(v, "true")
}
