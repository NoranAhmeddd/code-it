package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Env          string
	Port         string
	CORSOrigin   string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DBConfig struct {
	Server                 string
	Port                   string
	Database               string
	User                   string
	Password               string
	Encrypt                string
	TrustServerCertificate string
	MaxOpenConns           int
	MaxIdleConns           int
	ConnMaxLifetime        time.Duration
	PingTimeout            time.Duration
}

type Config struct {
	Server ServerConfig
	DB     DBConfig
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func intEnvOrDefault(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

// LoadEnvFile loads environment variables from .env in the current working
// directory or backend/.env when run from the repository root.
func LoadEnvFile() {
	if err := godotenv.Load(); err == nil {
		return
	}
	if err := godotenv.Load("backend/.env"); err == nil {
		return
	}
	log.Println("No .env file found; using system environment variables")
}

// Load reads application and database settings from environment variables.
func Load() (*Config, error) {
	LoadEnvFile()

	cfg := &Config{
		Server: ServerConfig{
			Env:          envOrDefault("APP_ENV", "development"),
			Port:         envOrDefault("PORT", "8080"),
			CORSOrigin:   envOrDefault("CORS_ORIGIN", "*"),
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		DB: DBConfig{
			Server:                 os.Getenv("DB_SERVER"),
			Port:                   envOrDefault("DB_PORT", "1433"),
			Database:               os.Getenv("DB_NAME"),
			User:                   os.Getenv("DB_USER"),
			Password:               os.Getenv("DB_PASSWORD"),
			Encrypt:                envOrDefault("DB_ENCRYPT", "true"),
			TrustServerCertificate: envOrDefault("DB_TRUST_SERVER_CERTIFICATE", "false"),
			MaxOpenConns:           intEnvOrDefault("DB_MAX_OPEN_CONNS", 10),
			MaxIdleConns:           intEnvOrDefault("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime:        5 * time.Minute,
			PingTimeout:            60 * time.Second,
		},
	}

	if cfg.DB.Server == "" || cfg.DB.Database == "" || cfg.DB.User == "" || cfg.DB.Password == "" {
		return cfg, fmt.Errorf("missing database configuration (require DB_SERVER, DB_NAME, DB_USER, DB_PASSWORD)")
	}

	return cfg, nil
}
