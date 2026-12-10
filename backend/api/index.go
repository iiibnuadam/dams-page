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

	q := r.URL.Query()
	if apiPath := q.Get("path"); apiPath != "" {
		q.Del("path")
		apiPath = strings.TrimLeft(apiPath, "/")
		if !strings.HasPrefix(apiPath, "api/") && apiPath != "api" {
			apiPath = "api/" + apiPath
		}
		r.URL.Path = "/" + apiPath
		r.URL.RawQuery = q.Encode()
	} else {
		trimmed := strings.TrimLeft(r.URL.Path, "/")
		if trimmed == "" || trimmed == "api/index" || trimmed == "api/index.go" {
			r.URL.Path = "/"
		} else if !strings.HasPrefix(r.URL.Path, "/") {
			r.URL.Path = "/" + r.URL.Path
		}
	}

	r.URL.RawPath = ""
	r.RequestURI = r.URL.RequestURI()

	httpHandler(w, r)
}
