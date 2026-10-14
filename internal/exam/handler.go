package exam

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"school-management/internal/auth"
)

type Handler struct{ repository *Repository }

type badRequestError struct{ message string }

func (err badRequestError) Error() string { return err.message }

func NewHandler(repository *Repository) *Handler { return &Handler{repository: repository} }

func RegisterRoutes(router chi.Router, handler *Handler, authenticate func(http.Handler) http.Handler, requireRoles func(...string) func(http.Handler) http.Handler) {
	canCreateExams := requireRoles("ADMIN", "TEACHER")
	anyRole := requireRoles("ADMIN", "TEACHER", "STUDENT")
	router.With(authenticate, canCreateExams).Post("/api/v1/exams", handler.Create)
	router.With(authenticate, anyRole).Get("/api/v1/exams", handler.List)
	router.With(authenticate, anyRole).Get("/api/v1/exams/{id}", handler.Get)
}

func (handler *Handler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values input
	if err := decoder.Decode(&values); err != nil {
		writeError(w, badRequestError{message: "request body must be valid JSON"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, badRequestError{message: "request body must contain one JSON object"})
		return
	}
	values.Name = strings.TrimSpace(values.Name)
	values.ExamDate = strings.TrimSpace(values.ExamDate)
	if values.Name == "" || len(values.Name) > 120 {
		writeError(w, badRequestError{message: "name is required and must be at most 120 characters"})
		return
	}
	if values.ClassID < 1 {
		writeError(w, badRequestError{message: "class_id must be a positive integer"})
		return
	}
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		assigned, err := handler.repository.TeacherHasClass(r.Context(), claims.UserID, values.ClassID)
		if err != nil {
			writeError(w, err)
			return
		}
		if !assigned {
			writeError(w, errForbidden)
			return
		}
	}
	date, err := time.Parse(time.DateOnly, values.ExamDate)
	if err != nil || date.Format(time.DateOnly) != values.ExamDate {
		writeError(w, badRequestError{message: "exam_date must use YYYY-MM-DD format"})
		return
	}

	exam, err := handler.repository.Create(r.Context(), values, date)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, exam)
}

func (handler *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, ok := pagination(w, r)
	if !ok {
		return
	}
	var exams []Exam
	var err error
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		exams, err = handler.repository.ListForTeacher(r.Context(), claims.UserID, limit, (page-1)*limit)
	} else {
		exams, err = handler.repository.List(r.Context(), limit, (page-1)*limit)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"exams": exams, "page": page, "limit": limit})
}

func (handler *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	var exam Exam
	var err error
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		exam, err = handler.repository.GetForTeacher(r.Context(), claims.UserID, id)
	} else {
		exam, err = handler.repository.Get(r.Context(), id)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, exam)
}

func pagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	page, err := parsePositiveInt(r.URL.Query().Get("page"), 1)
	if err != nil {
		writeError(w, err)
		return 0, 0, false
	}
	limit, err := parsePositiveInt(r.URL.Query().Get("limit"), 20)
	if err != nil || limit > 100 {
		writeError(w, badRequestError{message: "limit must be between 1 and 100"})
		return 0, 0, false
	}
	if page > int(^uint(0)>>1)/limit {
		writeError(w, badRequestError{message: "page is too large"})
		return 0, 0, false
	}
	return page, limit, true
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
		writeError(w, badRequestError{message: "exam ID must be a positive integer"})
		return 0, false
	}
	return id, true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete exam request"
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		status, message = http.StatusNotFound, "exam not found"
	case errors.Is(err, errInvalidClass):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, errForbidden):
		status, message = http.StatusForbidden, "you do not have permission to create exams for this class"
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
