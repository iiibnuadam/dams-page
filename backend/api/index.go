package handler

import (
	"net/http"
	"strings"
	"sync"

	"cv-landing-page-backend/internal/app"
	"cv-landing-page-backend/internal/config"

	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

var (
	once        sync.Once
	httpHandler http.HandlerFunc
)

// Handler is the Vercel Go Serverless Function entrypoint.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		cfg := config.Load()
		fiberApp := app.New(cfg)
		httpHandler = adaptor.FiberApp(fiberApp)
	})

	// Restore original request path from Vercel rewrite (?__path=/:path*)
	q := r.URL.Query()
	if origPath := q.Get("__path"); origPath != "" {
		q.Del("__path")
		for strings.HasPrefix(origPath, "//") {
			origPath = origPath[1:]
		}
		if !strings.HasPrefix(origPath, "/") {
			origPath = "/" + origPath
		}
		r.URL.Path = origPath
		r.URL.RawPath = ""
		r.URL.RawQuery = q.Encode()
		r.RequestURI = r.URL.RequestURI()
	} else if r.URL.Path == "/api/index" {
		r.URL.Path = "/"
		r.RequestURI = r.URL.RequestURI()
	}

	httpHandler(w, r)
}
