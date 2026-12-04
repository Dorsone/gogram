package main

import (
	"context"
	"github.com/dorsone/gogram/internal/app"
	"github.com/dorsone/gogram/internal/config"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {

	// Bugungi sanani olish
	date := time.Now().Format("2007-04-26")

	// Log papkasini yaratish
	logDir := "logs/route"

	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic(err)
	}

	// Fayl nomini yaratish
	logFile := filepath.Join(logDir, "route-"+date+".log")

	// Log faylni ochish yoki yaratish
	file, err := os.OpenFile(
		logFile,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Logger
	log := slog.New(slog.NewJSONHandler(file, nil))

	if err := run(log); err != nil {
		log.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.App.LogLevel,
	}))

	logger.Debug("debug message")
	logger.Info("server started")
	logger.Warn("something unusual")
	logger.Error("database connection failed")


	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	info := app.BuildInfo{
		Version:   version,
		BuildTime: buildTime,
	}

	return app.Run(ctx, cfg, log, info)

}
