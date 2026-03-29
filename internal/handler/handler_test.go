package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"url-shortener/internal/service"
	"url-shortener/internal/storage/memory"
)

func newTestHandler() *Handler {
	store := memory.New()
	svc := service.New(store)
	return New(svc, "http://localhost:8080")
}

func TestShorten_Success(t *testing.T) {
	h := newTestHandler()
	body := `{"url":"https://example.com"}`

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp shortenResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !strings.HasPrefix(resp.ShortURL, "http://localhost:8080/") {
		t.Fatalf("unexpected short_url prefix: %s", resp.ShortURL)
	}
}

func TestShorten_EmptyURL(t *testing.T) {
	h := newTestHandler()
	body := `{"url":""}`

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestShorten_InvalidURL(t *testing.T) {
	h := newTestHandler()
	body := `{"url":"not-a-url"}`

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestShorten_InvalidJSON(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader("{broken"))
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestShorten_Idempotent(t *testing.T) {
	h := newTestHandler()
	body := `{"url":"https://example.com/idem"}`

	do := func() string {
		req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
		w := httptest.NewRecorder()
		h.Router().ServeHTTP(w, req)
		var resp shortenResponse
		json.NewDecoder(w.Body).Decode(&resp)
		return resp.ShortURL
	}

	url1 := do()
	url2 := do()
	if url1 != url2 {
		t.Fatalf("same URL should produce same short link: %s vs %s", url1, url2)
	}
}

func TestResolve_Success(t *testing.T) {
	h := newTestHandler()

	body := `{"url":"https://example.com/resolve-test"}`
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
	w := httptest.NewRecorder()
	h.Router().ServeHTTP(w, req)

	var created shortenResponse
	json.NewDecoder(w.Body).Decode(&created)
	code := strings.TrimPrefix(created.ShortURL, "http://localhost:8080/")

	req = httptest.NewRequest(http.MethodGet, "/"+code, nil)
	w = httptest.NewRecorder()
	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d: %s", w.Code, w.Body.String())
	}

	loc := w.Header().Get("Location")
	if loc != "https://example.com/resolve-test" {
		t.Fatalf("expected redirect to original URL, got Location: %s", loc)
	}
}

func TestResolve_NotFound(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/aaaaaaaaaa", nil)
	w := httptest.NewRecorder()
	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestResolve_InvalidCode(t *testing.T) {
	h := newTestHandler()

	cases := []string{"/short", "/way-too-long-code-here", "/bad!chars!"}
	for _, path := range cases {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.Router().ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("path=%s: expected 400, got %d", path, w.Code)
		}
	}
}

func TestShorten_ContentType(t *testing.T) {
	h := newTestHandler()
	body := `{"url":"https://example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	h.Router().ServeHTTP(w, req)

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %s", ct)
	}
}
