package handler

import (
	"net/http"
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

	if r.URL.Path == "/api/index" || r.URL.Path == "/api/index.go" {
		r.URL.Path = "/"
	}

	// Required by Fiber/fasthttp adaptor on Vercel so it routes using r.URL instead of internal destination
	r.RequestURI = r.URL.String()

	httpHandler(w, r)
}
