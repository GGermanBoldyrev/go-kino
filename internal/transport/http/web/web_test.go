package web_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/internal/transport/http/web"
	"github.com/GGermanBoldyrev/go-kino/pkg/pagination"
	"github.com/GGermanBoldyrev/go-kino/pkg/validator"
)

type sample struct {
	Email string `json:"email" validate:"required,email"`
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return body
}

func postJSON(body string) *http.Request {
	return httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
}

func TestBind_OK(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	var dst sample
	if !web.Bind(rec, postJSON(`{"email":"a@b.co"}`), &dst) {
		t.Fatal("Bind returned false for valid input")
	}
	if dst.Email != "a@b.co" {
		t.Errorf("Email = %q, want a@b.co", dst.Email)
	}
}

func TestBind_DecodeError(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	var dst sample
	if web.Bind(rec, postJSON(`{not json`), &dst) {
		t.Fatal("Bind returned true for malformed JSON")
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if body := decodeBody(t, rec); body["error"] != "invalid request body" {
		t.Errorf("error = %v, want invalid request body", body["error"])
	}
}

func TestBind_ValidationError(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	var dst sample
	if web.Bind(rec, postJSON(`{"email":"not-an-email"}`), &dst) {
		t.Fatal("Bind returned true for invalid input")
	}
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	body := decodeBody(t, rec)
	if body["error"] != "validation failed" {
		t.Errorf("error = %v, want validation failed", body["error"])
	}
	if _, ok := body["details"].([]any); !ok {
		t.Errorf("details missing: %v", body["details"])
	}
}

func TestFail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantError   string
		wantCode    any
		wantDetails bool
	}{
		{
			"raw validation errors",
			validator.NewValidationError("email", "email is required"),
			http.StatusUnprocessableEntity, "validation failed", nil, true,
		},
		{
			"domain validation",
			domain.Invalid("code", "invalid code"),
			http.StatusUnprocessableEntity, "validation failed", nil, true,
		},
		{
			"not found sentinel",
			domain.ErrNotFound,
			http.StatusNotFound, "resource not found", nil, false,
		},
		{
			"conflict with code",
			domain.Conflict("email_taken", "email is already registered"),
			http.StatusConflict, "email is already registered", "email_taken", false,
		},
		{
			"rate limited",
			domain.RateLimited("cooldown", "slow down"),
			http.StatusTooManyRequests, "slow down", "cooldown", false,
		},
		{
			"gone",
			domain.Gone("expired", "code has expired"),
			http.StatusGone, "code has expired", "expired", false,
		},
		{
			"forbidden",
			domain.Forbidden("not_verified", "account is not verified"),
			http.StatusForbidden, "account is not verified", "not_verified", false,
		},
		{
			"explicit internal domain error",
			&domain.Error{Kind: domain.KindInternal, Message: "leak me not"},
			http.StatusInternalServerError, "something went wrong", nil, false,
		},
		{
			"unmapped kind falls back to 500",
			&domain.Error{Kind: domain.Kind(200), Message: "weird"},
			http.StatusInternalServerError, "something went wrong", nil, false,
		},
		{
			"plain error is hidden behind 500",
			plainError("boom"),
			http.StatusInternalServerError, "something went wrong", nil, false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			web.Fail(rec, httptest.NewRequest(http.MethodGet, "/", http.NoBody), tt.err)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			body := decodeBody(t, rec)
			if body["error"] != tt.wantError {
				t.Errorf("error = %v, want %q", body["error"], tt.wantError)
			}
			if got := body["code"]; got != tt.wantCode {
				t.Errorf("code = %v, want %v", got, tt.wantCode)
			}
			if _, ok := body["details"]; ok != tt.wantDetails {
				t.Errorf("details present = %v, want %v", ok, tt.wantDetails)
			}
		})
	}
}

func TestPagination_OK(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/films?mode=cursor&limit=5&cursor=abc", http.NoBody)

	p, ok := web.Pagination(rec, r, pagination.Config{})
	if !ok {
		t.Fatalf("Pagination returned false for valid query; body: %s", rec.Body.String())
	}
	if p.Mode != pagination.ModeCursor || p.Limit != 5 || p.Cursor != "abc" {
		t.Errorf("params = %+v, want cursor mode limit=5 cursor=abc", p)
	}
}

func TestPagination_BadParam(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/films?limit=0", http.NoBody)

	if _, ok := web.Pagination(rec, r, pagination.Config{}); ok {
		t.Fatal("Pagination returned true for a bad limit")
	}
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	body := decodeBody(t, rec)
	if body["error"] != "validation failed" {
		t.Errorf("error = %v, want validation failed", body["error"])
	}
	details, ok := body["details"].([]any)
	if !ok || len(details) != 1 {
		t.Fatalf("details = %v, want one entry", body["details"])
	}
	entry, ok := details[0].(map[string]any)
	if !ok || entry["field"] != "limit" {
		t.Errorf("details[0] = %v, want field=limit", details[0])
	}
}

func TestNotFound(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	web.NotFound(rec, httptest.NewRequest(http.MethodGet, "/nope", http.NoBody))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	web.MethodNotAllowed(rec, httptest.NewRequest(http.MethodDelete, "/", http.NoBody))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
	if body := decodeBody(t, rec); body["error"] != "method not allowed" {
		t.Errorf("error = %v, want method not allowed", body["error"])
	}
}

type plainError string

func (e plainError) Error() string { return string(e) }
