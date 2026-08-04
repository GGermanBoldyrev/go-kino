package identity

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return body
}

func dataObject(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	data, ok := decodeJSON(t, rec)["data"].(map[string]any)
	if !ok {
		t.Fatalf("data is not an object: %s", rec.Body.String())
	}
	return data
}

func refreshCookie(cookies []*http.Cookie) *http.Cookie {
	for _, c := range cookies {
		if c.Name == refreshCookieName {
			return c
		}
	}
	return nil
}

func nativeReq(target, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	r.Header.Set(clientTypeHeader, string(ClientNative))
	return r
}

func TestAuthHandler_Login(t *testing.T) {
	t.Parallel()

	t.Run("web success sets cookie and returns only the access token", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{pair: &TokenPair{AccessToken: "acc", RefreshToken: "ref"}}
		h := NewAuthHandler(svc, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login",
			strings.NewReader(`{"email":"user@kino.dom","password":"secret123"}`)))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotClientType != ClientWeb {
			t.Errorf("client type = %q, want web (default)", svc.gotClientType)
		}
		data := dataObject(t, rec)
		if data["access_token"] != "acc" {
			t.Errorf("access_token = %v, want acc", data["access_token"])
		}
		if _, ok := data["refresh_token"]; ok {
			t.Error("web response leaked refresh_token in the body")
		}
		c := refreshCookie(rec.Result().Cookies())
		if c == nil || c.Value != "ref" || !c.HttpOnly {
			t.Fatalf("refresh cookie = %+v, want HttpOnly value=ref", c)
		}
		if c.Secure || c.SameSite != http.SameSiteLaxMode {
			t.Errorf("dev cookie = %+v, want Secure=false SameSite=Lax", c)
		}
	})

	t.Run("native success returns the refresh token in the body, no cookie", func(t *testing.T) {
		t.Parallel()

		exp := time.Now().Add(time.Hour)
		svc := &fakeAuthService{pair: &TokenPair{AccessToken: "acc", RefreshToken: "ref", RefreshExpiresAt: exp}}
		h := NewAuthHandler(svc, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, nativeReq("/login", `{"email":"user@kino.dom","password":"secret123"}`))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotClientType != ClientNative {
			t.Errorf("client type = %q, want native", svc.gotClientType)
		}
		data := dataObject(t, rec)
		if data["refresh_token"] != "ref" || data["refresh_expires_at"] == nil {
			t.Errorf("native data = %v, want refresh_token + refresh_expires_at", data)
		}
		if refreshCookie(rec.Result().Cookies()) != nil {
			t.Error("native login set a cookie, want none")
		}
	})

	t.Run("prod cookie is Secure and Strict", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{pair: &TokenPair{AccessToken: "acc", RefreshToken: "ref"}}
		h := NewAuthHandler(svc, prodApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login",
			strings.NewReader(`{"email":"user@kino.dom","password":"secret123"}`)))

		c := refreshCookie(rec.Result().Cookies())
		if c == nil || !c.Secure || c.SameSite != http.SameSiteStrictMode {
			t.Errorf("prod cookie = %+v, want Secure=true SameSite=Strict", c)
		}
	})

	t.Run("malformed body is 400", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{}, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{bad`)))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("missing field is 422", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{}, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@kino.dom"}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("neither email nor phone is 422", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{}, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"password":"secret123"}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("phone login is accepted", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{pair: &TokenPair{AccessToken: "acc", RefreshToken: "ref"}}
		h := NewAuthHandler(svc, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login",
			strings.NewReader(`{"phone":"+79991234567","password":"secret123"}`)))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotLogin.Contact.Channel != domain.ChannelPhone {
			t.Errorf("channel = %q, want phone", svc.gotLogin.Contact.Channel)
		}
	})

	t.Run("service error maps to 401 with no cookie", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{loginErr: domain.ErrUnauthorized}, devApp())

		rec := httptest.NewRecorder()
		h.login(rec, httptest.NewRequest(http.MethodPost, "/login",
			strings.NewReader(`{"email":"user@kino.dom","password":"secret123"}`)))

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
		if refreshCookie(rec.Result().Cookies()) != nil {
			t.Error("cookie set on failed login, want none")
		}
	})
}

func TestAuthHandler_Refresh(t *testing.T) {
	t.Parallel()

	t.Run("web valid cookie rotates the pair", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{pair: &TokenPair{AccessToken: "acc2", RefreshToken: "ref2"}}
		h := NewAuthHandler(svc, devApp())

		req := httptest.NewRequest(http.MethodPost, "/refresh", http.NoBody)
		req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "oldref"})
		rec := httptest.NewRecorder()
		h.refresh(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotRefresh != "oldref" {
			t.Errorf("service got refresh %q, want oldref", svc.gotRefresh)
		}
		if data := dataObject(t, rec); data["access_token"] != "acc2" {
			t.Errorf("access_token = %v, want acc2", data["access_token"])
		}
		if c := refreshCookie(rec.Result().Cookies()); c == nil || c.Value != "ref2" {
			t.Errorf("cookie = %+v, want value ref2", c)
		}
	})

	t.Run("native reads the token from the body and returns the new one", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{
			pair: &TokenPair{AccessToken: "acc2", RefreshToken: "ref2", RefreshExpiresAt: time.Now()},
		}
		h := NewAuthHandler(svc, devApp())

		rec := httptest.NewRecorder()
		h.refresh(rec, nativeReq("/refresh", `{"refresh_token":"oldref"}`))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotRefresh != "oldref" {
			t.Errorf("service got refresh %q, want oldref (from body)", svc.gotRefresh)
		}
		if data := dataObject(t, rec); data["refresh_token"] != "ref2" {
			t.Errorf("refresh_token = %v, want ref2 in the body", data["refresh_token"])
		}
		if refreshCookie(rec.Result().Cookies()) != nil {
			t.Error("native refresh set a cookie, want none")
		}
	})

	t.Run("native missing body token is 422", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{}, devApp())

		rec := httptest.NewRecorder()
		h.refresh(rec, nativeReq("/refresh", `{}`))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("web missing cookie is 401", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{}, devApp())

		rec := httptest.NewRecorder()
		h.refresh(rec, httptest.NewRequest(http.MethodPost, "/refresh", http.NoBody))

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("web service error clears the cookie and is 401", func(t *testing.T) {
		t.Parallel()

		h := NewAuthHandler(&fakeAuthService{refreshErr: domain.ErrUnauthorized}, devApp())

		req := httptest.NewRequest(http.MethodPost, "/refresh", http.NoBody)
		req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "oldref"})
		rec := httptest.NewRecorder()
		h.refresh(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
		if c := refreshCookie(rec.Result().Cookies()); c == nil || c.MaxAge != -1 {
			t.Errorf("cookie = %+v, want a deletion cookie (MaxAge=-1)", c)
		}
	})
}

func TestAuthHandler_Logout(t *testing.T) {
	t.Parallel()

	t.Run("web revokes the cookie token and clears the cookie", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{}
		h := NewAuthHandler(svc, devApp())

		req := httptest.NewRequest(http.MethodPost, "/logout", http.NoBody)
		req.AddCookie(&http.Cookie{Name: refreshCookieName, Value: "oldref"})
		rec := httptest.NewRecorder()
		h.logout(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rec.Code)
		}
		if svc.gotLogout != "oldref" {
			t.Errorf("service got logout token %q, want oldref", svc.gotLogout)
		}
		if c := refreshCookie(rec.Result().Cookies()); c == nil || c.MaxAge != -1 {
			t.Errorf("cookie = %+v, want a deletion cookie (MaxAge=-1)", c)
		}
	})

	t.Run("native revokes the body token, no cookie", func(t *testing.T) {
		t.Parallel()

		svc := &fakeAuthService{}
		h := NewAuthHandler(svc, devApp())

		rec := httptest.NewRecorder()
		h.logout(rec, nativeReq("/logout", `{"refresh_token":"oldref"}`))

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rec.Code)
		}
		if svc.gotLogout != "oldref" {
			t.Errorf("service got logout token %q, want oldref (from body)", svc.gotLogout)
		}
		if refreshCookie(rec.Result().Cookies()) != nil {
			t.Error("native logout set a cookie, want none")
		}
	})
}
