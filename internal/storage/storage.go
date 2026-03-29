package storage

import (
	"context"
	"errors"
)

var (
	ErrNotFound = errors.New("url not found")
	ErrConflict = errors.New("short code already taken by another url")
)

type Storage interface {
	Store(ctx context.Context, shortCode, originalURL string) (string, error)

	Get(ctx context.Context, shortCode string) (string, error)

	Ping(ctx context.Context) error
	Close() error
}
