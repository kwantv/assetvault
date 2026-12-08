package asset

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
)

var ErrInvalidInput = errors.New("invalid asset input")
var ErrNotFound = errors.New("asset not found")

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Name        string
	Description string
	FileName    string
	ContentType string
	SizeBytes   int64
	StorageKey  string
}

type UpdateInput struct {
	Name        string
	Description string
}

func (s *Service) Create(ctx context.Context, userID pgtype.UUID, input CreateInput) (db.Asset, error) {
	input.Name = strings.TrimSpace(input.Name)

	if input.Name == "" || input.FileName == "" || input.ContentType == "" ||
		input.StorageKey == "" || input.SizeBytes <= 0 {
		return db.Asset{}, ErrInvalidInput
	}

	return s.repo.Create(ctx, db.CreateAssetParams{
		UserID:      userID,
		Name:        input.Name,
		Description: pgtype.Text{String: input.Description, Valid: input.Description != ""},
		FileName:    input.FileName,
		ContentType: input.ContentType,
		SizeBytes:   input.SizeBytes,
		StorageKey:  input.StorageKey,
	})
}

func (s *Service) ListByUser(ctx context.Context, userID pgtype.UUID) ([]db.Asset, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) GetByID(ctx context.Context, userID, assetID pgtype.UUID) (db.Asset, error) {
	asset, err := s.repo.GetByID(ctx, assetID, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Asset{}, ErrNotFound
	}

	return asset, nil
}

func (s *Service) Update(ctx context.Context, userID, assetID pgtype.UUID, input UpdateInput) (db.Asset, error) {
	input.Name = strings.TrimSpace(input.Name)

	if input.Name == "" {
		return db.Asset{}, ErrInvalidInput
	}

	asset, err := s.repo.Update(ctx, db.UpdateAssetParams{
		ID:          assetID,
		UserID:      userID,
		Name:        input.Name,
		Description: pgtype.Text{String: input.Description, Valid: input.Description != ""},
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return db.Asset{}, ErrNotFound
	}

	return asset, err
}

func (s *Service) Delete(ctx context.Context, userID, assetID pgtype.UUID) error {
	rows, err := s.repo.Delete(ctx, assetID, userID)
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNotFound
	}

	return nil
}
