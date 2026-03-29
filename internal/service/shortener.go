package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"

	"url-shortener/internal/storage"
)

const (
	Alphabet   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
	CodeLength = 10
	maxRetries = 10
)

var (
	ErrEmptyURL   = errors.New("url must not be empty")
	ErrInvalidURL = errors.New("url must be a valid http(s) address")
	ErrNotFound   = errors.New("short url not found")

	base = big.NewInt(int64(len(Alphabet)))
)

type Service struct {
	store storage.Storage
}

func New(store storage.Storage) *Service {
	return &Service{store: store}
}

func (s *Service) Shorten(ctx context.Context, rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", ErrEmptyURL
	}

	normalized, err := normalizeURL(rawURL)
	if err != nil {
		return "", ErrInvalidURL
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		code := generateCode(normalized, attempt)

		stored, err := s.store.Store(ctx, code, normalized)
		if err == nil {
			return stored, nil
		}
		if !errors.Is(err, storage.ErrConflict) {
			return "", fmt.Errorf("store url: %w", err)
		}
	}

	return "", fmt.Errorf("failed to generate unique code after %d attempts", maxRetries+1)
}

func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	orig, err := s.store.Get(ctx, code)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("resolve url: %w", err)
	}
	return orig, nil
}

// normalizeURL приводит URL к каноническому виду, чтобы
// один и тот же адрес всегда давал один и тот же короткий код.
func normalizeURL(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("unsupported scheme: %s", parsed.Scheme)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("empty host")
	}

	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)

	// Убираем порты по умолчанию: :80 для http, :443 для https.
	host := parsed.Hostname()
	port := parsed.Port()
	if (parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443") {
		parsed.Host = host
	}

	// Убираем trailing slash для корневого пути.
	if parsed.Path == "/" {
		parsed.Path = ""
	}

	parsed.Fragment = ""

	return parsed.String(), nil
}

func generateCode(rawURL string, attempt int) string {
	h := sha256.New()
	h.Write([]byte(rawURL))
	if attempt > 0 {
		h.Write([]byte{0, byte(attempt)})
	}

	n := new(big.Int).SetBytes(h.Sum(nil))
	buf := make([]byte, CodeLength)
	mod := new(big.Int)
	for i := range buf {
		n.DivMod(n, base, mod)
		buf[i] = Alphabet[mod.Int64()]
	}
	return string(buf)
}
