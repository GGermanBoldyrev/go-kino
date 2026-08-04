package identity

import "github.com/go-chi/chi/v5"

func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/me", h.getMe)
	})
}
