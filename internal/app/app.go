package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/dorsone/gogram/internal/auth"
	"github.com/dorsone/gogram/internal/chat"
	"github.com/dorsone/gogram/internal/config"
	"github.com/dorsone/gogram/internal/db"
	"github.com/dorsone/gogram/internal/otp"
	"github.com/dorsone/gogram/internal/platform/httpx"
	"github.com/dorsone/gogram/internal/platform/mail"
	"github.com/dorsone/gogram/internal/platform/postgres"
	"github.com/dorsone/gogram/internal/platform/redis"
	"github.com/dorsone/gogram/internal/user"
)

type BuildInfo struct {
	Version   string
	BuildTime string
}

func Run(ctx context.Context, cfg *config.Config, log *slog.Logger, info BuildInfo) error {
	pool, err := postgres.Connect(ctx, cfg.DB.DSN())
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("connected to postgres")

	rdb, err := redis.Connect(ctx, cfg.Redis.Addr)
	if err != nil {
		return err
	}
	defer rdb.Close()
	log.Info("connected to redis")

	userRepository := user.NewRepository(db.New(pool))

	authHandler := auth.NewHandler(
		auth.NewService(otp.NewStore(rdb), mail.NewSMTP(cfg.Mail.SMTPAddr, cfg.Mail.From), userRepository),
		log,
	)

	userHandler := user.NewHandler(
		user.NewService(userRepository, otp.NewStore(rdb)),
		log,
	)

	chatRepository := chat.NewRepository(pool)
	chatHandler := chat.NewHandler(
		chat.NewService(chatRepository),
		log,
	)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health/ready", readyHandler(pool))
	mux.HandleFunc("GET /health/live", liveHandler)
	mux.HandleFunc("GET /version", versionHandler(info))

	mux.HandleFunc("POST /auth/email/start", authHandler.StartEmail)
	mux.HandleFunc("POST /auth/email/verify", authHandler.VerifyEmail)
	mux.HandleFunc("POST /auth/register", userHandler.Register)

	mux.HandleFunc("GET /users", userHandler.Search)
	mux.HandleFunc("GET /users/{username}", userHandler.GetByUsername)
	mux.HandleFunc("POST /chats/private", chatHandler.CreatePrivate)

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.App.Host, cfg.App.Port),
		Handler:           httpx.Logging(log)(httpx.Recover(log)(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server started", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("server stopped gracefully")
	return nil
}
