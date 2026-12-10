package user

import (
	"github.com/go-chi/chi/v5"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
)

func Routes(handler *Handler) chi.Router {
	r := chi.NewRouter()

	r.Post("/", httpx.Make(handler.Register))

	return r
}
