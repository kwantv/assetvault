package user

import (
	"context"
	"fmt"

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

func (r *Repository) Create(ctx context.Context, email string, passwordHash string) (db.User, error) {
	user, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Email: email,
		PasswordHash: pgtype.Text{
			String: passwordHash,
			Valid:  true,
		},
	})
	if err != nil {
		return db.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (db.User, error) {
	user, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return db.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *Repository) GetByID(ctx context.Context, id pgtype.UUID) (db.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return db.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *Repository) ChangePassword(ctx context.Context, id pgtype.UUID, currentPasswordHash string, newPasswordHash string) error {
	rowsAffected, err := r.queries.ChangeUserPassword(ctx, db.ChangeUserPasswordParams{
		UserID:              id,
		CurrentPasswordHash: pgtype.Text{String: currentPasswordHash, Valid: true},
		NewPasswordHash:     pgtype.Text{String: newPasswordHash, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("change user password: %w", err)
	}

	if rowsAffected == 0 {
		return ErrInvalidCredentials
	}

	return nil
}
