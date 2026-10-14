package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"school-management/internal/auth"
)

type Handler struct {
	repository *Repository
}

type badRequestError struct {
	message string
}

func (err badRequestError) Error() string { return err.message }

func invalidRequest(err error) error {
	return badRequestError{message: err.Error()}
}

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
	canViewStudents := requireRoles("ADMIN", "TEACHER")
	teacherOnly := requireRoles("TEACHER")
	studentOnly := requireRoles("STUDENT")

	router.With(authenticate, adminOnly).Post("/api/v1/students", handler.Create)
	router.With(authenticate, adminOnly).Get("/api/v1/student-accounts", handler.ListAvailableAccounts)
	router.With(authenticate, canViewStudents).Get("/api/v1/students", handler.List)
	router.With(authenticate, canViewStudents).Get("/api/v1/students/{id}", handler.Get)
	router.With(authenticate, adminOnly).Put("/api/v1/students/{id}", handler.Update)
	router.With(authenticate, adminOnly).Put("/api/v1/students/{id}/account", handler.LinkAccount)
	router.With(authenticate, adminOnly).Delete("/api/v1/students/{id}", handler.Delete)
	router.With(authenticate, teacherOnly).Get("/api/v1/teacher/classes/{classID}/students", handler.ListAssignedClass)
	router.With(authenticate, studentOnly).Get("/api/v1/dashboard/student", handler.Dashboard)
}

func (handler *Handler) ListAvailableAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := handler.repository.ListAvailableAccounts(r.Context())
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, map[string]any{"accounts": accounts})
}

func (handler *Handler) LinkAccount(w http.ResponseWriter, r *http.Request) {
	studentID, ok := studentIDFromRequest(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values linkAccountInput
	if err := decoder.Decode(&values); err != nil {
		writeStudentError(w, invalidRequest(fmt.Errorf("request body must be valid JSON")))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeStudentError(w, invalidRequest(fmt.Errorf("request body must contain one JSON object")))
		return
	}
	if values.UserID < 1 {
		writeStudentError(w, invalidRequest(fmt.Errorf("user_id must be a positive integer")))
		return
	}
	student, err := handler.repository.LinkAccount(r.Context(), studentID, values.UserID)
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, student)
}

func (handler *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeStudentError(w, invalidRequest(fmt.Errorf("authentication required")))
		return
	}
	dashboard, err := handler.repository.Dashboard(r.Context(), userID)
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, dashboard)
}

func (handler *Handler) Create(w http.ResponseWriter, r *http.Request) {
	values, ok := readAndValidateInput(w, r)
	if !ok {
		return
	}

	student, err := handler.repository.Create(r.Context(), values)
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusCreated, student)
}

func (handler *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, err := positiveQueryInt(r.URL.Query(), "page", 1)
	if err != nil {
		writeStudentError(w, invalidRequest(err))
		return
	}
	limit, err := positiveQueryInt(r.URL.Query(), "limit", 20)
	if err != nil || limit > 100 {
		writeStudentError(w, invalidRequest(fmt.Errorf("limit must be between 1 and 100")))
		return
	}
	maxInt := int(^uint(0) >> 1)
	if page > maxInt/limit {
		writeStudentError(w, invalidRequest(fmt.Errorf("page is too large")))
		return
	}

	var students []Student
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		students, err = handler.repository.ListForTeacher(r.Context(), claims.UserID, limit, (page-1)*limit)
	} else {
		students, err = handler.repository.List(r.Context(), limit, (page-1)*limit)
	}
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, map[string]any{
		"students": students,
		"page":     page,
		"limit":    limit,
	})
}

func (handler *Handler) ListAssignedClass(w http.ResponseWriter, r *http.Request) {
	classID, err := strconv.ParseInt(chi.URLParam(r, "classID"), 10, 64)
	if err != nil || classID < 1 {
		writeStudentError(w, invalidRequest(fmt.Errorf("class ID must be a positive integer")))
		return
	}
	page, err := positiveQueryInt(r.URL.Query(), "page", 1)
	if err != nil {
		writeStudentError(w, invalidRequest(err))
		return
	}
	limit, err := positiveQueryInt(r.URL.Query(), "limit", 20)
	if err != nil || limit > 100 {
		writeStudentError(w, invalidRequest(fmt.Errorf("limit must be between 1 and 100")))
		return
	}
	if page > int(^uint(0)>>1)/limit {
		writeStudentError(w, invalidRequest(fmt.Errorf("page is too large")))
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeStudentError(w, invalidRequest(fmt.Errorf("authentication required")))
		return
	}
	students, err := handler.repository.ListForAssignedClass(r.Context(), claims.UserID, classID, limit, (page-1)*limit)
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, map[string]any{"students": students, "page": page, "limit": limit})
}

