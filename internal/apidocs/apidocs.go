// @title						Kinodom API
// @version					0.1.0
// @description				Kinodom backend API. Grouped by bounded context (identity, health) and generated code-first from handler annotations.
// @BasePath					/
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Access token issued by /api/v1/auth/login. Paste it as: Bearer <access_token>
package apidocs

import (
	"crypto/subtle"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Config struct {
	Path              string
	BasicAuthUser     string
	BasicAuthPassword string
}

type Handler struct {
	cfg Config
}

func NewHandler(cfg Config) *Handler {
	return &Handler{cfg: cfg}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	ui := httpSwagger.Handler(
		httpSwagger.URL(h.cfg.Path+"/openapi.json"),
		httpSwagger.UIConfig(map[string]string{
			"persistAuthorization": "true",
			"deepLinking":          "true",
		}),
	)

	r.Group(func(r chi.Router) {
		if h.cfg.BasicAuthUser != "" {
			r.Use(h.basicAuth)
		}
		r.Get(h.cfg.Path, http.RedirectHandler(h.cfg.Path+"/", http.StatusMovedPermanently).ServeHTTP)
		r.Get(h.cfg.Path+"/openapi.json", h.serveSpec)
		r.Get(h.cfg.Path+"/*", ui)
	})
}

func (h *Handler) basicAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(h.cfg.BasicAuthUser)) == 1
		passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(h.cfg.BasicAuthPassword)) == 1
		if !ok || !userOK || !passOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="API docs", charset="UTF-8"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
