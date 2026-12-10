package vercelhandler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServeFixedAndParam(t *testing.T) {
	t.Run("root status page", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/index", nil)
		rec := httptest.NewRecorder()
		ServeFixed(rec, req, "/")

		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "API Active") {
			t.Fatalf("expected 200 HTML status page, got %d", rec.Code)
		}
	})

	t.Run("health endpoint", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		rec := httptest.NewRecorder()
		ServeFixed(rec, req, "/api/health")

		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
			t.Fatalf("expected 200 ok JSON, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("auth login via Vercel query param", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/[action]?action=login", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		ServeParam(rec, req, "/api/auth", "action")

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 validation error from login handler, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("auth me via direct path", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		rec := httptest.NewRecorder()
		ServeParam(rec, req, "/api/auth", "action")

		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"authenticated":false`) {
			t.Fatalf("expected 200 unauthenticated JSON, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("cv templates preserves other query params", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/cv/[action]?action=templates&lang=en", nil)
		rec := httptest.NewRecorder()
		ServeParam(rec, req, "/api/cv", "action")

		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ats-clean"`) {
			t.Fatalf("expected 200 templates JSON, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("cms hero returns JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/cms/[section]?section=hero", nil)
		rec := httptest.NewRecorder()
		ServeParam(rec, req, "/api/cms", "section")

		if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("expected 200 JSON, got %d: %s", rec.Code, rec.Body.String())
		}
	})
}
