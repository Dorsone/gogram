package postgres

import (
	"context"
	"fmt"
	"os"

	"github.com/dorsone/gogram/internal/config"
	"github.com/jackc/pgx/v5"
)

func Connect() {
	cfg, _ := config.Load()

	url := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		cfg.DB.Username, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name,
	)
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer func(conn *pgx.Conn, ctx context.Context) {
		_ = conn.Close(ctx)
	}(conn, context.Background())
}
