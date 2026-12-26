package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("APP_SHUTDOWN_TIMEOUT", "15s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.App.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %v, want debug", cfg.App.LogLevel)
	}
	if cfg.App.ShutdownTimeout != 15*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 15s", cfg.App.ShutdownTimeout)
	}
}

func TestLoadInvalid(t *testing.T) {
	t.Setenv("LOG_LEVEL", "loud")
	t.Setenv("APP_SHUTDOWN_TIMEOUT", "ten")

	if _, err := Load(); err == nil {
		t.Fatal("Load: want error, got nil")
	}
}

func TestDSNEscapesPassword(t *testing.T) {
	d := DB{Username: "u", Password: "p@ss/w:rd", Host: "localhost", Port: "5432", Name: "db"}

	want := "postgres://u:p%40ss%2Fw%3Ard@localhost:5432/db?sslmode=disable"
	if got := d.DSN(); got != want {
		t.Errorf("DSN = %q, want %q", got, want)
	}
}
