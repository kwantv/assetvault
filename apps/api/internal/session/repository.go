package session

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{queries: db.New(pool)}
}

func (repository *Repository) Create(ctx context.Context, tokenHash []byte, userID pgtype.UUID, expiresAt time.Time) error {
	err := repository.queries.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    userID,
		ExpiresAt: pgtype.Timestamptz{
			Time:  expiresAt,
			Valid: true,
		},
	})
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}

func (repository *Repository) Get(ctx context.Context, tokenHash []byte) (db.Session, error) {
	session, err := repository.queries.GetSession(ctx, tokenHash)
	if err != nil {
		return db.Session{}, fmt.Errorf("get session: %w", err)
	}

	return session, nil
}

func (repository *Repository) Delete(ctx context.Context, tokenHash []byte) error {
	if err := repository.queries.DeleteSession(ctx, tokenHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	return nil
}

func (repository *Repository) DeleteByUserID(ctx context.Context, userID pgtype.UUID) error {
	if err := repository.queries.DeleteUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("delete user sessions: %w", err)
	}

	return nil
}

func (repository *Repository) DeleteExpired(ctx context.Context) error {
	if err := repository.queries.DeleteExpiredSessions(ctx); err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}

	return nil
}
