package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Service  ServiceConfig
	HTTP     HTTPConfig
	Log      LogConfig
	Auth     AuthConfig
	Postgres PostgresConfig
	Redis    RedisConfig
}

type ServiceConfig struct {
	Name        string
	Environment string
	Version     string
}

type HTTPConfig struct {
	Address         string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	MaxBodyBytes    int64
}

type LogConfig struct {
	Level  string
	Format string
}

type AuthConfig struct {
	Mode          string
	SubjectHeader string
	RolesHeader   string
}

type PostgresConfig struct {
	DSN            string
	Required       bool
	MaxOpenConns   int32
	MinOpenConns   int32
	ConnectTimeout time.Duration
}

type RedisConfig struct {
	Addr           string
	Username       string
	Password       string
	DB             int
	Required       bool
	ConnectTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Service: ServiceConfig{
			Name:        env("SERVICE_NAME", "template-service"),
			Environment: env("SERVICE_ENV", "local"),
			Version:     env("SERVICE_VERSION", "dev"),
		},
		HTTP: HTTPConfig{
			Address:         env("HTTP_ADDRESS", ":8080"),
			ReadTimeout:     envDuration("HTTP_READ_TIMEOUT", 5*time.Second),
			WriteTimeout:    envDuration("HTTP_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:     envDuration("HTTP_IDLE_TIMEOUT", 30*time.Second),
			RequestTimeout:  envDuration("HTTP_REQUEST_TIMEOUT", 15*time.Second),
			ShutdownTimeout: envDuration("HTTP_SHUTDOWN_TIMEOUT", 5*time.Second),
			MaxBodyBytes:    envInt64("HTTP_MAX_BODY_BYTES", 1<<20),
		},
		Log: LogConfig{
			Level:  env("LOG_LEVEL", "info"),
			Format: env("LOG_FORMAT", "json"),
		},
		Auth: AuthConfig{
			Mode:          env("AUTH_MODE", "disabled"),
			SubjectHeader: env("AUTH_SUBJECT_HEADER", "X-Auth-Subject"),
			RolesHeader:   env("AUTH_ROLES_HEADER", "X-Auth-Roles"),
		},
		Postgres: PostgresConfig{
			DSN:            env("POSTGRES_DSN", ""),
			Required:       envBool("POSTGRES_REQUIRED", false),
			MaxOpenConns:   int32(envInt("POSTGRES_MAX_OPEN_CONNS", 10)),
			MinOpenConns:   int32(envInt("POSTGRES_MIN_OPEN_CONNS", 0)),
			ConnectTimeout: envDuration("POSTGRES_CONNECT_TIMEOUT", 5*time.Second),
		},
		Redis: RedisConfig{
			Addr:           env("REDIS_ADDR", ""),
			Username:       env("REDIS_USERNAME", ""),
			Password:       env("REDIS_PASSWORD", ""),
			DB:             envInt("REDIS_DB", 0),
			Required:       envBool("REDIS_REQUIRED", false),
			ConnectTimeout: envDuration("REDIS_CONNECT_TIMEOUT", 3*time.Second),
		},
	}

	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Service.Name) == "" {
		return fmt.Errorf("service name is required")
	}
	if strings.TrimSpace(c.HTTP.Address) == "" {
		return fmt.Errorf("http address is required")
	}
	if c.HTTP.ReadTimeout <= 0 || c.HTTP.WriteTimeout <= 0 || c.HTTP.IdleTimeout <= 0 {
		return fmt.Errorf("http timeouts must be positive")
	}
	if c.HTTP.RequestTimeout <= 0 {
		return fmt.Errorf("request timeout must be positive")
	}
	if c.HTTP.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown timeout must be positive")
	}
	if c.HTTP.MaxBodyBytes <= 0 {
		return fmt.Errorf("max body size must be positive")
	}
	if c.Postgres.Required && strings.TrimSpace(c.Postgres.DSN) == "" {
		return fmt.Errorf("postgres dsn is required when postgres is marked required")
	}
	if c.Redis.Required && strings.TrimSpace(c.Redis.Addr) == "" {
		return fmt.Errorf("redis address is required when redis is marked required")
	}
	if c.Log.Format != "json" && c.Log.Format != "text" {
		return fmt.Errorf("log format must be json or text")
	}
	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("unsupported log level: %s", c.Log.Level)
	}
	switch c.Auth.Mode {
	case "disabled", "optional", "required":
	default:
		return fmt.Errorf("unsupported auth mode: %s", c.Auth.Mode)
	}
	if strings.TrimSpace(c.Auth.SubjectHeader) == "" {
		return fmt.Errorf("auth subject header is required")
	}
	if strings.TrimSpace(c.Auth.RolesHeader) == "" {
		return fmt.Errorf("auth roles header is required")
	}
	return nil
}

func env(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		d, err := time.ParseDuration(val)
		if err == nil {
			return d
		}
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			return parsed
		}
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	if val := os.Getenv(key); val != "" {
		if parsed, err := strconv.ParseInt(val, 10, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	if val := os.Getenv(key); val != "" {
		if parsed, err := strconv.ParseBool(val); err == nil {
			return parsed
		}
	}
	return fallback
}
