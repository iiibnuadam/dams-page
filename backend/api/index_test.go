package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVercelRewriteRouting(t *testing.T) {
	t.Run("root status page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index?__path=/", nil)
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

	t.Run("api health via rewrite", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index?__path=/api/health", nil)
		rec := httptest.NewRecorder()
		Handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
			t.Fatalf("unexpected body: %s", rec.Body.String())
		}
	})

	t.Run("cv templates preserves query params", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index?__path=/api/cv/templates&lang=en", nil)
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
