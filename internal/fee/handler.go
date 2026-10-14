package fee

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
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
	adminOnly := requireRoles("ADMIN")
	studentOnly := requireRoles("STUDENT")
	router.With(authenticate, adminOnly).Post("/api/v1/fees", handler.Create)
	router.With(authenticate, adminOnly).Get("/api/v1/fees", handler.List)
	router.With(authenticate, adminOnly).Get("/api/v1/fees/{id}", handler.Get)
	router.With(authenticate, adminOnly).Put("/api/v1/fees/{id}", handler.UpdateStatus)
	router.With(authenticate, studentOnly).Get("/api/v1/student/fees", handler.ListForStudent)
}

func (handler *Handler) ListForStudent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, errUnauthorized)
		return
	}
	page, limit, ok := pagination(w, r)
	if !ok {
		return
	}
	fees, err := handler.repository.ListForStudentUser(r.Context(), claims.UserID, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"fees": fees, "page": page, "limit": limit})
}

func (handler *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var values createInput
	if !decodeJSON(w, r, &values) {
		return
	}
	if values.StudentID < 1 {
		writeError(w, badRequestError{message: "student_id must be a positive integer"})
		return
	}
	if math.IsNaN(values.Amount) || math.IsInf(values.Amount, 0) || values.Amount <= 0 {
		writeError(w, badRequestError{message: "amount must be greater than zero"})
		return
	}
	if math.Abs(values.Amount*100-math.Round(values.Amount*100)) > 1e-8 {
		writeError(w, badRequestError{message: "amount may have at most two decimal places"})
		return
	}
	if values.Amount >= 100000000 {
		writeError(w, badRequestError{message: "amount must be less than 100000000"})
		return
	}
	values.Status = strings.ToUpper(strings.TrimSpace(values.Status))
	if values.Status == "" {
		values.Status = "UNPAID"
	}
	if !validStatus(values.Status) {
		writeError(w, badRequestError{message: "status must be PAID or UNPAID"})
		return
	}
	if len(values.Description) > 2000 {
		writeError(w, badRequestError{message: "description must be at most 2000 characters"})
		return
	}
	paymentDate, err := parsePaymentDate(values.PaymentDate)
	if err != nil {
		writeError(w, err)
		return
	}
	if values.Status == "UNPAID" && paymentDate != nil {
		writeError(w, badRequestError{message: "UNPAID fees cannot have a payment_date"})
		return
	}
	paymentDate = useSchoolTodayIfNeeded(values.Status, paymentDate)

	fee, err := handler.repository.Create(r.Context(), values, paymentDate)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusCreated, fee)
}

func (handler *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, ok := pagination(w, r)
	if !ok {
		return
	}
	var studentID *int64
	if value := r.URL.Query().Get("student_id"); value != "" {
		parsedID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsedID < 1 {
			writeError(w, badRequestError{message: "student_id must be a positive integer"})
			return
		}
		studentID = &parsedID
	}
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	if status != "" && !validStatus(status) {
		writeError(w, badRequestError{message: "status must be PAID or UNPAID"})
		return
	}
	fees, err := handler.repository.List(r.Context(), studentID, status, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"fees": fees, "page": page, "limit": limit})
}

func (handler *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	fee, err := handler.repository.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, fee)
}

func (handler *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromRequest(w, r)
	if !ok {
		return
	}
	var values updateInput
	if !decodeJSON(w, r, &values) {
		return
	}
	values.Status = strings.ToUpper(strings.TrimSpace(values.Status))
	if !validStatus(values.Status) {
		writeError(w, badRequestError{message: "status must be PAID or UNPAID"})
		return
	}
	paymentDate, err := parsePaymentDate(values.PaymentDate)
	if err != nil {
		writeError(w, err)
		return
	}
	if values.Status == "UNPAID" && paymentDate != nil {
		writeError(w, badRequestError{message: "UNPAID fees cannot have a payment_date"})
		return
	}
	paymentDate = useSchoolTodayIfNeeded(values.Status, paymentDate)
	fee, err := handler.repository.UpdateStatus(r.Context(), id, values.Status, paymentDate)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, fee)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeError(w, badRequestError{message: "request body must be valid JSON"})
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, badRequestError{message: "request body must contain one JSON object"})
		return false
	}
	return true
}

func parsePaymentDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Format(time.DateOnly) != value {
		return nil, badRequestError{message: "payment_date must use YYYY-MM-DD format"}
	}
	if value > schoolToday() {
		return nil, badRequestError{message: "payment_date cannot be in the future"}
	}
	return &date, nil
}

func schoolToday() string {
	location, err := time.LoadLocation("Asia/Dhaka")
	if err == nil {
		return time.Now().In(location).Format(time.DateOnly)
	}
	return time.Now().Format(time.DateOnly)
}

func useSchoolTodayIfNeeded(status string, paymentDate *time.Time) *time.Time {
	if status != "PAID" || paymentDate != nil {
		return paymentDate
	}
	location, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		log.Printf("load Asia/Dhaka timezone: %v", err)
		location = time.Local
	}
	now := time.Now().In(location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	return &today
}

func validStatus(status string) bool { return status == "PAID" || status == "UNPAID" }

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
		writeError(w, badRequestError{message: "fee ID must be a positive integer"})
		return 0, false
	}
	return id, true
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "could not complete fee request"
	switch {
	case errors.Is(err, errUnauthorized):
		status, message = http.StatusUnauthorized, "authentication required"
	case errors.Is(err, pgx.ErrNoRows):
		status, message = http.StatusNotFound, "fee not found"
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

var errUnauthorized = errors.New("authentication required")
