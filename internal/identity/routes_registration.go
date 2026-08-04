package identity

import "github.com/go-chi/chi/v5"

func (h *RegistrationHandler) RegisterRoutes(r chi.Router) {
	r.Route("/registration", func(r chi.Router) {
		r.Post("/", h.register)

		r.Route("/code", func(r chi.Router) {
			r.Post("/verify", h.verify)
			r.Post("/resend", h.resendCode)
		})
	})
}
