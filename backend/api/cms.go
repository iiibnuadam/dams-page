package handler

import (
	"net/http"

	"cv-landing-page-backend/internal/vercelhandler"
)

func CMSHandler(w http.ResponseWriter, r *http.Request) {
	vercelhandler.ServeParam(w, r, "/api/cms", "section")
}
