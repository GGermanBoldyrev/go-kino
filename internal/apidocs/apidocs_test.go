package apidocs

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

const basePath = "/docs"

func mount(t *testing.T, cfg Config) *chi.Mux {
	t.Helper()
	r := chi.NewRouter()
	NewHandler(cfg).RegisterRoutes(r)
	return r
}

func get(t *testing.T, r *chi.Mux, target string, auth func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, http.NoBody)
	if auth != nil {
		auth(req)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestHandler_ServesSpec(t *testing.T) {
	r := mount(t, Config{Path: basePath})

	rec := get(t, r, basePath+"/openapi.json", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi.json code = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if !bytes.Equal(rec.Body.Bytes(), specJSON) {
		t.Errorf("served spec (%d bytes) does not match the embedded spec (%d bytes)", rec.Body.Len(), len(specJSON))
	}
}

func TestHandler_RedirectsBarePath(t *testing.T) {
	r := mount(t, Config{Path: basePath})

	rec := get(t, r, basePath, nil)
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("bare path code = %d, want 301", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != basePath+"/" {
		t.Errorf("Location = %q, want %q", loc, basePath+"/")
	}
}

func TestHandler_ServesSwaggerUI(t *testing.T) {
	r := mount(t, Config{Path: basePath})

	rec := get(t, r, basePath+"/index.html", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("index.html code = %d, want 200", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("openapi.json")) {
		t.Errorf("index.html does not reference our spec; got:\n%s", rec.Body.String())
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("petstore")) {
		t.Errorf("index.html falls back to the external petstore spec (not offline)")
	}

	if rec := get(t, r, basePath+"/swagger-ui-bundle.js", nil); rec.Code != http.StatusOK {
		t.Errorf("swagger-ui-bundle.js code = %d, want 200", rec.Code)
	}
}

func TestHandler_BasicAuthOpenWhenUnset(t *testing.T) {
	r := mount(t, Config{Path: basePath})

	if rec := get(t, r, basePath+"/openapi.json", nil); rec.Code != http.StatusOK {
		t.Fatalf("without configured creds code = %d, want 200 (open)", rec.Code)
	}
}

func TestHandler_BasicAuth(t *testing.T) {
	cfg := Config{Path: basePath, BasicAuthUser: "admin", BasicAuthPassword: "s3cret"}
	r := mount(t, cfg)

	tests := []struct {
		name string
		auth func(*http.Request)
		want int
	}{
		{"no header", nil, http.StatusUnauthorized},
		{"wrong user", func(rq *http.Request) { rq.SetBasicAuth("root", "s3cret") }, http.StatusUnauthorized},
		{"wrong password", func(rq *http.Request) { rq.SetBasicAuth("admin", "nope") }, http.StatusUnauthorized},
		{"correct", func(rq *http.Request) { rq.SetBasicAuth("admin", "s3cret") }, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, r, basePath+"/openapi.json", tt.auth)
			if rec.Code != tt.want {
				t.Fatalf("code = %d, want %d", rec.Code, tt.want)
			}
			if tt.want == http.StatusUnauthorized {
				if h := rec.Header().Get("WWW-Authenticate"); h == "" {
					t.Errorf("401 without WWW-Authenticate header")
				}
			}
		})
	}
}
