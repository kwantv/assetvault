package asset

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
	"github.com/kwantv/asset_vault/apps/api/internal/storage"
)

var ErrNotFound = errors.New("asset not found")
var ErrThumbnailNotFound = errors.New("asset thumbnail not found")

type Service struct {
	repo    *Repository
	storage storage.Storage
}

func NewService(repo *Repository, storage storage.Storage) *Service {
	return &Service{repo: repo, storage: storage}
}

type CreateInput struct {
	Name        string
	Description string
	FileName    string
	ContentType string
	SizeBytes   int64
	Metadata    Metadata
}

type UpdateInput struct {
	Name        string
	Description string
}

type ListResult struct {
	Items      []db.Asset `json:"items"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	TotalPages int        `json:"total_pages"`
}

func (s *Service) Create(ctx context.Context, userID pgtype.UUID, input CreateInput, file io.Reader) (db.Asset, error) {
	metadata, err := json.Marshal(input.Metadata)
	if err != nil {
		return db.Asset{}, fmt.Errorf("marshal asset metadata: %w", err)
	}

	var key [16]byte
	if _, err := rand.Read(key[:]); err != nil {
		return db.Asset{}, fmt.Errorf("generate storage key: %w", err)
	}

	storageKey := hex.EncodeToString(key[:])

	if err := s.storage.Save(ctx, storageKey, file); err != nil {
		return db.Asset{}, fmt.Errorf("store asset: %w", err)
	}

	item, err := s.repo.Create(ctx, db.CreateAssetParams{
		UserID:      userID,
		Name:        strings.TrimSpace(input.Name),
		Description: pgtype.Text{String: input.Description, Valid: input.Description != ""},
		FileName:    filepath.Base(input.FileName),
		ContentType: input.ContentType,
		SizeBytes:   input.SizeBytes,
		StorageKey:  storageKey,
		Metadata:    json.RawMessage(metadata),
	})
	if err != nil {
		_ = s.storage.Delete(ctx, storageKey)
		return db.Asset{}, fmt.Errorf("create asset: %w", err)
	}

	return item, nil
}

func (s *Service) List(
	ctx context.Context,
	userID pgtype.UUID,
	search string,
	sort string,
	page int,
	limit int,
) (ListResult, error) {
	offset := int32((page - 1) * limit)

	items, err := s.repo.ListByUser(ctx, db.ListAssetByUserParams{
		UserID:     userID,
		Search:     search,
		Sort:       sort,
		PageOffset: offset,
		PageLimit:  int32(limit),
	})
	if err != nil {
		return ListResult{}, err
	}

	if items == nil {
		items = []db.Asset{}
	}

	total, err := s.repo.CountByUser(ctx, userID, search)
	if err != nil {
		return ListResult{}, err
	}

	return ListResult{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int((total + int64(limit) - 1) / int64(limit)),
	}, nil
}

func (s *Service) GetByID(ctx context.Context, userID, assetID pgtype.UUID) (db.Asset, error) {
	return s.repo.GetByID(ctx, assetID, userID)
}

func (s *Service) Update(ctx context.Context, userID, assetID pgtype.UUID, input UpdateInput) (db.Asset, error) {
	return s.repo.Update(ctx, db.UpdateAssetParams{
		ID:          assetID,
		UserID:      userID,
		Name:        strings.TrimSpace(input.Name),
		Description: pgtype.Text{String: input.Description, Valid: input.Description != ""},
	})
}

func (s *Service) Delete(ctx context.Context, userID, assetID pgtype.UUID) error {
	item, err := s.GetByID(ctx, userID, assetID)
	if err != nil {
		return err
	}

	rows, err := s.repo.Delete(ctx, assetID, userID)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	if err := s.storage.Delete(ctx, item.StorageKey); err != nil {
		return fmt.Errorf("delete asset file: %w", err)
	}

	if err := s.storage.Delete(ctx, item.StorageKey+".thumbnail.png"); err != nil {
		return fmt.Errorf("delete asset thumbnail: %w", err)
	}

	return nil
}

func (s *Service) OpenFile(ctx context.Context, userID, assetID pgtype.UUID) (db.Asset, io.ReadCloser, error) {
	item, err := s.GetByID(ctx, userID, assetID)
	if err != nil {
		return db.Asset{}, nil, err
	}

	file, err := s.storage.Open(ctx, item.StorageKey)
	if err != nil {
		return db.Asset{}, nil, fmt.Errorf("open asset file: %w", err)
	}

	return item, file, nil
}

func (s *Service) OpenPackageFile(
	ctx context.Context,
	userID, assetID pgtype.UUID,
	name string,
) (db.Asset, io.ReadCloser, error) {
	item, err := s.GetByID(ctx, userID, assetID)
	if err != nil {
		return db.Asset{}, nil, err
	}

	var metadata Metadata
	if err := json.Unmarshal(item.Metadata, &metadata); err != nil {
		return db.Asset{}, nil, fmt.Errorf("read asset metadata: %w", err)
	}

	if metadata.Format != "gltf" {
		return db.Asset{}, nil, ErrNotFound
	}

	packageStorage, ok := s.storage.(storage.PackageStorage)
	if !ok {
		return db.Asset{}, nil, fmt.Errorf("storage does not support packages")
	}

	file, err := packageStorage.OpenPackageFile(ctx, item.StorageKey, name)
	if errors.Is(err, os.ErrNotExist) {
		return db.Asset{}, nil, ErrNotFound
	}
	if err != nil {
		return db.Asset{}, nil, fmt.Errorf("open package file: %w", err)
	}

	return item, file, nil
}

func (s *Service) SaveThumbnail(ctx context.Context, userID, assetID pgtype.UUID, src io.Reader) error {
	item, err := s.GetByID(ctx, userID, assetID)
	if err != nil {
		return err
	}

	if err := s.storage.Save(ctx, item.StorageKey+".thumbnail.webp", src); err != nil {
		return fmt.Errorf("save asset thumbnail: %w", err)
	}

	return nil
}

func (s *Service) OpenThumbnail(ctx context.Context, userID, assetID pgtype.UUID) (io.ReadCloser, error) {
	item, err := s.GetByID(ctx, userID, assetID)
	if err != nil {
		return nil, err
	}

	file, err := s.storage.Open(ctx, item.StorageKey+".thumbnail.webp")
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrThumbnailNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open asset thumbnail: %w", err)
	}

	return file, nil
}
