package audit_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/audit"
)

func TestDiff(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		before, after map[string]any
		want          []audit.FieldChange
	}{
		{"no change", map[string]any{"a": 1}, map[string]any{"a": 1}, nil},
		{
			"changed value",
			map[string]any{"a": 1},
			map[string]any{"a": 2},
			[]audit.FieldChange{{Field: "a", Old: 1, New: 2}},
		},
		{
			"added field",
			map[string]any{},
			map[string]any{"a": "x"},
			[]audit.FieldChange{{Field: "a", Old: nil, New: "x"}},
		},
		{
			"removed field",
			map[string]any{"a": "x"},
			map[string]any{},
			[]audit.FieldChange{{Field: "a", Old: "x", New: nil}},
		},
		{
			"nil to value",
			map[string]any{"verified_at": nil},
			map[string]any{"verified_at": "2026"},
			[]audit.FieldChange{{Field: "verified_at", Old: nil, New: "2026"}},
		},
		{
			"multiple changes in sorted order",
			map[string]any{"b": 1, "a": 1},
			map[string]any{"b": 2, "a": 2},
			[]audit.FieldChange{{Field: "a", Old: 1, New: 2}, {Field: "b", Old: 1, New: 2}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := audit.Diff(tt.before, tt.after); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Diff() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestActorContext(t *testing.T) {
	t.Parallel()

	if got := audit.ActorFromCtx(context.Background()); got != "" {
		t.Errorf("ActorFromCtx(empty) = %q, want empty", got)
	}
	ctx := audit.WithActor(context.Background(), "user-1")
	if got := audit.ActorFromCtx(ctx); got != "user-1" {
		t.Errorf("ActorFromCtx = %q, want user-1", got)
	}
}

func TestRequestContext(t *testing.T) {
	t.Parallel()

	if got := audit.RequestFromCtx(context.Background()); got != (audit.RequestContext{}) {
		t.Errorf("RequestFromCtx(empty) = %+v, want zero", got)
	}
	rc := audit.RequestContext{IP: "10.0.0.1", UserAgent: "curl", URL: "/x"}
	if got := audit.RequestFromCtx(audit.WithRequest(context.Background(), rc)); got != rc {
		t.Errorf("RequestFromCtx = %+v, want %+v", got, rc)
	}
}

func TestMiddleware(t *testing.T) {
	t.Parallel()

	var seen audit.RequestContext
	h := audit.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = audit.RequestFromCtx(r.Context())
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/films", http.NoBody)
	req.RemoteAddr = "203.0.113.7:54321"
	req.Header.Set("User-Agent", "test-agent")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if seen.IP != "203.0.113.7" || seen.UserAgent != "test-agent" || seen.URL != "/api/v1/films" {
		t.Errorf("request context = %+v, want ip/agent/url populated", seen)
	}
}

func TestMiddleware_RemoteAddrWithoutPort(t *testing.T) {
	t.Parallel()

	var seen audit.RequestContext
	h := audit.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = audit.RequestFromCtx(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.RemoteAddr = "unix-socket"
	h.ServeHTTP(httptest.NewRecorder(), req)

	if seen.IP != "unix-socket" {
		t.Errorf("IP = %q, want the raw RemoteAddr fallback", seen.IP)
	}
}
