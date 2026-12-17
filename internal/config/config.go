package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config holds application runtime configuration loaded from environment variables.
type Config struct {
	AppEnv                  string        `env:"APP_ENV" envDefault:"development"`
	AppPort                 string        `env:"APP_PORT" envDefault:"8080"`
	CORSAllowedOrigins      []string      `env:"CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:5173"`
	DatabaseURL             string        `env:"DATABASE_URL,required"`
	JWTSecret               string        `env:"JWT_SECRET,required"`
	JWTAccessTTLMinutes     int           `env:"JWT_ACCESS_TTL_MINUTES" envDefault:"15"`
	JWTRefreshTTLDays       int           `env:"JWT_REFRESH_TTL_DAYS" envDefault:"7"`
	StorageDir              string        `env:"STORAGE_DIR" envDefault:"./storage/uploads"`
	MaxUploadThesisEbookMB  int64         `env:"MAX_UPLOAD_THESIS_EBOOK_MB" envDefault:"25"`
	MaxUploadDefaultMB      int64         `env:"MAX_UPLOAD_DEFAULT_MB" envDefault:"15"`
	ReadHeaderTimeout       time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"10s"`
}

// Load reads optional .env file and parses environment variables into Config.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse env config: %w", err)
	}

	if strings.TrimSpace(cfg.JWTSecret) == "" || len(cfg.JWTSecret) < 16 {
		return Config{}, errors.New("validate env config: JWT_SECRET must be at least 16 characters")
	}

	return cfg, nil
}

// AccessTokenTTL returns the configured access token lifetime.
func (c Config) AccessTokenTTL() time.Duration {
	return time.Duration(c.JWTAccessTTLMinutes) * time.Minute
}

// RefreshTokenTTL returns the configured refresh token lifetime.
func (c Config) RefreshTokenTTL() time.Duration {
	return time.Duration(c.JWTRefreshTTLDays) * 24 * time.Hour
}
