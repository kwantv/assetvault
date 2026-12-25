package asset

import (
	"github.com/go-chi/chi/v5"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
)

func Routes(handler *Handler) chi.Router {
	r := chi.NewRouter()

	r.Post("/", httpx.Make(handler.Upload))
	r.Get("/", httpx.Make(handler.List))
	r.Get("/{assetID}", httpx.Make(handler.Get))
	r.Get("/{assetID}/file", httpx.Make(handler.Download))
	r.Get("/{assetID}/file/*", httpx.Make(handler.DownloadPackageFile))
	r.Get("/{assetID}/thumbnail", httpx.Make(handler.DownloadThumbnail))
	r.Head("/{assetID}/thumbnail", httpx.Make(handler.HeadThumbnail))
	r.Post("/{assetID}/thumbnail", httpx.Make(handler.UploadThumbnail))
	r.Put("/{assetID}", httpx.Make(handler.Update))
	r.Delete("/{assetID}", httpx.Make(handler.Delete))

	return r
}
