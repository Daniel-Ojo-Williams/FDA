package db

import (
	"context"
	"time"

	"github.com/daniel-ojo-williams/FDA/backend/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(cfg *config.Config) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DATABASE_URL)
	if err != nil {
		return nil, err
	}

	poolConfig.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		if _, err := c.Exec(ctx, "SELECT 1"); err != nil {
			return err
		}
		return nil
	}

	poolConfig.MaxConns = 20
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour

	return pgxpool.NewWithConfig(context.Background(), poolConfig)
}
