package identity

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestRegisterRoutes(t *testing.T) {
	t.Parallel()

	r := chi.NewRouter()
	NewAuthHandler(&fakeAuthService{pair: &TokenPair{AccessToken: "a", RefreshToken: "r"}}, devApp()).
		RegisterRoutes(r)
	NewRegistrationHandler(&fakeRegistrationService{}).RegisterRoutes(r)
	NewUserHandler(&fakeUserService{}).RegisterRoutes(r)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/auth/logout", http.NoBody))

	if rec.Code != http.StatusOK {
		t.Errorf("POST /auth/logout = %d, want 200 (routes wired)", rec.Code)
	}
}
