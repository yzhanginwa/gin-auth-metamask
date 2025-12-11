package config

import (
	"os"
	"time"
)

type Config struct {
	Database DatabaseConfig
	JWT      JWTConfig
	Server   ServerConfig
}

type DatabaseConfig struct {
	Driver string
	DSN    string
}

type JWTConfig struct {
	Secret         string
	ExpirationTime time.Duration
}

type ServerConfig struct {
	Port string
}

func Load() *Config {
	// Get database driver (postgres or mysql)
	dbDriver := getEnv("DB_DRIVER", "postgres")

	// Default DSN for postgres
	dbDSN := getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=metamask_auth port=5432 sslmode=disable")

	// JWT secret (change this in production!)
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")

	// JWT expiration (default 24 hours)
	jwtExpiration := 24 * time.Hour

	// Server port
	serverPort := getEnv("PORT", "8080")

	return &Config{
		Database: DatabaseConfig{
			Driver: dbDriver,
			DSN:    dbDSN,
		},
		JWT: JWTConfig{
			Secret:         jwtSecret,
			ExpirationTime: jwtExpiration,
		},
		Server: ServerConfig{
			Port: serverPort,
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