func (handler *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := studentIDFromRequest(w, r)
	if !ok {
		return
	}
	var student Student
	var err error
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok && claims.Role == "TEACHER" {
		student, err = handler.repository.GetForTeacher(r.Context(), claims.UserID, id)
	} else {
		student, err = handler.repository.Get(r.Context(), id)
	}
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, student)
}

func (handler *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := studentIDFromRequest(w, r)
	if !ok {
		return
	}
	values, ok := readAndValidateInput(w, r)
	if !ok {
		return
	}
	student, err := handler.repository.Update(r.Context(), id, values)
	if err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, student)
}

func (handler *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := studentIDFromRequest(w, r)
	if !ok {
		return
	}
	if err := handler.repository.Delete(r.Context(), id); err != nil {
		writeStudentError(w, err)
		return
	}
	writeStudentData(w, http.StatusOK, map[string]string{"message": "student deleted"})
}

func readAndValidateInput(w http.ResponseWriter, r *http.Request) (input, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var values input
	if err := decoder.Decode(&values); err != nil {
		writeStudentError(w, invalidRequest(fmt.Errorf("request body must be valid JSON")))
		return input{}, false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeStudentError(w, invalidRequest(fmt.Errorf("request body must contain one JSON object")))
		return input{}, false
	}

	values.StudentID = strings.TrimSpace(values.StudentID)
	values.Name = strings.TrimSpace(values.Name)
	values.Email = strings.ToLower(strings.TrimSpace(values.Email))
	values.Phone = strings.TrimSpace(values.Phone)
	values.DateOfBirth = strings.TrimSpace(values.DateOfBirth)
	values.Gender = strings.TrimSpace(values.Gender)
	values.Address = strings.TrimSpace(values.Address)
	if err := validateInput(values); err != nil {
		writeStudentError(w, invalidRequest(err))
		return input{}, false
	}
	return values, true
}

func validateInput(values input) error {
	if values.StudentID == "" || len(values.StudentID) > 50 {
		return fmt.Errorf("student_id is required and must be at most 50 characters")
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
	if len(values.Gender) > 30 {
		return fmt.Errorf("gender must be at most 30 characters")
	}
	if len(values.DateOfBirth) > 0 {
		birthDate, err := time.Parse(time.DateOnly, values.DateOfBirth)
		if err != nil || birthDate.Format(time.DateOnly) != values.DateOfBirth {
			return fmt.Errorf("date_of_birth must use YYYY-MM-DD format")
		}
		if values.DateOfBirth > time.Now().UTC().Format(time.DateOnly) {
			return fmt.Errorf("date_of_birth cannot be in the future")
		}
	}
	if values.ClassID != nil && *values.ClassID < 1 {
		return fmt.Errorf("class_id must be a positive integer")
	}
	if len(values.Address) > 2000 {
		return fmt.Errorf("address must be at most 2000 characters")
	}
	return nil
}

func positiveQueryInt(query url.Values, name string, defaultValue int) (int, error) {
	value := query.Get(name)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return parsed, nil
}

func studentIDFromRequest(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeStudentError(w, invalidRequest(fmt.Errorf("student ID must be a positive integer")))
		return 0, false
	}
	return id, true
}

func writeStudentError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete student request"
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		status = http.StatusNotFound
		message = "student not found"
	case errors.Is(err, errConflict):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, errInvalidReference):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, errInvalidStudentAccount):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, errAccountConflict):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, errProfileNotLinked):
		status = http.StatusForbidden
		message = err.Error()
	case errors.Is(err, errClassNotAssigned):
		status = http.StatusForbidden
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

func writeStudentData(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}
