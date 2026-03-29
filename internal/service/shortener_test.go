package service

import (
	"context"
	"errors"
	"testing"

	"url-shortener/internal/storage/memory"
)

func TestGenerateCode_Deterministic(t *testing.T) {
	a := generateCode("https://example.com", 0)
	b := generateCode("https://example.com", 0)
	if a != b {
		t.Fatalf("expected deterministic output, got %s and %s", a, b)
	}
}

func TestGenerateCode_Length(t *testing.T) {
	code := generateCode("https://example.com", 0)
	if len(code) != CodeLength {
		t.Fatalf("expected length %d, got %d", CodeLength, len(code))
	}
}

func TestGenerateCode_ValidChars(t *testing.T) {
	urls := []string{
		"https://example.com",
		"https://google.com/search?q=hello+world",
		"http://localhost:8080/test",
		"https://ru.wikipedia.org/wiki/Go_(язык_программирования)",
	}
	for _, u := range urls {
		for attempt := 0; attempt < 5; attempt++ {
			code := generateCode(u, attempt)
			for i, c := range code {
				if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
					t.Fatalf("url=%q attempt=%d: invalid char %q at pos %d", u, attempt, c, i)
				}
			}
		}
	}
}

func TestGenerateCode_DifferentAttempts(t *testing.T) {
	a := generateCode("https://example.com", 0)
	b := generateCode("https://example.com", 1)
	if a == b {
		t.Fatal("different attempts should produce different codes")
	}
}

func TestShorten_Valid(t *testing.T) {
	svc := New(memory.New())
	code, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(code) != CodeLength {
		t.Fatalf("expected code of length %d, got %d", CodeLength, len(code))
	}
}

func TestShorten_EmptyURL(t *testing.T) {
	svc := New(memory.New())
	_, err := svc.Shorten(context.Background(), "")
	if !errors.Is(err, ErrEmptyURL) {
		t.Fatalf("expected ErrEmptyURL, got %v", err)
	}
}

func TestShorten_InvalidURL(t *testing.T) {
	svc := New(memory.New())

	cases := []string{
		"not-a-url",
		"ftp://files.example.com/data",
		"://missing-scheme",
		"http://",
	}
	for _, tc := range cases {
		_, err := svc.Shorten(context.Background(), tc)
		if !errors.Is(err, ErrInvalidURL) {
			t.Fatalf("url=%q: expected ErrInvalidURL, got %v", tc, err)
		}
	}
}

func TestShorten_Idempotent(t *testing.T) {
	svc := New(memory.New())
	ctx := context.Background()

	code1, err := svc.Shorten(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("first shorten: %v", err)
	}

	code2, err := svc.Shorten(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("second shorten: %v", err)
	}

	if code1 != code2 {
		t.Fatalf("same URL should return same code: got %s and %s", code1, code2)
	}
}

func TestShorten_DifferentURLs(t *testing.T) {
	svc := New(memory.New())
	ctx := context.Background()

	code1, _ := svc.Shorten(ctx, "https://example.com/page1")
	code2, _ := svc.Shorten(ctx, "https://example.com/page2")

	if code1 == code2 {
		t.Fatal("different URLs should (very likely) have different codes")
	}
}

func TestShorten_TrimsWhitespace(t *testing.T) {
	svc := New(memory.New())
	ctx := context.Background()

	code1, _ := svc.Shorten(ctx, "  https://example.com  ")
	code2, _ := svc.Shorten(ctx, "https://example.com")

	if code1 != code2 {
		t.Fatalf("whitespace-trimmed URLs should match: got %s and %s", code1, code2)
	}
}

func TestShorten_NormalizesURL(t *testing.T) {
	svc := New(memory.New())
	ctx := context.Background()

	variants := []string{
		"https://Example.COM/path",
		"https://example.com/path",
		"HTTPS://EXAMPLE.COM/path",
	}

	code0, err := svc.Shorten(ctx, variants[0])
	if err != nil {
		t.Fatalf("shorten %q: %v", variants[0], err)
	}

	for _, v := range variants[1:] {
		code, err := svc.Shorten(ctx, v)
		if err != nil {
			t.Fatalf("shorten %q: %v", v, err)
		}
		if code != code0 {
			t.Fatalf("expected same code for %q and %q, got %s and %s", variants[0], v, code0, code)
		}
	}
}

func TestShorten_NormalizesTrailingSlash(t *testing.T) {
	svc := New(memory.New())
	ctx := context.Background()

	code1, _ := svc.Shorten(ctx, "https://example.com/")
	code2, _ := svc.Shorten(ctx, "https://example.com")

	if code1 != code2 {
		t.Fatalf("trailing slash should not matter: got %s and %s", code1, code2)
	}
}

func TestResolve_Existing(t *testing.T) {
	svc := New(memory.New())
	ctx := context.Background()

	code, _ := svc.Shorten(ctx, "https://example.com")
	url, err := svc.Resolve(ctx, code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if url != "https://example.com" {
		t.Fatalf("expected https://example.com, got %s", url)
	}
}

func TestResolve_NotFound(t *testing.T) {
	svc := New(memory.New())
	_, err := svc.Resolve(context.Background(), "zzzzzzzzzz")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
