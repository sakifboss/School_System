package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPaginationDefaults(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	page, limit, err := Pagination(r)
	if err != nil || page != 1 || limit != 20 {
		t.Fatalf("got page=%d limit=%d err=%v, want 1/20/nil", page, limit, err)
	}
}

func TestPaginationExplicitAndBounds(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/x?page=3&limit=50", nil)
	page, limit, err := Pagination(r)
	if err != nil || page != 3 || limit != 50 {
		t.Fatalf("got page=%d limit=%d err=%v", page, limit, err)
	}
	for _, query := range []string{"?page=0", "?limit=0", "?limit=101", "?limit=abc", "?page=99999999999999999999"} {
		r := httptest.NewRequest(http.MethodGet, "/x"+query, nil)
		if _, _, err := Pagination(r); err == nil {
			t.Fatalf("query %s: expected error, got nil", query)
		}
	}
}

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","extra":1}`))
	if DecodeJSON(rec, r, &dst) {
		t.Fatal("expected decode to fail on unknown field")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestDecodeJSONRejectsTrailingData(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a"} {"name":"b"}`))
	if DecodeJSON(rec, r, &dst) {
		t.Fatal("expected decode to fail on trailing object")
	}
}

func TestDecodeJSONOK(t *testing.T) {
	var dst struct {
		Name string `json:"name"`
	}
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a"}`))
	if !DecodeJSON(rec, r, &dst) || dst.Name != "a" {
		t.Fatalf("expected success, got %+v code=%d", dst, rec.Code)
	}
}

func TestWriteDataShape(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteData(rec, http.StatusCreated, map[string]string{"k": "v"})
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"data"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	WriteError(rec, http.StatusNotFound, "gone")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"gone"`) {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}
