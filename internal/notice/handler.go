package notice

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Handler struct{ repository *Repository }

func NewHandler(repository *Repository) *Handler { return &Handler{repository: repository} }

func RegisterRoutes(router chi.Router, handler *Handler, authenticate func(http.Handler) http.Handler, requireRoles func(...string) func(http.Handler) http.Handler) {
	adminOnly := requireRoles("ADMIN")
	canViewNotices := requireRoles("ADMIN", "TEACHER", "STUDENT")
	router.With(authenticate, adminOnly).Post("/api/v1/notices", handler.Create)
	router.With(authenticate, canViewNotices).Get("/api/v1/notices", handler.List)
	router.With(authenticate, canViewNotices).Get("/api/v1/notices/{id}", handler.Get)
}

func (handler *Handler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values input
	if err := decoder.Decode(&values); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be valid JSON")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}
	values.Title, values.Content = strings.TrimSpace(values.Title), strings.TrimSpace(values.Content)
	if values.Title == "" || len(values.Title) > 200 {
		writeError(w, http.StatusBadRequest, "title is required and must be at most 200 characters")
		return
	}
	if values.Content == "" || len(values.Content) > 20000 {
		writeError(w, http.StatusBadRequest, "content is required and must be at most 20000 characters")
		return
	}
	notice, err := handler.repository.Create(r.Context(), values)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create notice")
		return
	}
	writeData(w, http.StatusCreated, notice)
}

func (handler *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := pageAndLimit(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	notices, err := handler.repository.List(r.Context(), limit, (page-1)*limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list notices")
		return
	}
	writeData(w, http.StatusOK, map[string]any{"notices": notices, "page": page, "limit": limit})
}

func (handler *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "notice ID must be a positive integer")
		return
	}
	notice, err := handler.repository.Get(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "notice not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not get notice")
		return
	}
	writeData(w, http.StatusOK, notice)
}

func pageAndLimit(r *http.Request) (int, int, error) {
	page, err := parsePositiveQuery(r.URL.Query().Get("page"), 1)
	if err != nil {
		return 0, 0, fmt.Errorf("page must be a positive integer")
	}
	limit, err := parsePositiveQuery(r.URL.Query().Get("limit"), 20)
	if err != nil || limit > 100 {
		return 0, 0, fmt.Errorf("limit must be between 1 and 100")
	}
	if page > int(^uint(0)>>1)/limit {
		return 0, 0, fmt.Errorf("page is too large")
	}
	return page, limit, nil
}

func parsePositiveQuery(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, fmt.Errorf("value must be a positive integer")
	}
	return parsed, nil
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
