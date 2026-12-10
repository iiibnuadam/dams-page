package vercelhandler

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

func getHandler() http.HandlerFunc {
	once.Do(func() {
		cfg := config.Load()
		fiberApp := app.New(cfg)
		httpHandler = adaptor.FiberApp(fiberApp)
	})
	return httpHandler
}

// ServeFixed dispatches a request to an exact Fiber route path (e.g. "/", "/api/health").
func ServeFixed(w http.ResponseWriter, r *http.Request, exactPath string) {
	r.URL.Path = exactPath
	r.URL.RawPath = ""
	r.RequestURI = r.URL.RequestURI()
	getHandler()(w, r)
}

// ServeParam dispatches a Vercel dynamic route (e.g. api/auth/[action].go)
// to the corresponding Fiber route (e.g. /api/auth/login), preserving all other query params.
func ServeParam(w http.ResponseWriter, r *http.Request, prefix, paramName string) {
	q := r.URL.Query()
	val := strings.Trim(q.Get(paramName), "/")
	if val != "" {
		q.Del(paramName)
		r.URL.Path = prefix + "/" + val
		r.URL.RawQuery = q.Encode()
	} else if !strings.HasPrefix(r.URL.Path, prefix+"/") {
		r.URL.Path = prefix
	}

	r.URL.RawPath = ""
	r.RequestURI = r.URL.RequestURI()
	getHandler()(w, r)
}
