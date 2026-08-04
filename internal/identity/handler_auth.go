package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/GGermanBoldyrev/go-kino/config"
	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/internal/transport/http/web"
	"github.com/GGermanBoldyrev/go-kino/pkg/respond"
)

const (
	refreshCookieName = "refresh_token"
	clientTypeHeader  = "X-Client-Type"
)

type authService interface {
	Login(ctx context.Context, in LoginInput, ct ClientType) (*TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
}

type AuthHandler struct {
	svc authService
	app config.App
}

func NewAuthHandler(svc authService, app config.App) *AuthHandler {
	return &AuthHandler{svc: svc, app: app}
}

// @Summary		Login
// @Description	Authenticate by email OR phone (exactly one) plus password. Web clients get the refresh token in an HttpOnly cookie; native clients (X-Client-Type: native) get it in the response body.
// @Tags			identity
// @Accept			json
// @Produce		json
// @Param			X-Client-Type	header	string	false	"web (default) or native"
// @Param			request	body		loginRequest	true	"Credentials (email or phone + password)"
// @Success		200		{object}	TokenEnvelope
// @Failure		401		{object}	respond.ErrorBody	"invalid credentials"
// @Failure		422		{object}	respond.ErrorBody	"validation failed"
// @Failure		429		{object}	respond.ErrorBody	"too many requests (rate limited)"
// @Router			/api/v1/auth/login [post]
func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !web.Bind(w, r, &req) {
		return
	}

	contact, err := contactFrom(req.Email, req.Phone)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	ct := clientTypeFrom(r)
	pair, err := h.svc.Login(r.Context(), req.toInput(contact), ct)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	h.respondTokens(w, ct, pair)
}

// @Summary		Refresh access token
// @Description	Rotates the refresh token (one-time-use) and returns a fresh access token. Web reads the refresh token from the HttpOnly cookie; native sends it in the body.
// @Tags			identity
// @Accept			json
// @Produce		json
// @Param			X-Client-Type	header	string	false	"web (default) or native"
// @Param			request	body		refreshRequest	false	"native only: the refresh token"
// @Success		200	{object}	TokenEnvelope
// @Failure		401	{object}	respond.ErrorBody	"missing, invalid, expired or reused refresh token"
// @Router			/api/v1/auth/refresh [post]
func (h *AuthHandler) refresh(w http.ResponseWriter, r *http.Request) {
	ct := clientTypeFrom(r)

	rawToken, ok := h.readRefreshToken(w, r, ct)
	if !ok {
		return
	}

	pair, err := h.svc.Refresh(r.Context(), rawToken)
	if err != nil {
		if ct == ClientWeb {
			h.clearRefreshCookie(w)
		}
		web.Fail(w, r, domain.ErrUnauthorized)
		return
	}

	h.respondTokens(w, ct, pair)
}

// @Summary		Logout
// @Description	Revokes the current refresh session (single device) and clears the cookie. Always succeeds.
// @Tags			identity
// @Produce		json
// @Param			X-Client-Type	header	string	false	"web (default) or native"
// @Success		200	{object}	EmptyEnvelope
// @Router			/api/v1/auth/logout [post]
func (h *AuthHandler) logout(w http.ResponseWriter, r *http.Request) {
	ct := clientTypeFrom(r)

	if err := h.svc.Logout(r.Context(), refreshTokenForLogout(r, ct)); err != nil {
		web.Fail(w, r, err)
		return
	}

	if ct == ClientWeb {
		h.clearRefreshCookie(w)
	}
	respond.OK(w, nil)
}

func clientTypeFrom(r *http.Request) ClientType {
	if r.Header.Get(clientTypeHeader) == string(ClientNative) {
		return ClientNative
	}
	return ClientWeb
}

func (h *AuthHandler) respondTokens(w http.ResponseWriter, ct ClientType, pair *TokenPair) {
	if ct == ClientWeb {
		h.setRefreshCookie(w, pair.RefreshToken)
	}
	respond.OK(w, toTokenResponse(pair, ct))
}

func (h *AuthHandler) readRefreshToken(w http.ResponseWriter, r *http.Request, ct ClientType) (string, bool) {
	if ct == ClientNative {
		var req refreshRequest
		if !web.Bind(w, r, &req) {
			return "", false
		}
		return req.RefreshToken, true
	}

	cookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		web.Fail(w, r, domain.ErrUnauthorized)
		return "", false
	}
	return cookie.Value, true
}

func refreshTokenForLogout(r *http.Request, ct ClientType) string {
	if ct == ClientNative {
		var req refreshRequest
		_ = json.NewDecoder(r.Body).Decode(&req) //nolint:errcheck // best-effort: empty body = nothing to revoke
		return req.RefreshToken
	}
	if cookie, err := r.Cookie(refreshCookieName); err == nil {
		return cookie.Value
	}
	return ""
}

func (h *AuthHandler) cookieSecurity() (http.SameSite, bool) {
	if h.app.Env.IsProd() {
		return http.SameSiteStrictMode, true
	}
	return http.SameSiteLaxMode, false
}

func (h *AuthHandler) setRefreshCookie(w http.ResponseWriter, refreshToken string) {
	sameSite, secure := h.cookieSecurity()

	//nolint:gosec // G124 false positive: HttpOnly=true, Secure/SameSite set via cookieSecurity
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
		MaxAge:   int(h.app.RefreshTTL.Seconds()),
		Expires:  time.Now().Add(h.app.RefreshTTL),
	})
}

func (h *AuthHandler) clearRefreshCookie(w http.ResponseWriter) {
	sameSite, secure := h.cookieSecurity()

	//nolint:gosec // G124 false positive: deletion cookie mirrors setRefreshCookie attributes
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
		MaxAge:   -1,
	})
}
