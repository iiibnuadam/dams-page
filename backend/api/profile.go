package handler

import (
	"net/http"

	"cv-landing-page-backend/internal/vercelhandler"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	vercelhandler.ServeFixed(w, r, "/api/profile")
}
