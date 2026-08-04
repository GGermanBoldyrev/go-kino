package respond_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/pkg/pagination"
	"github.com/GGermanBoldyrev/go-kino/pkg/respond"
	"github.com/GGermanBoldyrev/go-kino/pkg/validator"
)

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return body
}

func TestSuccessHelpers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		call        func(w http.ResponseWriter)
		wantStatus  int
		wantMessage string
	}{
		{
			"OK",
			func(w http.ResponseWriter) { respond.OK(w, map[string]string{"m": "ok-data"}) },
			http.StatusOK,
			"ok-data",
		},
		{
			"Created",
			func(w http.ResponseWriter) { respond.Created(w, map[string]string{"m": "created-data"}) },
			http.StatusCreated,
			"created-data",
		},
		{"OKMessage", func(w http.ResponseWriter) { respond.OKMessage(w, "done") }, http.StatusOK, "done"},
		{
			"CreatedMessage",
			func(w http.ResponseWriter) { respond.CreatedMessage(w, "made") },
			http.StatusCreated,
			"made",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			tt.call(rec)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			body := decode(t, rec)
			if body["success"] != true {
				t.Errorf("success = %v, want true", body["success"])
			}
			data, ok := body["data"].(map[string]any)
			if !ok {
				t.Fatalf("data = %v, want an object", body["data"])
			}
			got, found := data["m"]
			if !found {
				got = data["message"]
			}
			if got != tt.wantMessage {
				t.Errorf("payload = %v, want %q", got, tt.wantMessage)
			}
		})
	}
}

func TestError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		status     int
		message    string
		code       string
		wantStatus int
		wantCode   any
	}{
		{"with code", http.StatusConflict, "dup", "email_taken", http.StatusConflict, "email_taken"},
		{"without code", http.StatusTeapot, "custom", "", http.StatusTeapot, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			respond.Error(rec, tt.status, tt.message, tt.code)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			body := decode(t, rec)
			if body["success"] != false {
				t.Errorf("success = %v, want false", body["success"])
			}
			if body["error"] != tt.message {
				t.Errorf("error = %v, want %q", body["error"], tt.message)
			}
			if got := body["code"]; got != tt.wantCode {
				t.Errorf("code = %v, want %v", got, tt.wantCode)
			}
		})
	}
}

func TestValidation(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	respond.Validation(rec, validator.NewValidationError("email", "email is required"))

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	body := decode(t, rec)
	if body["error"] != "validation failed" {
		t.Errorf("error = %v, want validation failed", body["error"])
	}
	details, ok := body["details"].([]any)
	if !ok || len(details) != 1 {
		t.Fatalf("details = %v, want one entry", body["details"])
	}
	entry, ok := details[0].(map[string]any)
	if !ok || entry["field"] != "email" {
		t.Errorf("details[0] = %v, want field=email", details[0])
	}
}

func TestPaginated(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	meta := pagination.NewPageMeta(pagination.Params{Page: 1, Limit: 20}, 3)
	respond.Paginated(rec, []int{1, 2, 3}, meta)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	body := decode(t, rec)
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if data, ok := body["data"].([]any); !ok || len(data) != 3 {
		t.Fatalf("data = %v, want a 3-element array", body["data"])
	}
	metaObj, ok := body["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta = %v, want an object", body["meta"])
	}
	pag, ok := metaObj["pagination"].(map[string]any)
	if !ok {
		t.Fatalf("meta.pagination = %v, want an object", metaObj["pagination"])
	}
	if pag["mode"] != "page" || pag["total"] != float64(3) {
		t.Errorf("meta.pagination = %v, want mode=page total=3", pag)
	}
}

func TestOK_OmitsMeta(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	respond.OK(rec, map[string]string{"m": "x"})

	if _, present := decode(t, rec)["meta"]; present {
		t.Error("meta present on OK, want it omitted")
	}
}

func TestWrite_EncodeError(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	respond.OK(rec, make(chan int))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 even on encode failure", rec.Code)
	}
}
