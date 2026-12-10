package asset

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kwantv/asset_vault/apps/api/internal/authctx"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
)

const maxUploadSize = 100 << 20 // 100 MiB

type Handler struct {
	assets *Service
}

func NewHandler(assets *Service) *Handler {
	return &Handler{assets: assets}
}

func assetUserID(r *http.Request) (pgtype.UUID, error) {
	userID, ok := authctx.UserIDFromContext(r.Context())
	if !ok {
		return pgtype.UUID{}, &httpx.APIError{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		}
	}

	return userID, nil
}

func assetID(r *http.Request) (pgtype.UUID, error) {
	var id pgtype.UUID

	if err := id.Scan(chi.URLParam(r, "assetID")); err != nil {
		return id, &httpx.APIError{
			Status: http.StatusBadRequest,
			Msg:    "invalid asset ID",
		}
	}

	return id, nil
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(8 << 20); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return &httpx.APIError{
				Status: http.StatusRequestEntityTooLarge,
				Msg:    "file exceeds the 100 MiB upload limit",
			}
		}

		return &httpx.APIError{
			Status: http.StatusBadRequest,
			Msg:    "invalid multipart request",
		}
	}
	defer r.MultipartForm.RemoveAll()

	req := createAssetRequest{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
	}

	if errs := req.validate(); len(errs) > 0 {
		return httpx.InvalidRequestData(errs)
	}

	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		return &httpx.APIError{
			Status: http.StatusBadRequest,
			Msg:    "file is required",
		}
	}
	defer file.Close()

	if header.Size == 0 {
		return &httpx.APIError{
			Status: http.StatusBadRequest,
			Msg:    "file cannot be empty",
		}
	}

	buf := make([]byte, 512)
	n, err := io.ReadFull(file, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return err
	}

	contentType := http.DetectContentType(buf[:n])
	src := io.MultiReader(
		bytes.NewReader(buf[:n]),
		file,
	)

	created, err := h.assets.Create(r.Context(), userID, CreateInput{
		Name:        req.Name,
		Description: req.Description,
		FileName:    header.Filename,
		ContentType: contentType,
		SizeBytes:   header.Size,
	}, src)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	assets, err := h.assets.ListByUser(r.Context(), userID)
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, assets)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	item, err := h.assets.GetByID(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) error {
	req, err := httpx.DecodeJSON[updateAssetRequest](w, r)
	if err != nil {
		return err
	}

	if errs := req.validate(); len(errs) > 0 {
		return httpx.InvalidRequestData(errs)
	}

	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	updated, err := h.assets.Update(r.Context(), userID, id, UpdateInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if errors.Is(err, ErrNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	err = h.assets.Delete(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) Download(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	item, file, err := h.assets.OpenFile(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}
	defer file.Close()

	filename := filepath.Base(strings.ReplaceAll(item.FileName, "\\", "/"))
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": filename})

	w.Header().Set("Content-Type", item.ContentType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Length", fmt.Sprint(item.SizeBytes))
	w.Header().Set("X-Content-Type-Options", "nosniff")

	_, err = io.Copy(w, file)
	return err
}
