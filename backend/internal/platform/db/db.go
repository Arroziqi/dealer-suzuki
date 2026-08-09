package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool adalah wrapper pgx connection pool.
type Pool struct {
	*pgxpool.Pool
}

// New membuka koneksi database. URL kosong menghasilkan nil pool
// (untuk dev/unit test tanpa database).
func New(ctx context.Context, url string) (*Pool, error) {
	if url == "" {
		return nil, nil
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return &Pool{Pool: pool}, nil
}
