package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dorsone/gogram/internal/app"
	"github.com/dorsone/gogram/internal/config"
)
var (
    version   = "dev"
    buildTime = "unknown"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(log); err != nil {
		log.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	info := app.BuildInfo{
		Version:   version,
		BuildTime: buildTime,
	}

	fmt.Println("dasadsdasasd")
	return app.Run(ctx, cfg, log, info)

}
