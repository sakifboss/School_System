package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// BadRequestError is returned for client errors that should map to HTTP 400.
type BadRequestError struct{ Message string }

func (e BadRequestError) Error() string { return e.Message }

// BadRequest builds a BadRequestError with the given message.
func BadRequest(message string) error { return BadRequestError{Message: message} }

// WriteData writes data as {"data": ...} with the given status.
func WriteData(w http.ResponseWriter, status int, data any) {
	WriteJSON(w, status, map[string]any{"data": data})
}

// WriteError writes {"error": {"message": ...}} with the given status.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]any{"error": map[string]string{"message": message}})
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// DecodeJSON decodes exactly one JSON object from the request body,
// rejecting unknown fields and bodies over 1 MiB. On failure it writes
// a 400 response and returns false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		WriteError(w, http.StatusBadRequest, "request body must be valid JSON")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		WriteError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return false
	}
	return true
}

// Pagination parses ?page=&limit= with defaults 1/20 and a maximum limit of 100.
func Pagination(r *http.Request) (page, limit int, err error) {
	page, err = parsePositiveInt(r.URL.Query().Get("page"), 1)
	if err != nil {
		return 0, 0, err
	}
	limit, err = parsePositiveInt(r.URL.Query().Get("limit"), 20)
	if err != nil {
		return 0, 0, errors.New("limit must be between 1 and 100")
	}
	if limit > 100 {
		return 0, 0, errors.New("limit must be between 1 and 100")
	}
	if page > int(^uint(0)>>1)/limit {
		return 0, 0, errors.New("page is too large")
	}
	return page, limit, nil
}

func parsePositiveInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, errors.New("page and limit must be positive integers")
	}
	return parsed, nil
}

// SearchPattern converts a user search term into a SQL LIKE pattern.
// LIKE wildcards in the term are escaped, so use it with ESCAPE '\'.
// An empty term returns "" so callers can skip the filter entirely.
func SearchPattern(term string) string {
	term = strings.TrimSpace(term)
	if term == "" {
		return ""
	}
	if len(term) > 100 {
		term = term[:100]
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
	return "%" + escaped + "%"
}

// PathID parses a positive integer chi URL parameter.
func PathID(r *http.Request, parameter, label string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, parameter), 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", label)
	}
	return id, nil
}
