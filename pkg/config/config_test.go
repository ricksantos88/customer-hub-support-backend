package config

import (
	"strings"
	"testing"
)

// baseEnv returns a minimal valid environment for a development boot.
func baseEnv() map[string]string {
	return map[string]string{
		"APP_ENV":     "development",
		"DB_HOST":     "localhost",
		"DB_USER":     "app",
		"DB_PASSWORD": "secret",
		"DB_NAME":     "appdb",
		"DB_SSLMODE":  "disable",
	}
}

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	// Clear known keys first so tests do not leak into each other.
	for _, k := range []string{
		"APP_ENV", "APP_PORT", "DB_DSN", "DB_HOST", "DB_PORT", "DB_USER",
		"DB_PASSWORD", "DB_NAME", "DB_SSLMODE", "DB_MAX_CONNS", "DB_CONN_TIMEOUT",
		"LOG_LEVEL", "READ_TIMEOUT", "WRITE_TIMEOUT", "IDLE_TIMEOUT", "SHUTDOWN_TIMEOUT",
		"JWT_SECRET", "DOCS_ENABLED",
	} {
		t.Setenv(k, "")
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoad_ValidDevelopment(t *testing.T) {
	setEnv(t, baseEnv())
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.App.Port != 8080 {
		t.Errorf("default APP_PORT = %d, want 8080", cfg.App.Port)
	}
	if cfg.Database.MaxConns != 10 {
		t.Errorf("default DB_MAX_CONNS = %d, want 10", cfg.Database.MaxConns)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("default LOG_LEVEL = %q, want info", cfg.Log.Level)
	}
}

func TestLoad_MissingRequiredFailsFast(t *testing.T) {
	env := baseEnv()
	delete(env, "DB_PASSWORD")
	setEnv(t, env)
	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error for missing DB_PASSWORD, got nil")
	}
}

func TestLoad_ProductionRejectsSSLDisable(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["DB_SSLMODE"] = "disable"
	setEnv(t, env)
	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error for sslmode=disable in production (RN02), got nil")
	}
	if !strings.Contains(err.Error(), "RN02") {
		t.Errorf("error should reference RN02, got: %v", err)
	}
}

func TestLoad_ProductionAllowsRequire(t *testing.T) {
	env := baseEnv()
	env["APP_ENV"] = "production"
	env["DB_SSLMODE"] = "require"
	setEnv(t, env)
	if _, err := Load(); err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
}

func TestLoad_InvalidEnumsRejected(t *testing.T) {
	cases := map[string]map[string]string{
		"bad APP_ENV":   {"APP_ENV": "prod"},
		"bad LOG_LEVEL": {"LOG_LEVEL": "trace"},
		"bad APP_PORT":  {"APP_PORT": "70000"},
		"bad SSLMODE":   {"DB_SSLMODE": "maybe"},
	}
	for name, override := range cases {
		t.Run(name, func(t *testing.T) {
			env := baseEnv()
			for k, v := range override {
				env[k] = v
			}
			setEnv(t, env)
			if _, err := Load(); err == nil {
				t.Errorf("Load() expected error for %s, got nil", name)
			}
		})
	}
}

func TestLoad_DSNTakesPrecedence(t *testing.T) {
	env := map[string]string{
		"APP_ENV": "development",
		"DB_DSN":  "postgres://app:secret@localhost:5432/appdb?sslmode=disable",
	}
	setEnv(t, env)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if got := cfg.Database.ConnString(); got != env["DB_DSN"] {
		t.Errorf("ConnString() = %q, want DSN passthrough", got)
	}
}

func TestSecret_NeverLeaks(t *testing.T) {
	s := Secret("super-secret")
	if s.String() != "***" {
		t.Errorf("Secret.String() = %q, want ***", s.String())
	}
	b, _ := s.MarshalText()
	if string(b) != "***" {
		t.Errorf("Secret.MarshalText() = %q, want ***", b)
	}
	if s.Reveal() != "super-secret" {
		t.Errorf("Secret.Reveal() did not return original value")
	}
}
