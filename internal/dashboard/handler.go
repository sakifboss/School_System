package dashboard

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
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
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": message}})
}

func writeData(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}
