package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kwantv/asset_vault/apps/api/internal/asset"
)

type AssetHandler struct {
	assets *asset.Service
}

func NewAssetHandler(assets *asset.Service) *AssetHandler {
	return &AssetHandler{assets: assets}
}

type createAssetRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	StorageKey  string `json:"storage_key"`
}

type updateAssetRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *AssetHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized request", http.StatusUnauthorized)
	}

	created, err := h.assets.Create(r.Context(), userID, asset.CreateInput{
		Name:        req.Name,
		Description: req.Description,
		FileName:    req.FileName,
		ContentType: req.ContentType,
		SizeBytes:   req.SizeBytes,
		StorageKey:  req.StorageKey,
	})

	if errors.Is(err, asset.ErrInvalidInput) {
		http.Error(w, "invalid asset input", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "failed to create asset", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized request", http.StatusUnauthorized)
	}

	assets, err := h.assets.ListByUser(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to list assets", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, assets)
}

func (h *AssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized request", http.StatusUnauthorized)
	}

	id := chi.URLParam(r, "assetID")

	asset, err := h.assets.GetByID(r.Context(), userID, id)
	if errors.Is(err, asset.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, asset.ErrInvalidInput) {
		http.Error(w, "invalid asset ID", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "failed to get asset", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, asset)
}

func (h *AssetHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req updateAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized request", http.StatusUnauthorized)
	}
	id := chi.URLParam(r, "assetID")

	updated, err := h.assets.Update(r.Context(), userID, id, asset.UpdateInput{
		Name:        req.Name,
		Description: req.Description,
	})

	if errors.Is(err, asset.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, asset.ErrInvalidInput) {
		http.Error(w, "invalid asset input", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "failed to update asset", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *AssetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized request", http.StatusUnauthorized)
	}
	id := chi.URLParam(r, "assetID")

	err := h.assets.Delete(r.Context(), userID, id)
	if errors.Is(err, asset.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, asset.ErrInvalidInput) {
		http.Error(w, "invalid asset ID", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "failed to delete asset", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
