// Package configs provides configuration schema and loading for the application.
package configs

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds server, log, OTEL, and DB settings.
type Config struct {
	Server   Server
	Log      Log
	OTEL     OTEL
	Database Database
}

// Server holds HTTP server configuration.
type Server struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// Log holds logging configuration.
type Log struct {
	Level string
}

// OTEL holds OpenTelemetry configuration.
type OTEL struct {
	Endpoint string
	Insecure bool
}

// Database holds database connection configuration.
type Database struct {
	DSN string
}

// Load reads configuration from environment and returns Config.
// Defaults are applied when env vars are not set.
func Load() (Config, error) {
	cfg := Config{
		Server: Server{
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			Port:         getEnv("SERVER_PORT", "8000"),
			ReadTimeout:  getEnvDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getEnvDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
		},
		Log: Log{
			Level: getEnv("LOG_LEVEL", "info"),
		},
		OTEL: OTEL{
			Endpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
			Insecure: getEnvBool("OTEL_INSECURE", true),
		},
		Database: Database{
			DSN: getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/rbac?sslmode=disable"),
		},
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		b, err := strconv.ParseBool(v)
		if err == nil {
			return b
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return fallback
}

// Validate returns an error if required fields are missing or invalid.
func (c *Config) Validate() error {
	if c.Server.Port == "" {
		return fmt.Errorf("config: server port is required")
	}
	return nil
}
