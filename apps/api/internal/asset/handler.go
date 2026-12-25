package asset

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kwantv/asset_vault/apps/api/internal/authctx"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
	"golang.org/x/image/webp"
)

const maxUploadSize = 100 << 20  // 100 MiB
const maxThumbnailSize = 2 << 20 // 2 MiB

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

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) error {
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

	filename := strings.ToLower(header.Filename)

	var metadata Metadata
	var contentType string

	switch filepath.Ext(filename) {
	case ".glb":
		metadata, err = parseGLB(file, header.Size)
		contentType = "model/gltf-binary"

	case ".gltf":
		metadata, err = parseGLTF(file, header.Size)
		contentType = "model/gltf+json"

	case ".zip":
		metadata, err = parseGLTFZip(file, header.Size)
		contentType = "application/zip"

	default:
		return &httpx.APIError{
			Status: http.StatusUnsupportedMediaType,
			Msg:    "supported formats are GLB, glTF, and ZIP",
		}
	}

	if err != nil {
		return &httpx.APIError{
			Status: http.StatusUnsupportedMediaType,
			Msg:    "invalid or unsupported 3D asset",
		}
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}

	created, err := h.assets.Create(r.Context(), userID, CreateInput{
		Name:        req.Name,
		Description: req.Description,
		FileName:    header.Filename,
		ContentType: contentType,
		SizeBytes:   header.Size,
		Metadata:    metadata,
	}, file)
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

	query := r.URL.Query()

	page, err := strconv.Atoi(query.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	sort := query.Get("sort")
	switch sort {
	case "oldest", "name", "largest", "smallest":
	default:
		sort = "newest"
	}

	result, err := h.assets.List(
		r.Context(),
		userID,
		strings.TrimSpace(query.Get("search")),
		sort,
		page,
		limit,
	)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, result)
	return nil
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

	if _, err := io.Copy(w, file); err != nil {
		slog.Error("asset download failed", "asset_id", id, "err", err)
	}

	return nil
}

func (h *Handler) DownloadPackageFile(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	name := chi.URLParam(r, "*")

	_, file, err := h.assets.OpenPackageFile(r.Context(), userID, id, name)
	if errors.Is(err, ErrNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}
	defer file.Close()

	contentType := mime.TypeByExtension(filepath.Ext(name))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	filename := filepath.Base(name)
	disposition := mime.FormatMediaType("inline", map[string]string{
		"filename": filename,
	})

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if _, err := io.Copy(w, file); err != nil {
		slog.Error("asset package file request failed", "asset_id", id, "err", err)
	}

	return nil
}

func (h *Handler) UploadThumbnail(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "image/webp" {
		return &httpx.APIError{
			Status: http.StatusUnsupportedMediaType,
			Msg:    "thumbnail must be a WebP image",
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxThumbnailSize)

	data, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return &httpx.APIError{
				Status: http.StatusRequestEntityTooLarge,
				Msg:    "thumbnail exceeds the 2 MiB limit",
			}
		}

		return &httpx.APIError{
			Status: http.StatusBadRequest,
			Msg:    "invalid thumbnail",
		}
	}

	config, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 ||
		config.Width > 1024 || config.Height > 1024 {
		fmt.Print(config.Width, config.Height)
		return &httpx.APIError{
			Status: http.StatusBadRequest,
			Msg:    "invalid thumbnail dimensions or WebP data",
		}
	}

	if err := h.assets.SaveThumbnail(r.Context(), userID, id, bytes.NewReader(data)); err != nil {
		if errors.Is(err, ErrNotFound) {
			return httpx.NotFound()
		}
		return err
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) DownloadThumbnail(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	file, err := h.assets.OpenThumbnail(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrThumbnailNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}
	defer file.Close()

	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "private, max-age=0, must-revalidate")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if _, err := io.Copy(w, file); err != nil {
		slog.Error("asset thumbnail request failed", "asset_id", id, "err", err)
	}

	return nil
}

func (h *Handler) HeadThumbnail(w http.ResponseWriter, r *http.Request) error {
	userID, err := assetUserID(r)
	if err != nil {
		return err
	}

	id, err := assetID(r)
	if err != nil {
		return err
	}

	file, err := h.assets.OpenThumbnail(r.Context(), userID, id)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrThumbnailNotFound) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}
	defer file.Close()

	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)

	return nil
}
