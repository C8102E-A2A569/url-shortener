package memory

import (
	"context"
	"sync"

	"url-shortener/internal/storage"
)

type Storage struct {
	mu     sync.RWMutex
	byCode map[string]string
	byURL  map[string]string
}

func New() *Storage {
	return &Storage{
		byCode: make(map[string]string),
		byURL:  make(map[string]string),
	}
}

func (s *Storage) Store(_ context.Context, shortCode, originalURL string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.byURL[originalURL]; ok {
		return existing, nil
	}

	if _, ok := s.byCode[shortCode]; ok {
		return "", storage.ErrConflict
	}

	s.byCode[shortCode] = originalURL
	s.byURL[originalURL] = shortCode
	return shortCode, nil
}

func (s *Storage) Get(_ context.Context, shortCode string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, ok := s.byCode[shortCode]
	if !ok {
		return "", storage.ErrNotFound
	}
	return url, nil
}

func (s *Storage) Ping(_ context.Context) error { return nil }
func (s *Storage) Close() error                 { return nil }
