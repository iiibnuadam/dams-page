package handler

import (
	"net/http"

	"cv-landing-page-backend/internal/vercelhandler"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	vercelhandler.ServeFixed(w, r, "/")
}
