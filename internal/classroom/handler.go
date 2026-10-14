package classroom

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Handler struct{ repository *Repository }

type badRequestError struct{ message string }

type teacherAssignmentInput struct {
	TeacherID int64 `json:"teacher_id"`
}

func (err badRequestError) Error() string { return err.message }

func NewHandler(repository *Repository) *Handler { return &Handler{repository: repository} }

func RegisterRoutes(router chi.Router, handler *Handler, authenticate func(http.Handler) http.Handler, requireRoles func(...string) func(http.Handler) http.Handler) {
	adminOnly := requireRoles("ADMIN")
	authenticated := requireRoles("ADMIN", "TEACHER", "STUDENT")
	router.With(authenticate, adminOnly).Post("/api/v1/classes", handler.Create)
	router.With(authenticate, authenticated).Get("/api/v1/classes", handler.List)
	router.With(authenticate, authenticated).Get("/api/v1/classes/{id}", handler.Get)
	router.With(authenticate, adminOnly).Put("/api/v1/classes/{id}/teacher", handler.AssignTeacher)
	router.With(authenticate, adminOnly).Delete("/api/v1/classes/{id}/teacher", handler.UnassignTeacher)
	router.With(authenticate, adminOnly).Put("/api/v1/classes/{id}", handler.Update)
	router.With(authenticate, adminOnly).Delete("/api/v1/classes/{id}", handler.Delete)
}

func (handler *Handler) AssignTeacher(w http.ResponseWriter, r *http.Request) {
	classID, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values teacherAssignmentInput
	if err := decoder.Decode(&values); err != nil {
		writeError(w, badRequestError{message: "request body must be valid JSON"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, badRequestError{message: "request body must contain one JSON object"})
		return
	}
	if values.TeacherID < 1 {
		writeError(w, badRequestError{message: "teacher_id must be a positive integer"})
		return
	}
	class, err := handler.repository.AssignTeacher(r.Context(), classID, &values.TeacherID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, class)
}

func (handler *Handler) UnassignTeacher(w http.ResponseWriter, r *http.Request) {
	classID, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	class, err := handler.repository.AssignTeacher(r.Context(), classID, nil)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, class)
}

func (handler *Handler) Create(w http.ResponseWriter, r *http.Request) {
	values, ok := readInput(w, r)
	if !ok {
		return
	}
	class, err := handler.repository.Create(r.Context(), values)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, class)
}

func (handler *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, err := parsePositiveInt(r.URL.Query().Get("page"), 1)
	if err != nil {
		writeError(w, err)
		return
	}
	limit, err := parsePositiveInt(r.URL.Query().Get("limit"), 20)
	if err != nil || limit > 100 {
		writeError(w, badRequestError{message: "limit must be between 1 and 100"})
		return
	}
	if page > int(^uint(0)>>1)/limit {
		writeError(w, badRequestError{message: "page is too large"})
		return
	}
	classes, err := handler.repository.List(r.Context(), limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"classes": classes, "page": page, "limit": limit})
}

func (handler *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	class, err := handler.repository.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, class)
}

func (handler *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	values, ok := readInput(w, r)
	if !ok {
		return
	}
	class, err := handler.repository.Update(r.Context(), id, values)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, class)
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
	writeData(w, http.StatusOK, map[string]string{"message": "class deleted"})
}

func readInput(w http.ResponseWriter, r *http.Request) (input, bool) {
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
	values.Name = strings.TrimSpace(values.Name)
	values.Section = strings.TrimSpace(values.Section)
	if values.Name == "" || len(values.Name) > 80 {
		writeError(w, badRequestError{message: "name is required and must be at most 80 characters"})
		return input{}, false
	}
	if len(values.Section) > 30 {
		writeError(w, badRequestError{message: "section must be at most 30 characters"})
		return input{}, false
	}
	return values, true
}

func parsePositiveInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, badRequestError{message: "page and limit must be positive integers"}
	}
	return parsed, nil
}

func idFromRequest(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, badRequestError{message: "class ID must be a positive integer"})
		return 0, false
	}
	return id, true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete class request"
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		status, message = http.StatusNotFound, "class not found"
	case errors.Is(err, errConflict), errors.Is(err, errInUse):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, errInvalidTeacher):
		status, message = http.StatusBadRequest, err.Error()
	default:
		var requestError badRequestError
		if errors.As(err, &requestError) {
			status, message = http.StatusBadRequest, requestError.Error()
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
