package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"url-shortener/internal/storage"
)

type Storage struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*Storage, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return &Storage{pool: pool}, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS urls (
			short_code   VARCHAR(10) PRIMARY KEY,
			original_url TEXT NOT NULL UNIQUE,
			created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`)
	return err
}

func (s *Storage) Store(ctx context.Context, shortCode, originalURL string) (string, error) {
	const query = `
		WITH ins AS (
			INSERT INTO urls (short_code, original_url)
			VALUES ($1, $2)
			ON CONFLICT (original_url) DO NOTHING
			RETURNING short_code
		)
		SELECT short_code FROM ins
		UNION ALL
		SELECT short_code FROM urls WHERE original_url = $2
		LIMIT 1`

	var code string
	err := s.pool.QueryRow(ctx, query, shortCode, originalURL).Scan(&code)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", storage.ErrConflict
		}
		return "", fmt.Errorf("store url: %w", err)
	}
	return code, nil
}

func (s *Storage) Get(ctx context.Context, shortCode string) (string, error) {
	var url string
	err := s.pool.QueryRow(ctx,
		"SELECT original_url FROM urls WHERE short_code = $1", shortCode,
	).Scan(&url)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", storage.ErrNotFound
		}
		return "", fmt.Errorf("get url: %w", err)
	}
	return url, nil
}

func (s *Storage) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Storage) Close() error {
	s.pool.Close()
	return nil
}
