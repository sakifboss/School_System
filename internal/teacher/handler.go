package teacher

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	repository *Repository
}

type badRequestError struct {
	message string
}

func (err badRequestError) Error() string { return err.message }

func NewHandler(repository *Repository) *Handler {
	return &Handler{repository: repository}
}

func RegisterRoutes(
	router chi.Router,
	handler *Handler,
	authenticate func(http.Handler) http.Handler,
	requireRoles func(...string) func(http.Handler) http.Handler,
) {
	adminOnly := requireRoles("ADMIN")
	router.With(authenticate, adminOnly).Post("/api/v1/teachers", handler.Create)
	router.With(authenticate, adminOnly).Get("/api/v1/teachers", handler.List)
	router.With(authenticate, adminOnly).Get("/api/v1/teachers/{id}", handler.Get)
	router.With(authenticate, adminOnly).Put("/api/v1/teachers/{id}", handler.Update)
	router.With(authenticate, adminOnly).Delete("/api/v1/teachers/{id}", handler.Delete)
}

func (handler *Handler) Create(w http.ResponseWriter, r *http.Request) {
	values, ok := readAndValidateInput(w, r)
	if !ok {
		return
	}
	teacher, err := handler.repository.Create(r.Context(), values)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, teacher)
}

func (handler *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePageValue(r.URL.Query().Get("page"), 1)
	if err != nil {
		writeError(w, err)
		return
	}
	limit, err := parsePageValue(r.URL.Query().Get("limit"), 20)
	if err != nil || limit > 100 {
		writeError(w, badRequestError{message: "limit must be between 1 and 100"})
		return
	}
	maxInt := int(^uint(0) >> 1)
	if page > maxInt/limit {
		writeError(w, badRequestError{message: "page is too large"})
		return
	}
	teachers, err := handler.repository.List(r.Context(), limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"teachers": teachers, "page": page, "limit": limit})
}

func (handler *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	teacher, err := handler.repository.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, teacher)
}

func (handler *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	values, ok := readAndValidateInput(w, r)
	if !ok {
		return
	}
	teacher, err := handler.repository.Update(r.Context(), id, values)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, teacher)
}

func (handler *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	if err := handler.repository.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]string{"message": "teacher deleted"})
}

func readAndValidateInput(w http.ResponseWriter, r *http.Request) (input, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values input
	if err := decoder.Decode(&values); err != nil {
		writeError(w, badRequestError{message: "request body must be valid JSON"})
		return input{}, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, badRequestError{message: "request body must contain one JSON object"})
		return input{}, false
	}

	values.TeacherID = strings.TrimSpace(values.TeacherID)
	values.Name = strings.TrimSpace(values.Name)
	values.Email = strings.ToLower(strings.TrimSpace(values.Email))
	values.Phone = strings.TrimSpace(values.Phone)
	values.Subject = strings.TrimSpace(values.Subject)
	if err := validate(values); err != nil {
		writeError(w, badRequestError{message: err.Error()})
		return input{}, false
	}
	return values, true
}

func validate(values input) error {
	if values.TeacherID == "" || len(values.TeacherID) > 50 {
		return fmt.Errorf("teacher_id is required and must be at most 50 characters")
	}
	if values.Name == "" || len(values.Name) > 150 {
		return fmt.Errorf("name is required and must be at most 150 characters")
	}
	if len(values.Email) > 255 {
		return fmt.Errorf("email must be at most 255 characters")
	}
	parsedEmail, err := mail.ParseAddress(values.Email)
	if err != nil || parsedEmail.Address != values.Email {
		return fmt.Errorf("a valid email is required")
	}
	if len(values.Phone) > 30 {
		return fmt.Errorf("phone must be at most 30 characters")
	}
	if len(values.Subject) > 100 {
		return fmt.Errorf("subject must be at most 100 characters")
	}
	return nil
}

func parsePageValue(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	page, err := strconv.Atoi(value)
	if err != nil || page < 1 {
		return 0, badRequestError{message: "page and limit must be positive integers"}
	}
	return page, nil
}

func idFromRequest(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, badRequestError{message: "teacher ID must be a positive integer"})
		return 0, false
	}
	return id, true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete teacher request"
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		status = http.StatusNotFound
		message = "teacher not found"
	case errors.Is(err, errConflict):
		status = http.StatusConflict
		message = err.Error()
	default:
		var requestError badRequestError
		if errors.As(err, &requestError) {
			status = http.StatusBadRequest
			message = requestError.Error()
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": message}})
}

func writeData(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}
