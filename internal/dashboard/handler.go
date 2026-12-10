package dashboard

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"school-management/internal/httpx"
)

type Handler struct{ repository *Repository }

func NewHandler(repository *Repository) *Handler {
	return &Handler{repository: repository}
}

func RegisterRoutes(router chi.Router, handler *Handler, authenticate func(http.Handler) http.Handler, requireRoles func(...string) func(http.Handler) http.Handler) {
	router.With(authenticate, requireRoles("ADMIN")).Get("/api/v1/dashboard/admin", handler.AdminSummary)
}

func (handler *Handler) AdminSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := handler.repository.AdminSummary(r.Context())
	if err != nil {
		log.Printf("load admin dashboard: %v", err)
		writeError(w, http.StatusInternalServerError, "could not load admin dashboard")
		return
	}
	writeData(w, http.StatusOK, summary)
}

func writeError(w http.ResponseWriter, status int, message string) {
	httpx.WriteError(w, status, message)
}

func writeData(w http.ResponseWriter, status int, data any) {
	httpx.WriteData(w, status, data)
}
