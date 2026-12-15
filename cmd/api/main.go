package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/dorsone/gogram/internal/app"
	"github.com/dorsone/gogram/internal/config"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

const logDir = "logs/route"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}

	// ponytail: один файл на дату запуска, без ротации. Ротацию добавить, когда процесс будет жить дольше суток.
	logFile := filepath.Join(logDir, "route-"+time.Now().Format(time.DateOnly)+".log")
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	log := slog.New(slog.NewJSONHandler(
		io.MultiWriter(os.Stdout, file),
		&slog.HandlerOptions{Level: cfg.App.LogLevel},
	))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	info := app.BuildInfo{Version: version, BuildTime: buildTime}
	if err := app.Run(ctx, cfg, log, info); err != nil {
		log.Error("application stopped with error", "err", err)
		return err
	}

	return nil
}
