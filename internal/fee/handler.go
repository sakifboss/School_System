package fee

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"school-management/internal/auth"
	"school-management/internal/httpx"
)

type Handler struct {
	repository *Repository
	timezone   string
}

type badRequestError struct{ message string }

func (err badRequestError) Error() string { return err.message }

func NewHandler(repository *Repository, timezone string) *Handler {
	if timezone == "" {
		timezone = "Asia/Dhaka"
	}
	return &Handler{repository: repository, timezone: timezone}
}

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
	search := httpx.SearchPattern(r.URL.Query().Get("search"))
	fees, total, err := handler.repository.ListForStudentUser(r.Context(), claims.UserID, search, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"fees": fees, "page": page, "limit": limit, "total": total})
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
	paymentDate, err := parsePaymentDate(values.PaymentDate, handler.timezone)
	if err != nil {
		writeError(w, err)
		return
	}
	if values.Status == "UNPAID" && paymentDate != nil {
		writeError(w, badRequestError{message: "UNPAID fees cannot have a payment_date"})
		return
	}
	paymentDate = useSchoolTodayIfNeeded(values.Status, paymentDate, handler.timezone)
	values.PaymentMethod = strings.ToUpper(strings.TrimSpace(values.PaymentMethod))
	if !validPaymentMethod(values.PaymentMethod) {
		writeError(w, badRequestError{message: "payment_method must be CASH, BKASH, BANK, CARD or OTHER"})
		return
	}
	if values.Status == "UNPAID" {
		values.PaymentMethod = ""
	}
	dueDate, err := parseDueDate(values.DueDate)
	if err != nil {
		writeError(w, err)
		return
	}

	fee, err := handler.repository.Create(r.Context(), values, paymentDate, dueDate)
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
	search := httpx.SearchPattern(r.URL.Query().Get("search"))
	overdueOnly := false
	if value := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("overdue"))); value != "" {
		switch value {
		case "true", "1":
			overdueOnly = true
		case "false", "0":
		default:
			writeError(w, badRequestError{message: "overdue must be true or false"})
			return
		}
	}
	fees, total, err := handler.repository.List(r.Context(), studentID, status, search, overdueOnly, limit, (page-1)*limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"fees": fees, "page": page, "limit": limit, "total": total})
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
	paymentDate, err := parsePaymentDate(values.PaymentDate, handler.timezone)
	if err != nil {
		writeError(w, err)
		return
	}
	if values.Status == "UNPAID" && paymentDate != nil {
		writeError(w, badRequestError{message: "UNPAID fees cannot have a payment_date"})
		return
	}
	paymentDate = useSchoolTodayIfNeeded(values.Status, paymentDate, handler.timezone)
	values.PaymentMethod = strings.ToUpper(strings.TrimSpace(values.PaymentMethod))
	if !validPaymentMethod(values.PaymentMethod) {
		writeError(w, badRequestError{message: "payment_method must be CASH, BKASH, BANK, CARD or OTHER"})
		return
	}
	fee, err := handler.repository.UpdateStatus(r.Context(), id, values.Status, paymentDate, values.PaymentMethod)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, fee)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	return httpx.DecodeJSON(w, r, destination)
}

func parsePaymentDate(value string, timezone string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Format(time.DateOnly) != value {
		return nil, badRequestError{message: "payment_date must use YYYY-MM-DD format"}
	}
	if value > schoolToday(timezone) {
		return nil, badRequestError{message: "payment_date cannot be in the future"}
	}
	return &date, nil
}

func schoolToday(timezone string) string {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = time.Local
	}
	return time.Now().In(location).Format(time.DateOnly)
}

func useSchoolTodayIfNeeded(status string, paymentDate *time.Time, timezone string) *time.Time {
	if status != "PAID" || paymentDate != nil {
		return paymentDate
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		location = time.Local
	}
	now := time.Now().In(location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	return &today
}

func validStatus(status string) bool { return status == "PAID" || status == "UNPAID" }

func validPaymentMethod(method string) bool {
	switch method {
	case "", "CASH", "BKASH", "BANK", "CARD", "OTHER":
		return true
	}
	return false
}

func parseDueDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.Format(time.DateOnly) != value {
		return nil, badRequestError{message: "due_date must use YYYY-MM-DD format"}
	}
	return &date, nil
}

func pagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	page, limit, err := httpx.Pagination(r)
	if err != nil {
		writeError(w, badRequestError{message: err.Error()})
		return 0, 0, false
	}
	return page, limit, true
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
	httpx.WriteError(w, status, message)
}

func writeData(w http.ResponseWriter, status int, data any) {
	httpx.WriteData(w, status, data)
}

var errUnauthorized = errors.New("authentication required")
