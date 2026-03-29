package memory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"url-shortener/internal/storage"
)

func TestStore_NewEntry(t *testing.T) {
	s := New()
	code, err := s.Store(context.Background(), "aaaaaaaaaa", "https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != "aaaaaaaaaa" {
		t.Fatalf("expected code aaaaaaaaaa, got %s", code)
	}
}

func TestStore_DuplicateURL(t *testing.T) {
	s := New()
	ctx := context.Background()

	code1, err := s.Store(ctx, "aaaaaaaaaa", "https://example.com")
	if err != nil {
		t.Fatalf("first store: %v", err)
	}

	code2, err := s.Store(ctx, "bbbbbbbbbb", "https://example.com")
	if err != nil {
		t.Fatalf("second store: %v", err)
	}

	if code1 != code2 {
		t.Fatalf("expected same code for same URL, got %s and %s", code1, code2)
	}
}

func TestStore_CodeConflict(t *testing.T) {
	s := New()
	ctx := context.Background()

	_, err := s.Store(ctx, "aaaaaaaaaa", "https://example.com")
	if err != nil {
		t.Fatalf("first store: %v", err)
	}

	_, err = s.Store(ctx, "aaaaaaaaaa", "https://other.com")
	if !errors.Is(err, storage.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestGet_Existing(t *testing.T) {
	s := New()
	ctx := context.Background()

	_, _ = s.Store(ctx, "aaaaaaaaaa", "https://example.com")

	url, err := s.Get(ctx, "aaaaaaaaaa")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if url != "https://example.com" {
		t.Fatalf("expected https://example.com, got %s", url)
	}
}

func TestGet_NotFound(t *testing.T) {
	s := New()

	_, err := s.Get(context.Background(), "zzzzzzzzzz")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestStore_ConcurrentSameURL(t *testing.T) {
	s := New()
	ctx := context.Background()
	const goroutines = 100
	const url = "https://example.com/concurrent"

	var wg sync.WaitGroup
	codes := make([]string, goroutines)
	errs := make([]error, goroutines)

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()
			codes[i], errs[i] = s.Store(ctx, "concurrent_", url)
		}(i)
	}
	wg.Wait()

	var successCode string
	for i := 0; i < goroutines; i++ {
		if errs[i] != nil {
			t.Fatalf("goroutine %d: unexpected error: %v", i, errs[i])
		}
		if successCode == "" {
			successCode = codes[i]
		}
		if codes[i] != successCode {
			t.Fatalf("goroutine %d: got code %s, expected %s", i, codes[i], successCode)
		}
	}
}

func TestStore_ConcurrentDifferentURLs(t *testing.T) {
	s := New()
	ctx := context.Background()
	const goroutines = 100

	var wg sync.WaitGroup
	errs := make([]error, goroutines)

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()
			code := "code" + string(rune('A'+i%26)) + string(rune('a'+i/26)) + "____"
			url := "https://example.com/" + code
			_, errs[i] = s.Store(ctx, code, url)
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d: unexpected error: %v", i, err)
		}
	}
}
