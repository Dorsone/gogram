package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"time"
)

type Config struct {
	DB        DB
	App       App
	Redis     Redis
	Mail      Mail
	JWTSecret string
}

type Redis struct {
	Addr string
}

type Mail struct {
	SMTPAddr string
	From     string
}

type App struct {
	Name            string
	Port            string
	Host            string
	ShutdownTimeout time.Duration
	LogLevel        slog.Level
}

type DB struct {
	Name     string
	Host     string
	Port     string
	Password string
	Username string
}

func (d DB) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.Username, d.Password),
		Host:     net.JoinHostPort(d.Host, d.Port),
		Path:     "/" + d.Name,
		RawQuery: "sslmode=disable",
	}

	return u.String()
}

func Load() (*Config, error) {
	var errs []error
	var level slog.Level
	if err := level.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		errs = append(errs, fmt.Errorf("invalid LOG_LEVEL: %w", err))
	}

	timeout, err := time.ParseDuration(getEnv("APP_SHUTDOWN_TIMEOUT", "30s"))
	if err != nil {
		errs = append(errs, fmt.Errorf("invalid APP_SHUTDOWN_TIMEOUT: %w", err))
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return &Config{
		DB: DB{
			Name:     getEnv("DB_NAME", "postgres"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Password: getEnv("DB_PASSWORD", "password"),
			Username: getEnv("DB_USERNAME", "user"),
		},
		App: App{
			Name:            getEnv("APP_NAME", "GoGram"),
			Port:            getEnv("APP_PORT", "8080"),
			Host:            getEnv("APP_HOST", "localhost"),
			LogLevel:        level,
			ShutdownTimeout: timeout,
		},
		Redis: Redis{
			Addr: getEnv("REDIS_ADDR", "localhost:6379"),
		},
		Mail: Mail{
			SMTPAddr: getEnv("SMTP_ADDR", "localhost:1025"),
			From:     getEnv("MAIL_FROM", "no-reply@gogram.local"),
		},

		JWTSecret: getEnv("JWT_SECRET", ""),
	}, nil

}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}

	return fallback
}
