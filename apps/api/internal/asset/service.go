package asset

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
	"github.com/kwantv/asset_vault/apps/api/internal/storage"
)

var ErrNotFound = errors.New("asset not found")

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
}

type UpdateInput struct {
	Name        string
	Description string
}

func (s *Service) Create(ctx context.Context, userID pgtype.UUID, input CreateInput, file io.Reader) (db.Asset, error) {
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
	})
	if err != nil {
		_ = s.storage.Delete(ctx, storageKey)
		return db.Asset{}, fmt.Errorf("create asset: %w", err)
	}

	return item, nil
}

func (s *Service) ListByUser(ctx context.Context, userID pgtype.UUID) ([]db.Asset, error) {
	return s.repo.ListByUser(ctx, userID)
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
