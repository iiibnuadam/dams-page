package handler

import (
	"net/http"

	"cv-landing-page-backend/internal/vercelhandler"
)

func AuthHandler(w http.ResponseWriter, r *http.Request) {
	vercelhandler.ServeParam(w, r, "/api/auth", "action")
}
