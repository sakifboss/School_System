package attendance

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"school-management/internal/auth"
)

type Handler struct {
	repository *Repository
	database   *pgxpool.Pool
}

type badRequestError struct{ message string }

func (err badRequestError) Error() string { return err.message }

func NewHandler(repository *Repository, database *pgxpool.Pool) *Handler {
	return &Handler{repository: repository, database: database}
}

func RegisterRoutes(router chi.Router, handler *Handler, authenticate func(http.Handler) http.Handler, requireRoles func(...string) func(http.Handler) http.Handler) {
	canMarkAttendance := requireRoles("ADMIN", "TEACHER")
	canViewClassAttendance := requireRoles("ADMIN", "TEACHER")
	router.With(authenticate, canMarkAttendance).Post("/api/v1/attendance", handler.Mark)
	router.With(authenticate).Get("/api/v1/attendance/student/{studentID}", handler.ListForStudent)
	router.With(authenticate, canViewClassAttendance).Get("/api/v1/attendance/class/{classID}", handler.ListForClass)
}

func (handler *Handler) Mark(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request markRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(w, badRequestError{message: "request body must be valid JSON"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, badRequestError{message: "request body must contain one JSON object"})
		return
	}
	if request.StudentID < 1 {
		writeError(w, badRequestError{message: "student_id must be a positive integer"})
		return
	}
	date, err := parseDate(request.Date)
	if err != nil {
		writeError(w, err)
		return
	}
	request.Status = strings.ToUpper(strings.TrimSpace(request.Status))
	if request.Status != "PRESENT" && request.Status != "ABSENT" {
		writeError(w, badRequestError{message: "status must be PRESENT or ABSENT"})
		return
	}
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		var assigned bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (
				SELECT 1 FROM students s
				JOIN classes c ON c.id = s.class_id
				JOIN teachers t ON t.id = c.teacher_id
				WHERE s.id = $1 AND t.user_id = $2
			)
		`, request.StudentID, claims.UserID).Scan(&assigned)
		if err != nil {
			writeError(w, err)
			return
		}
		if !assigned {
			writeError(w, errForbidden)
			return
		}
	}

	record, err := handler.repository.Mark(r.Context(), request, date)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, record)
}

func (handler *Handler) ListForStudent(w http.ResponseWriter, r *http.Request) {
	studentID, ok := pathID(w, r, "studentID", "student ID")
	if !ok {
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, errUnauthorized)
		return
	}
	if claims.Role == "STUDENT" {
		var isOwnProfile bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (SELECT 1 FROM students WHERE id = $1 AND user_id = $2)
		`, studentID, claims.UserID).Scan(&isOwnProfile)
		if err != nil {
			writeError(w, err)
			return
		}
		if !isOwnProfile {
			writeError(w, errForbidden)
			return
		}
	} else if claims.Role == "TEACHER" {
		var isAssignedStudent bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (
				SELECT 1 FROM students s
				JOIN classes c ON c.id = s.class_id
				JOIN teachers t ON t.id = c.teacher_id
				WHERE s.id = $1 AND t.user_id = $2
			)
		`, studentID, claims.UserID).Scan(&isAssignedStudent)
		if err != nil {
			writeError(w, err)
			return
		}
		if !isAssignedStudent {
			writeError(w, errForbidden)
			return
		}
	} else if claims.Role != "ADMIN" {
		writeError(w, errForbidden)
		return
	}

	page, limit, ok := pagination(w, r)
	if !ok {
		return
	}
	records, err := handler.repository.ListForStudent(r.Context(), studentID, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"attendance": records, "page": page, "limit": limit})
}

func (handler *Handler) ListForClass(w http.ResponseWriter, r *http.Request) {
	classID, ok := pathID(w, r, "classID", "class ID")
	if !ok {
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, errUnauthorized)
		return
	}
	if claims.Role == "TEACHER" {
		var isAssignedClass bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (
				SELECT 1 FROM classes c
				JOIN teachers t ON t.id = c.teacher_id
				WHERE c.id = $1 AND t.user_id = $2
			)
		`, classID, claims.UserID).Scan(&isAssignedClass)
		if err != nil {
			writeError(w, err)
			return
		}
		if !isAssignedClass {
			writeError(w, errForbidden)
			return
		}
	}
	dateText := r.URL.Query().Get("date")
	date, err := parseDate(dateText)
	if err != nil {
		writeError(w, err)
		return
	}
	page, limit, ok := pagination(w, r)
	if !ok {
		return
	}
	records, err := handler.repository.ListForClass(r.Context(), classID, date, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"class_id": classID, "date": dateText, "attendance": records, "page": page, "limit": limit})
}

func parseDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, badRequestError{message: "date is required in YYYY-MM-DD format"}
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Format(time.DateOnly) != value {
		return time.Time{}, badRequestError{message: "date must use YYYY-MM-DD format"}
	}
	if value > time.Now().Format(time.DateOnly) {
		return time.Time{}, badRequestError{message: "date cannot be in the future"}
	}
	return date, nil
}

func pathID(w http.ResponseWriter, r *http.Request, parameter, label string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, parameter), 10, 64)
	if err != nil || id < 1 {
		writeError(w, badRequestError{message: label + " must be a positive integer"})
		return 0, false
	}
	return id, true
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

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete attendance request"
	switch {
	case errors.Is(err, errForbidden):
		status, message = http.StatusForbidden, "you do not have permission to access this attendance record"
	case errors.Is(err, errUnauthorized):
		status, message = http.StatusUnauthorized, "authentication required"
	case errors.Is(err, errDuplicate):
		status, message = http.StatusConflict, err.Error()
	case errors.Is(err, errInvalidStudent):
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

var (
	errForbidden    = errors.New("forbidden")
	errUnauthorized = errors.New("unauthorized")
)
