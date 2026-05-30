package database

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context, connString string) (*DB, error) {
	parsedURL, err := url.Parse(connString)
	if err != nil {
		return nil, fmt.Errorf("invalid postgres URL: %w", err)
	}

	query := parsedURL.Query()
	query.Set("sslmode", "verify-full")
	parsedURL.RawQuery = query.Encode()

	poolConfig, err := pgxpool.ParseConfig(parsedURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to parse pool config: %w", err)
	}

	poolConfig.MaxConns = 20
	poolConfig.MinConns = 2
	poolConfig.MaxConnIdleTime = 15 * 60
	poolConfig.MaxConnLifetime = 60 * 60

	if parsedURL.Query().Get("sslmode") == "verify-full" {
		poolConfig.ConnConfig.TLSConfig = &tls.Config{
			InsecureSkipVerify: false,
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("postgres connection failed: %w", err)
	}

	return &DB{Pool: pool}, nil
}

func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}