package config

import "testing"

func TestLoadRequiresDatabaseAndSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing config to fail")
	}
}

func TestLoadLoggingDefaultsAndOverrides(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "text")
	t.Setenv("SERVICE_NAME", "bikeup-api")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "debug" || cfg.LogFormat != "text" || cfg.ServiceName != "bikeup-api" {
		t.Fatalf("unexpected logging config: %+v", cfg)
	}
}

func TestLoadDefaultJWTTTLIsNinetyDays(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_TTL_HOURS", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTTTL.Hours() != 24*90 {
		t.Fatalf("jwt ttl hours %v", cfg.JWTTTL.Hours())
	}
}

func TestLoadRejectsInvalidJWTTTL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_TTL_HOURS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid JWT_TTL_HOURS to fail")
	}
}

func TestLoadRejectsInvalidLogLevel(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://bikeup:bikeup@127.0.0.1:5433/bikeup?sslmode=disable")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("LOG_LEVEL", "trace")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid LOG_LEVEL to fail")
	}
}
