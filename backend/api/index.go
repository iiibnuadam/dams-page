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

	httpHandler(w, r)
}
