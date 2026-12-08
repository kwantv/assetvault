package asset

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		queries: db.New(pool),
	}
}

func (r *Repository) Create(ctx context.Context, arg db.CreateAssetParams) (db.Asset, error) {
	return r.queries.CreateAsset(ctx, arg)
}

func (r *Repository) ListByUser(ctx context.Context, userID pgtype.UUID) ([]db.Asset, error) {
	return r.queries.ListAssetByUser(ctx, userID)
}

func (r *Repository) GetByID(ctx context.Context, id, userID pgtype.UUID) (db.Asset, error) {
	return r.queries.GetAssetByID(ctx, db.GetAssetByIDParams{
		ID:     id,
		UserID: userID,
	})
}

func (r *Repository) Update(ctx context.Context, arg db.UpdateAssetParams) (db.Asset, error) {
	return r.queries.UpdateAsset(ctx, arg)
}

func (r *Repository) Delete(ctx context.Context, id, userID pgtype.UUID) (int64, error) {
	return r.queries.DeleteAsset(ctx, db.DeleteAssetParams{
		ID:     id,
		UserID: userID,
	})
}
