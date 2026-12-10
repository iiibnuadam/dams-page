package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVercelRouting(t *testing.T) {
	t.Run("root via api/index rewrite", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index", nil)
		rec := httptest.NewRecorder()
		Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("expected text/html, got %q", ct)
		}
		if !strings.Contains(rec.Body.String(), "API Active") {
			t.Fatalf("expected status page HTML")
		}
	})

	t.Run("api health via path query rewrite", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index?path=health", nil)
		rec := httptest.NewRecorder()
		Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
			t.Fatalf("unexpected body: %s", rec.Body.String())
		}
	})

	t.Run("post auth login via path query rewrite", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/index?path=auth/login", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		Handler(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 validation error from login handler, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("cv templates preserves other query params", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index?path=cv/templates&lang=en", nil)
		rec := httptest.NewRecorder()
		Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"ats-clean"`) {
			t.Fatalf("unexpected body: %s", rec.Body.String())
		}
	})
}
