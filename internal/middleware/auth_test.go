package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

func TestAuth(t *testing.T) {
	t.Parallel()

	tm, err := token.NewManager(token.Config{AccessSecret: "test-access-secret-0123456789abc"})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	access, err := tm.NewAccessToken("user-42")
	if err != nil {
		t.Fatalf("NewAccessToken: %v", err)
	}

	t.Run("valid token sets the user id and the audit actor", func(t *testing.T) {
		t.Parallel()

		var gotUserID, gotActor string
		var ok bool
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			gotUserID, ok = UserIDFromCtx(r.Context())
			gotActor = audit.ActorFromCtx(r.Context())
		})

		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		req.Header.Set("Authorization", "Bearer "+access)
		rec := httptest.NewRecorder()
		Auth(tm)(next).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !ok || gotUserID != "user-42" {
			t.Errorf("UserIDFromCtx = %q,%v, want user-42,true", gotUserID, ok)
		}
		if gotActor != "user-42" {
			t.Errorf("audit actor = %q, want user-42 (WithActor bridge)", gotActor)
		}
	})

	tests := []struct {
		name   string
		header string
	}{
		{"missing header", ""},
		{"not a bearer scheme", "Basic xxx"},
		{"garbage token", "Bearer not.a.jwt"},
	}
	for _, tt := range tests {
		t.Run(tt.name+" is 401", func(t *testing.T) {
			t.Parallel()

			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })

			req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			Auth(tm)(next).ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", rec.Code)
			}
			if called {
				t.Error("next handler called on an unauthorized request")
			}
		})
	}
}
