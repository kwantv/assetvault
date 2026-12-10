package auth

import (
	"github.com/go-chi/chi/v5"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
)

func Routes(handler *Handler, middleware *Middleware) chi.Router {
	r := chi.NewRouter()

	r.Post("/login", httpx.Make(handler.Login))
	r.Post("/logout", httpx.Make(handler.Logout))

	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate)
		r.Use(RequireAuth)

		r.Get("/me", httpx.Make(handler.Me))
		r.Post("/password", httpx.Make(handler.ChangePassword))
	})

	return r
}
