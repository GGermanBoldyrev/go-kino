package identity

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/internal/middleware"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

func authedGet(t *testing.T, h *UserHandler, tokens *token.Manager, userID string) *httptest.ResponseRecorder {
	t.Helper()

	access, err := tokens.NewAccessToken(userID)
	if err != nil {
		t.Fatalf("NewAccessToken: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/users/me", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+access)

	rec := httptest.NewRecorder()
	middleware.Auth(tokens)(http.HandlerFunc(h.getMe)).ServeHTTP(rec, req)
	return rec
}

func TestUserHandler_GetMe(t *testing.T) {
	t.Parallel()

	t.Run("success returns the masked user", func(t *testing.T) {
		t.Parallel()

		user := &domain.User{ID: "u1", Email: "user@kino.dom", VerifiedAt: nowPtr(), DataPolicyAcceptedAt: nowPtr()}
		svc := &fakeUserService{user: user}
		h := NewUserHandler(svc)
		tokens := newTokens(t)

		rec := authedGet(t, h, tokens, "u1")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotID != "u1" {
			t.Errorf("service got id %q, want u1", svc.gotID)
		}
		data := dataObject(t, rec)
		if data["id"] != "u1" || data["email"] != "user@kino.dom" || data["is_verified"] != true {
			t.Errorf("data = %v, want the user fields", data)
		}
		if _, leaked := data["password_hash"]; leaked {
			t.Error("password_hash leaked in the response")
		}
	})

	t.Run("missing user id in context is 401", func(t *testing.T) {
		t.Parallel()

		h := NewUserHandler(&fakeUserService{})

		rec := httptest.NewRecorder()
		h.getMe(rec, httptest.NewRequest(http.MethodGet, "/users/me", http.NoBody))

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("service error maps by kind", func(t *testing.T) {
		t.Parallel()

		svc := &fakeUserService{err: domain.ErrNotFound}
		h := NewUserHandler(svc)

		rec := authedGet(t, h, newTokens(t), "u1")
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
