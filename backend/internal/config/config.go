package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Addr           string
	DatabaseURL    string
	JWTSecret      []byte
	JWTExpiry      time.Duration
	MigrationsPath string
}

func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	migrations := os.Getenv("MIGRATIONS_PATH")
	if migrations == "" {
		migrations = "file://migrations"
	}
	return &Config{
		Addr:           addr,
		DatabaseURL:    dbURL,
		JWTSecret:      []byte(secret),
		JWTExpiry:      24 * time.Hour,
		MigrationsPath: migrations,
	}, nil
}
