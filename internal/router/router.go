package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"

	"github.com/GGermanBoldyrev/go-kino/internal/apidocs"
	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/internal/health"
	"github.com/GGermanBoldyrev/go-kino/internal/identity"
	"github.com/GGermanBoldyrev/go-kino/internal/middleware"
	"github.com/GGermanBoldyrev/go-kino/internal/transport/http/web"
	"github.com/GGermanBoldyrev/go-kino/pkg/server"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

type Handlers struct {
	HealthHandler       *health.Handler
	AuthHandler         *identity.AuthHandler
	UserHandler         *identity.UserHandler
	RegistrationHandler *identity.RegistrationHandler
	Tokens              *token.Manager
	DocsHandler         *apidocs.Handler
}

func New(h *Handlers, cfg server.Config, rateLimit func(http.Handler) http.Handler) *chi.Mux {
	r := chi.NewRouter()
	setupErrorHandlers(r)
	setupMiddlewares(r, cfg)
	setupRoutes(r, h, rateLimit)
	return r
}

func setupRoutes(r *chi.Mux, h *Handlers, rateLimit func(http.Handler) http.Handler) {
	h.HealthHandler.RegisterRoutes(r)

	if h.DocsHandler != nil {
		h.DocsHandler.RegisterRoutes(r)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(audit.Middleware)

		r.Group(func(r chi.Router) {
			r.Use(rateLimit)
			h.AuthHandler.RegisterRoutes(r)
			h.RegistrationHandler.RegisterRoutes(r)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.Tokens))
			h.UserHandler.RegisterRoutes(r)
		})
	})
}

func setupErrorHandlers(r *chi.Mux) {
	r.NotFound(web.NotFound)
	r.MethodNotAllowed(web.MethodNotAllowed)
}

func setupMiddlewares(r *chi.Mux, cfg server.Config) {
	corsMiddleware := cors.New(cors.Options{
		AllowedOrigins: cfg.CorsAllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders: []string{
			"Accept",
			"Content-Type",
			"Content-Length",
			"Accept-Encoding",
			"Authorization",
			"X-CSRF-Token",
		},
		AllowCredentials: true,
		MaxAge:           int(cfg.CorsMaxAge.Seconds()),
	})

	if cfg.TrustProxy {
		r.Use(middleware.RealIP)
	}
	r.Use(chimiddleware.RequestID)
	r.Use(corsMiddleware.Handler)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.BodyLimit(cfg.MaxRequestBytes))
	r.Use(chimiddleware.Recoverer)
}
