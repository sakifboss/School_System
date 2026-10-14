package result

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"school-management/internal/auth"
)

type Handler struct {
	repository *Repository
	database   *pgxpool.Pool
}

type badRequestError struct{ message string }

func (err badRequestError) Error() string { return err.message }

type updateRequest struct {
	Marks float64 `json:"marks"`
}

func NewHandler(repository *Repository, database *pgxpool.Pool) *Handler {
	return &Handler{repository: repository, database: database}
}

func RegisterRoutes(router chi.Router, handler *Handler, authenticate func(http.Handler) http.Handler, requireRoles func(...string) func(http.Handler) http.Handler) {
	canEnterResults := requireRoles("ADMIN", "TEACHER")
	router.With(authenticate, canEnterResults).Post("/api/v1/results", handler.Create)
	router.With(authenticate).Get("/api/v1/results/student/{studentID}", handler.ListForStudent)
	router.With(authenticate, canEnterResults).Get("/api/v1/results/exam/{examID}", handler.ListForExam)
	router.With(authenticate, canEnterResults).Put("/api/v1/results/{id}", handler.UpdateMarks)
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
	if values.StudentID < 1 || values.ExamID < 1 || values.SubjectID < 1 {
		writeError(w, badRequestError{message: "student_id, exam_id, and subject_id must be positive integers"})
		return
	}
	grade, err := CalculateGrade(values.Marks)
	if err != nil {
		writeError(w, badRequestError{message: err.Error()})
		return
	}
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		var assigned bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (
				SELECT 1 FROM students s
				JOIN exams e ON e.id = $2 AND e.class_id = s.class_id
				JOIN classes c ON c.id = e.class_id
				JOIN teachers t ON t.id = c.teacher_id
				WHERE s.id = $1 AND t.user_id = $3
			)
		`, values.StudentID, values.ExamID, claims.UserID).Scan(&assigned)
		if err != nil {
			writeError(w, err)
			return
		}
		if !assigned {
			writeError(w, errForbidden)
			return
		}
	}
	result, err := handler.repository.Create(r.Context(), values, grade)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, result)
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
	results, err := handler.repository.ListForStudent(r.Context(), studentID, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"results": results, "page": page, "limit": limit})
}

func (handler *Handler) ListForExam(w http.ResponseWriter, r *http.Request) {
	examID, ok := pathID(w, r, "examID", "exam ID")
	if !ok {
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, errUnauthorized)
		return
	}
	if claims.Role == "TEACHER" {
		var isAssignedExam bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (
				SELECT 1 FROM exams e
				JOIN classes c ON c.id = e.class_id
				JOIN teachers t ON t.id = c.teacher_id
				WHERE e.id = $1 AND t.user_id = $2
			)
		`, examID, claims.UserID).Scan(&isAssignedExam)
		if err != nil {
			writeError(w, err)
			return
		}
		if !isAssignedExam {
			writeError(w, errForbidden)
			return
		}
	}
	page, limit, ok := pagination(w, r)
	if !ok {
		return
	}
	results, err := handler.repository.ListForExam(r.Context(), examID, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"results": results, "page": page, "limit": limit})
}

func (handler *Handler) UpdateMarks(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id", "result ID")
	if !ok {
		return
	}
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		var isAssignedResult bool
		err := handler.database.QueryRow(r.Context(), `
			SELECT EXISTS (
				SELECT 1 FROM results r
				JOIN exams e ON e.id = r.exam_id
			JOIN classes c ON c.id = e.class_id
			JOIN teachers t ON t.id = c.teacher_id
			WHERE r.id = $1 AND t.user_id = $2
			)
		`, id, claims.UserID).Scan(&isAssignedResult)
		if err != nil {
			writeError(w, err)
			return
		}
		if !isAssignedResult {
			writeError(w, errForbidden)
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values updateRequest
	if err := decoder.Decode(&values); err != nil {
		writeError(w, badRequestError{message: "request body must be valid JSON"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, badRequestError{message: "request body must contain one JSON object"})
		return
	}
	grade, err := CalculateGrade(values.Marks)
	if err != nil {
		writeError(w, badRequestError{message: err.Error()})
		return
	}
	result, err := handler.repository.UpdateMarks(r.Context(), id, values.Marks, grade)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, result)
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

func pathID(w http.ResponseWriter, r *http.Request, parameter, label string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, parameter), 10, 64)
	if err != nil || id < 1 {
		writeError(w, badRequestError{message: label + " must be a positive integer"})
		return 0, false
	}
	return id, true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete result request"
	switch {
	case errors.Is(err, errUnauthorized):
		status, message = http.StatusUnauthorized, "authentication required"
	case errors.Is(err, errForbidden):
		status, message = http.StatusForbidden, "you do not have permission to access results for this class"
	case errors.Is(err, pgx.ErrNoRows):
		status, message = http.StatusNotFound, "result not found"
	case errors.Is(err, errInvalidAssociation):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, errDuplicate):
		status, message = http.StatusConflict, err.Error()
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
	errUnauthorized = errors.New("unauthorized")
	errForbidden    = errors.New("forbidden")
)
