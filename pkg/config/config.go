// Package config loads and validates application configuration exclusively from
// environment variables (12-factor, AGENTS.md §9). Invalid or missing required
// configuration aborts the boot (fail-fast, RN01) — the app never starts with an
// insecure default.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Environment enumerates the supported deployment environments.
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
)

// Secret wraps a sensitive string so it is never accidentally logged or
// serialized. Its String/MarshalText representations are always redacted; use
// Reveal only at the point of use (AGENTS.md §6).
type Secret string

func (Secret) String() string               { return "***" }
func (Secret) MarshalText() ([]byte, error) { return []byte("***"), nil }
func (s Secret) Reveal() string             { return string(s) }

// AppConfig holds the application server settings.
type AppConfig struct {
	Env                    Environment
	Port                   int
	ReadTimeoutSeconds     int
	WriteTimeoutSeconds    int
	IdleTimeoutSeconds     int
	ShutdownTimeoutSeconds int
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	DSN                Secret
	Host               string
	Port               int
	User               string
	Password           Secret
	Name               string
	SSLMode            string
	MaxConns           int
	ConnTimeoutSeconds int
}

// LogConfig holds logging settings.
type LogConfig struct {
	Level string
}

// AuthConfig holds settings for the identity feature (feature 02). It is loaded
// here so the single config object is the source of truth.
type AuthConfig struct {
	JWTSecret          Secret
	AccessTokenTTLMin  int
	RefreshTokenTTLDay int
}

// DocsConfig controls exposure of the OpenAPI docs (feature 05, RN08).
type DocsConfig struct {
	Enabled bool
}

// Config is the fully validated configuration object.
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Log      LogConfig
	Auth     AuthConfig
	Docs     DocsConfig
}

// ConnString builds a libpq/pgx connection string. DB_DSN takes precedence over
// the discrete fields when present.
func (d DatabaseConfig) ConnString() string {
	if d.DSN.Reveal() != "" {
		return d.DSN.Reveal()
	}
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password.Reveal(), d.Name, d.SSLMode,
	)
}

// Load reads, defaults and validates the configuration from the environment.
func Load() (*Config, error) {
	v := &validator{}

	cfg := &Config{
		App: AppConfig{
			Env:                    Environment(getDefault("APP_ENV", "development")),
			Port:                   v.intDefault("APP_PORT", 8080),
			ReadTimeoutSeconds:     v.intDefault("READ_TIMEOUT", 10),
			WriteTimeoutSeconds:    v.intDefault("WRITE_TIMEOUT", 10),
			IdleTimeoutSeconds:     v.intDefault("IDLE_TIMEOUT", 60),
			ShutdownTimeoutSeconds: v.intDefault("SHUTDOWN_TIMEOUT", 15),
		},
		Database: DatabaseConfig{
			DSN:                Secret(os.Getenv("DB_DSN")),
			Host:               os.Getenv("DB_HOST"),
			Port:               v.intDefault("DB_PORT", 5432),
			User:               os.Getenv("DB_USER"),
			Password:           Secret(os.Getenv("DB_PASSWORD")),
			Name:               os.Getenv("DB_NAME"),
			SSLMode:            getDefault("DB_SSLMODE", "disable"),
			MaxConns:           v.intDefault("DB_MAX_CONNS", 10),
			ConnTimeoutSeconds: v.intDefault("DB_CONN_TIMEOUT", 5),
		},
		Log: LogConfig{
			Level: getDefault("LOG_LEVEL", "info"),
		},
		Auth: AuthConfig{
			JWTSecret:          Secret(os.Getenv("JWT_SECRET")),
			AccessTokenTTLMin:  v.intDefault("JWT_ACCESS_TTL_MIN", 720), // 12h
			RefreshTokenTTLDay: v.intDefault("JWT_REFRESH_TTL_DAYS", 7),
		},
		Docs: DocsConfig{
			// RN08: docs default to disabled in production, enabled elsewhere.
			Enabled: boolDefault("DOCS_ENABLED", Environment(getDefault("APP_ENV", "development")) != EnvProduction),
		},
	}

	cfg.validate(v)
	if err := v.err(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate(v *validator) {
	// APP_ENV enum.
	switch c.App.Env {
	case EnvDevelopment, EnvStaging, EnvProduction:
	default:
		v.add("APP_ENV must be one of development|staging|production, got %q", c.App.Env)
	}

	if c.App.Port < 1 || c.App.Port > 65535 {
		v.add("APP_PORT must be in 1..65535, got %d", c.App.Port)
	}
	for name, val := range map[string]int{
		"READ_TIMEOUT": c.App.ReadTimeoutSeconds, "WRITE_TIMEOUT": c.App.WriteTimeoutSeconds,
		"IDLE_TIMEOUT": c.App.IdleTimeoutSeconds, "SHUTDOWN_TIMEOUT": c.App.ShutdownTimeoutSeconds,
	} {
		if val <= 0 {
			v.add("%s must be > 0, got %d", name, val)
		}
	}

	// Database: DB_DSN or all discrete fields.
	if c.Database.DSN.Reveal() == "" {
		if c.Database.Host == "" {
			v.add("DB_HOST is required when DB_DSN is absent")
		}
		if c.Database.User == "" {
			v.add("DB_USER is required when DB_DSN is absent")
		}
		if c.Database.Password.Reveal() == "" {
			v.add("DB_PASSWORD is required when DB_DSN is absent")
		}
		if c.Database.Name == "" {
			v.add("DB_NAME is required when DB_DSN is absent")
		}
		if c.Database.Port < 1 || c.Database.Port > 65535 {
			v.add("DB_PORT must be in 1..65535, got %d", c.Database.Port)
		}
	} else if _, err := url.Parse(c.Database.DSN.Reveal()); err != nil {
		v.add("DB_DSN is not a valid connection string")
	}

	switch c.Database.SSLMode {
	case "disable", "require", "verify-full":
	default:
		v.add("DB_SSLMODE must be one of disable|require|verify-full, got %q", c.Database.SSLMode)
	}
	// RN02 — production forbids sslmode=disable.
	if c.App.Env == EnvProduction && c.Database.SSLMode == "disable" {
		v.add("DB_SSLMODE=disable is not allowed in production (RN02): use require or verify-full")
	}

	if c.Database.MaxConns < 1 {
		v.add("DB_MAX_CONNS must be >= 1, got %d", c.Database.MaxConns)
	}
	if c.Database.ConnTimeoutSeconds <= 0 {
		v.add("DB_CONN_TIMEOUT must be > 0, got %d", c.Database.ConnTimeoutSeconds)
	}

	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		v.add("LOG_LEVEL must be one of debug|info|warn|error, got %q", c.Log.Level)
	}
}

// --- helpers ---

func getDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func boolDefault(key string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

// validator accumulates configuration errors so the boot reports them all at once.
type validator struct {
	errs []string
}

func (v *validator) add(format string, args ...any) {
	v.errs = append(v.errs, fmt.Sprintf(format, args...))
}

func (v *validator) intDefault(key string, def int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		v.add("%s must be an integer, got %q", key, raw)
		return def
	}
	return n
}

func (v *validator) err() error {
	if len(v.errs) == 0 {
		return nil
	}
	return fmt.Errorf("invalid configuration:\n  - %s", strings.Join(v.errs, "\n  - "))
}
